package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/world"
)

var (
	ErrResponse  = genai.ErrResponse
	ErrConfig    = genai.ErrConfig
	ErrTemporary = genai.ErrTemporary
	keyValue     = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	searchModel  = regexp.MustCompile(`^gemini-(helium$|[3-9][.-])`)
	modelID      = regexp.MustCompile(`^gemini-[a-z0-9.-]+$`)
)

type Client struct {
	ledger        store.Ledger
	httpClient    *http.Client
	endpoint, key string
}

func defaultHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       15 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func New(l store.Ledger, paidKey string) Client {
	return Client{
		ledger:     l,
		httpClient: defaultHTTPClient(),
		endpoint:   "https://generativelanguage.googleapis.com/v1beta/models/",
		key:        paidKey,
	}
}

type Request = genai.Request

type toolCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

const (
	maxToolRoundsCap     = 2
	maxToolCallsPerRound = 4
	extraToolRoundInput  = 4000
)

func initialContents(r Request) ([]any, error) {
	parts := []any{map[string]string{"text": r.Text}}
	for _, img := range r.Images {
		if len(img) == 0 || len(img) > 4<<20 {
			return nil, ErrConfig
		}
		parts = append(parts, map[string]any{"inlineData": map[string]any{"mimeType": "image/jpeg", "data": img}})
	}
	return []any{map[string]any{"role": "user", "parts": parts}}, nil
}

func (c Client) request(ctx context.Context, r Request, contents []any, includeTools, search bool) (*http.Request, error) {
	limit, output := 12000, 2048
	if r.Call.World {
		limit, output = 4000, 800
	}
	rate, ok := c.ledger.Rates[r.Call.Model]
	if !ok || !modelID.MatchString(r.Call.Model) || !keyValue.MatchString(c.key) || len(r.Images) != r.Call.Photos || len(r.Images) > 4 || r.Call.World && (len(r.Images) != 0 || len(r.Tools) > 0) {
		return nil, ErrConfig
	}
	if _, err := rate.Maximum(r.Call.World, r.Call.Photos); err != nil {
		return nil, ErrConfig
	}
	if !utf8.ValidString(r.Text) || len(r.Text) == 0 || len(r.Text) > limit {
		return nil, ErrConfig
	}
	maxOutput := int64(output)
	thinkingConfig := map[string]any{"thinkingBudget": rate.Cap}
	if rate.Level != "" {
		// Gemini 4 caps output + thinking together under maxOutputTokens.
		maxOutput = int64(output) + rate.Cap
		thinkingConfig = map[string]any{"thinkingLevel": rate.Level}
	}
	payload := map[string]any{
		"serviceTier": "flex",
		"contents":    contents,
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"maxOutputTokens":  maxOutput,
			"thinkingConfig":   thinkingConfig,
		},
	}
	if search {
		payload["tools"] = []any{map[string]any{"googleSearch": struct{}{}}}
		payload["generationConfig"].(map[string]any)["responseMimeType"] = "text/plain"
	}
	if includeTools && len(r.Tools) > 0 {
		payload["tools"] = []any{map[string]any{"functionDeclarations": r.Tools}}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, ErrConfig
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+r.Call.Model+":generateContent", bytes.NewReader(body))
	if err != nil {
		return nil, ErrConfig
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.key)
	return req, nil
}

func (c Client) Generate(ctx context.Context, r Request) ([]byte, error) {
	return c.GenerateWith(ctx, r, nil)
}

