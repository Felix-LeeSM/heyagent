package localqwen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/world"
)

const DefaultEndpoint = "http://127.0.0.1:18125/v1"

var modelPattern = regexp.MustCompile(`^[A-Za-z0-9._:/-]+$`)

type Client struct {
	ledger     store.Ledger
	httpClient *http.Client
	endpoint   string
	model      string
	sem        chan struct{}
}

func defaultHTTPClient() *http.Client {
	transport := &http.Transport{Proxy: nil}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
		transport.Proxy = nil
	}
	return &http.Client{
		Timeout:       5 * time.Minute,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func New(l store.Ledger, endpoint, model string) (Client, error) {
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	if !modelPattern.MatchString(model) {
		return Client{}, genai.ErrConfig
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return Client{}, genai.ErrConfig
	}
	switch u.Hostname() {
	case "127.0.0.1", "::1", "localhost":
	default:
		return Client{}, genai.ErrConfig
	}
	return Client{
		ledger:     l,
		httpClient: defaultHTTPClient(),
		endpoint:   strings.TrimRight(endpoint, "/"),
		model:      model,
		sem:        make(chan struct{}, 1),
	}, nil
}

func (c Client) request(ctx context.Context, r genai.Request) (*http.Request, error) {
	limit, output, temperature := 20000, 2048, 0.2
	if r.Call.World {
		limit, output, temperature = 4000, 800, 0.6
	}
	if c.model == "" || r.Call.Model != c.model || len(r.Images) > 0 || r.Call.Photos > 0 {
		return nil, genai.ErrConfig
	}
	if !utf8.ValidString(r.Text) || len(r.Text) == 0 || len(r.Text) > limit {
		return nil, genai.ErrConfig
	}
	body, err := json.Marshal(map[string]any{
		"model":           c.model,
		"messages":        []any{map[string]string{"role": "user", "content": r.Text}},
		"stream":          false,
		"temperature":     temperature,
		"max_tokens":      output,
		"response_format": map[string]string{"type": "json_object"},
	})
	if err != nil {
		return nil, genai.ErrConfig
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, genai.ErrConfig
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func (c Client) GenerateWith(ctx context.Context, r genai.Request, claim func(pgx.Tx) error) ([]byte, error) {
	req, err := c.request(ctx, r)
	if err != nil {
		return nil, err
	}
	// Serialize requests against the single-slot local GPU server.
	if c.sem != nil {
		select {
		case c.sem <- struct{}{}:
			defer func() { <-c.sem }()
		case <-ctx.Done():
			return nil, genai.ErrTemporary
		}
	}
	id, err := c.ledger.ReserveLocalWith(ctx, r.Call, claim)
	if err != nil {
		return nil, err
	}
	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = defaultHTTPClient()
	}
	data, usage, timedOut, err := send(httpClient, req)
	errCode := failureCode(r.Call.World, ctx, timedOut, err)
	settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if c.ledger.Settle(settle, id, usage, errCode) != nil {
		return nil, genai.ErrTemporary
	}
	return data, err
}

func failureCode(isWorld bool, ctx context.Context, timedOut bool, err error) string {
	if err == nil {
		return ""
	}
	if timedOut || errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(budget.ErrCodeTimeout)
	}
	if isWorld {
		return string(world.ErrCodeWorld)
	}
	return string(letters.ErrCodeGeneration)
}

func send(client *http.Client, req *http.Request) ([]byte, *budget.Usage, bool, error) {
	resp, err := client.Do(req)
	if err != nil {
		var netErr net.Error
		timedOut := errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout())
		return nil, nil, timedOut, genai.ErrTemporary
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
		return nil, nil, false, genai.ErrTemporary
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, false, genai.ErrConfig
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return nil, nil, false, genai.ErrResponse
	}
	var result struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage *struct {
			PromptTokens     *int64 `json:"prompt_tokens"`
			CompletionTokens *int64 `json:"completion_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(raw, &result) != nil {
		return nil, nil, false, genai.ErrResponse
	}
	var usage *budget.Usage
	if result.Usage != nil && result.Usage.PromptTokens != nil && result.Usage.CompletionTokens != nil &&
		*result.Usage.PromptTokens >= 0 && *result.Usage.CompletionTokens >= 0 {
		usage = &budget.Usage{
			Input:  *result.Usage.PromptTokens,
			Output: *result.Usage.CompletionTokens,
		}
	}
	if len(result.Choices) != 1 || result.Choices[0].FinishReason != "stop" || result.Choices[0].Message.Content == "" {
		return nil, usage, false, genai.ErrResponse
	}
	content := result.Choices[0].Message.Content
	var obj map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(content))
	if dec.Decode(&obj) != nil || obj == nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		return nil, usage, false, genai.ErrResponse
	}
	return []byte(content), usage, false, nil
}