func (c Client) GenerateWith(ctx context.Context, r Request, claim func(pgx.Tx) error) ([]byte, error) {
	if r.Call.World && len(r.Tools) > 0 {
		return nil, ErrConfig
	}
	contents, err := initialContents(r)
	if err != nil {
		return nil, err
	}
	toolsEnabled := len(r.Tools) > 0 && r.HandleTool != nil && r.MaxToolRounds > 0
	maxRounds := 0
	if toolsEnabled {
		maxRounds = min(r.MaxToolRounds, maxToolRoundsCap)
	}
	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = defaultHTTPClient()
	}
	for round := 0; round <= maxRounds; round++ {
		includeTools := toolsEnabled && round < maxRounds
		req, err := c.request(ctx, r, contents, includeTools, false)
		if err != nil {
			return nil, err
		}
		roundClaim := claim
		roundCall := r.Call
		roundCall.ToolRound = round
		if round > 0 {
			roundClaim = nil
			roundCall.ExtraInput = extraToolRoundInput
		}
		id, err := c.ledger.ReserveWith(ctx, roundCall, roundClaim)
		if err != nil {
			return nil, err
		}
		res := send(httpClient, req, includeTools, false)
		errCode := failureCode(r.Call.World, ctx, res.timedOut, res.err)
		var toolNames []string
		for _, call := range res.calls {
			toolNames = append(toolNames, call.Name)
		}
		settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		settleErr := c.ledger.SettleWithMeta(settle, id, res.usage, errCode, store.SettleMeta{
			ToolCalls:    toolNames,
			FinishReason: res.finishReason,
		})
		cancel()
		if settleErr != nil {
			return nil, ErrTemporary
		}
		if res.usage != nil {
			rate := c.ledger.Rates[r.Call.Model]
			inCap, outCap := int64(12000)+int64(r.Call.Photos)*budget.PhotoInputTokens, int64(2048)
			if r.Call.World {
				inCap, outCap = 4000, 800
			} else if round > 0 {
				// Allow recalled episode/letter context on follow-up tool rounds.
				inCap += extraToolRoundInput
			}
			over := res.usage.Input > inCap || res.usage.Output > outCap || res.usage.Thinking > rate.Cap
			if rate.Level != "" {
				combinedCap := outCap + rate.Cap
				over = res.usage.Input > inCap || res.usage.Output > combinedCap || res.usage.Thinking > combinedCap-res.usage.Output
			}
			if over {
				return nil, ErrResponse
			}
		}
		if res.err != nil {
			return nil, res.err
		}
		if len(res.calls) == 0 {
			return res.text, nil
		}
		if !includeTools || len(res.calls) > maxToolCallsPerRound {
			return nil, ErrResponse
		}
		// Keep raw model content (including thoughtSignature) intact for Gemini multi-turn tool calls.
		contents = append(contents, res.content)
		responseParts := make([]any, 0, len(res.calls))
		for _, call := range res.calls {
			out, hErr := r.HandleTool(ctx, call.Name, call.Args)
			if hErr != nil || out == nil {
				out = map[string]any{"error": "unavailable"}
			}
			responseParts = append(responseParts, map[string]any{
				"functionResponse": map[string]any{
					"name":     call.Name,
					"response": out,
				},
			})
		}
		contents = append(contents, map[string]any{"role": "user", "parts": responseParts})
	}
	return nil, ErrResponse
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

type SearchResult struct {
	Text        string `json:"text"`
	Suggestions string `json:"suggestions"`
}

func (c Client) Search(ctx context.Context, call store.Call, prompt string, claim func(pgx.Tx) error) (SearchResult, error) {
	var empty SearchResult
	call.Model = c.ledger.ActiveModel(ctx, call.Model)
	if call.Reason != "work_search" || call.World || call.DryRun || !searchModel.MatchString(call.Model) {
		return empty, ErrConfig
	}
	r := Request{Call: call, Text: prompt}
	contents, err := initialContents(r)
	if err != nil {
		return empty, err
	}
	req, err := c.request(ctx, r, contents, false, true)
	if err != nil {
		return empty, err
	}
	id, err := c.ledger.ReserveWith(ctx, call, claim)
	if err != nil {
		return empty, err
	}
	res := send(c.httpClient, req, false, true)
	settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err = c.ledger.SettleWithMeta(settle, id, res.usage, failureCode(false, ctx, res.timedOut, res.err), store.SettleMeta{SearchQueries: res.queries, FinishReason: res.finishReason}); err != nil {
		return empty, ErrTemporary
	}
	if res.err != nil {
		return empty, res.err
	}
	return SearchResult{Text: string(res.text), Suggestions: res.suggestions}, nil
}

type sendResult struct {
	finishReason string
	queries      *int
	suggestions  string
	text         []byte
	content      json.RawMessage
	calls        []toolCall
	usage        *budget.Usage
	timedOut     bool
	err          error
}

func send(client *http.Client, req *http.Request, allowTools, search bool) (out sendResult) {
	resp, err := client.Do(req)
	if err != nil {
		var netErr net.Error
		timedOut := errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout())
		return sendResult{timedOut: timedOut, err: ErrTemporary}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == 429 || resp.StatusCode >= 500 {
		return sendResult{err: ErrTemporary}
	}
	if resp.StatusCode != 200 {
		return sendResult{err: ErrConfig}
	}
	var result struct {
		Candidates []struct {
			GroundingMetadata struct {
				WebSearchQueries []string
				SearchEntryPoint struct{ RenderedContent string }
			}
			FinishReason string
			Content      json.RawMessage
		}
		UsageMetadata struct {
			PromptTokenCount, CachedContentTokenCount, CandidatesTokenCount, ThoughtsTokenCount, TotalTokenCount, ToolUsePromptTokenCount int64
			ServiceTier                                                                                                                   string
		}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &result) != nil {
		return sendResult{err: ErrResponse}
	}
	// A truncated or invalid answer can still report billable searches.
	if search && len(result.Candidates) == 1 && result.Candidates[0].GroundingMetadata.WebSearchQueries != nil {
		count := len(result.Candidates[0].GroundingMetadata.WebSearchQueries)
		defer func() { out.queries = &count }()
	}
	m := result.UsageMetadata
	if search {
		if m.ToolUsePromptTokenCount < 0 || m.PromptTokenCount < 1 || m.PromptTokenCount > math.MaxInt64-m.ToolUsePromptTokenCount {
			return sendResult{err: ErrResponse}
		}
		m.PromptTokenCount += m.ToolUsePromptTokenCount
	}
	if m.ServiceTier != "flex" || m.PromptTokenCount < 1 || m.CachedContentTokenCount < 0 || m.CachedContentTokenCount > m.PromptTokenCount || m.CandidatesTokenCount < 1 || m.ThoughtsTokenCount < 0 {
		return sendResult{err: ErrResponse}
	}
	if m.PromptTokenCount > math.MaxInt64-m.CandidatesTokenCount || m.PromptTokenCount+m.CandidatesTokenCount > math.MaxInt64-m.ThoughtsTokenCount || m.TotalTokenCount != m.PromptTokenCount+m.CandidatesTokenCount+m.ThoughtsTokenCount {
		return sendResult{err: ErrResponse}
	}
	usage := &budget.Usage{Input: m.PromptTokenCount, Cached: m.CachedContentTokenCount, Output: m.CandidatesTokenCount, Thinking: m.ThoughtsTokenCount}
	var finishReason string
	if len(result.Candidates) > 0 {
		finishReason = result.Candidates[0].FinishReason
	}
	if len(result.Candidates) != 1 || finishReason != "STOP" {
		return sendResult{usage: usage, finishReason: finishReason, err: ErrResponse}
	}
	var parsedContent struct {
		Parts []struct {
			Text         string
			Thought      bool
			FunctionCall *toolCall
		}
	}
	if json.Unmarshal(result.Candidates[0].Content, &parsedContent) != nil {
		return sendResult{usage: usage, finishReason: finishReason, err: ErrResponse}
	}
	var text []byte
	var calls []toolCall
	for _, p := range parsedContent.Parts {
		if p.FunctionCall != nil {
			calls = append(calls, *p.FunctionCall)
			continue
		}
		if !p.Thought {
			text = append(text, p.Text...)
		}
	}
	if len(calls) > 0 {
		if !allowTools {
			return sendResult{usage: usage, finishReason: finishReason, err: ErrResponse}
		}
		return sendResult{content: result.Candidates[0].Content, calls: calls, usage: usage, finishReason: finishReason}
	}
	if search {
		m := result.Candidates[0].GroundingMetadata
		if len(m.WebSearchQueries) == 0 || len(text) == 0 || m.SearchEntryPoint.RenderedContent == "" {
			return sendResult{usage: usage, err: ErrResponse}
		}
		return sendResult{usage: usage, text: text, finishReason: finishReason, suggestions: m.SearchEntryPoint.RenderedContent}
	}
	if !json.Valid(text) {
		return sendResult{usage: usage, finishReason: finishReason, err: ErrResponse}
	}
	return sendResult{text: text, usage: usage, finishReason: finishReason}
}
