package localqwen

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
)

func TestLocalQwenWireAndLedger(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected method/path: %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			Model          string  `json:"model"`
			Stream         bool    `json:"stream"`
			Temperature    float64 `json:"temperature"`
			MaxTokens      int     `json:"max_tokens"`
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.Model != "qwen35-9b" || body.Stream || body.ResponseFormat.Type != "json_object" || len(body.Messages) != 1 || body.Messages[0].Role != "user" {
			t.Errorf("unexpected payload: %+v", body)
		}
		if n == 1 {
			if body.MaxTokens != 2048 || body.Temperature != 0.2 {
				t.Errorf("expected reply max_tokens 2048 and temperature 0.2, got %d %v", body.MaxTokens, body.Temperature)
			}
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"ok\":true}"}}],"usage":{"prompt_tokens":42,"completion_tokens":8}}`))
			return
		}
		if body.MaxTokens != 800 || body.Temperature != 0.6 {
			t.Errorf("expected world max_tokens 800 and temperature 0.6, got %d %v", body.MaxTokens, body.Temperature)
		}
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"status\":\"fine\"}"}}]}`))
	}))
	defer srv.Close()

	l := store.Ledger{Pool: p}
	c, err := New(l, srv.URL+"/v1", "qwen35-9b")
	if err != nil {
		t.Fatal(err)
	}
	var _ genai.Client = c

	replyReq := genai.Request{
		Text: "synthetic reply",
		Call: store.Call{Model: "qwen35-9b", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1},
	}
	data, err := c.GenerateWith(ctx, replyReq, nil)
	if err != nil || string(data) != `{"ok":true}` {
		t.Fatalf("reply call failed: %q %v", data, err)
	}

	worldReq := genai.Request{
		Text: "synthetic world",
		Call: store.Call{World: true, Model: "qwen35-9b", Ref: 1, Persona: "a", Reason: "world_tick_regular", Attempt: 1},
	}
	data, err = c.GenerateWith(ctx, worldReq, nil)
	if err != nil || string(data) != `{"status":"fine"}` {
		t.Fatalf("world call failed: %q %v", data, err)
	}

	var ok bool
	if err := p.QueryRow(ctx, `SELECT tier='local' AND status='settled' AND reserved_micros=0 AND settled_micros=0
		AND input_tokens=42 AND output_tokens=8 AND thinking_tokens=0
		FROM ai_budget_ledger WHERE purpose='reply'`).Scan(&ok); err != nil || !ok {
		t.Fatalf("unexpected reply ledger row: %v %v", ok, err)
	}
	if err := p.QueryRow(ctx, `SELECT tier='local' AND status='settled' AND reserved_micros=0 AND settled_micros=0
		AND input_tokens IS NULL AND output_tokens IS NULL AND thinking_tokens IS NULL
		FROM ai_budget_ledger WHERE purpose='world_tick'`).Scan(&ok); err != nil || !ok {
		t.Fatalf("unexpected world ledger row: %v %v", ok, err)
	}
}

func TestLocalQwenPreSendRejections(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	l := store.Ledger{Pool: p}
	for _, tc := range []struct {
		name     string
		endpoint string
		model    string
	}{
		{"https", "https://127.0.0.1:18125/v1", "qwen35-9b"},
		{"non-loopback", "http://example.com:18125/v1", "qwen35-9b"},
		{"userinfo", "http://user:pass@127.0.0.1:18125/v1", "qwen35-9b"},
		{"query", "http://127.0.0.1:18125/v1?a=1", "qwen35-9b"},
		{"force-query", "http://127.0.0.1:18125/v1?", "qwen35-9b"},
		{"fragment", "http://127.0.0.1:18125/v1#x", "qwen35-9b"},
		{"empty-model", "http://127.0.0.1:18125/v1", ""},
		{"bad-model", "http://127.0.0.1:18125/v1", "bad model!"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(l, tc.endpoint, tc.model); !errors.Is(err, genai.ErrConfig) {
				t.Fatalf("expected ErrConfig for %s, got %v", tc.name, err)
			}
		})
	}

	c, err := New(l, srv.URL+"/v1", "qwen35-9b")
	if err != nil {
		t.Fatal(err)
	}
	base := store.Call{World: true, Model: "qwen35-9b", Ref: 1, Persona: "a", Reason: "world_tick_regular", Attempt: 1}
	for _, tc := range []struct {
		name string
		req  genai.Request
	}{
		{"model-mismatch", genai.Request{Text: "ok", Call: store.Call{World: true, Model: "other"}}},
		{"images-bytes", genai.Request{Text: "ok", Call: base, Images: [][]byte{{1}}}},
		{"photos-count", genai.Request{Text: "ok", Call: store.Call{Model: "qwen35-9b", Photos: 1}}},
		{"empty-text", genai.Request{Text: "", Call: base}},
		{"invalid-utf8", genai.Request{Text: string([]byte{0xff, 0xfe}), Call: base}},
		{"reply-overflow", genai.Request{Text: strings.Repeat("x", 12001), Call: store.Call{Model: "qwen35-9b"}}},
		{"world-overflow", genai.Request{Text: strings.Repeat("x", 4001), Call: base}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.GenerateWith(ctx, tc.req, nil); !errors.Is(err, genai.ErrConfig) {
				t.Fatalf("expected ErrConfig for %s, got %v", tc.name, err)
			}
		})
	}

	claimErr := errors.New("claim rejected")
	if _, err := c.GenerateWith(ctx, genai.Request{Text: "ok", Call: base}, func(pgx.Tx) error { return claimErr }); !errors.Is(err, claimErr) {
		t.Fatalf("expected claim error, got %v", err)
	}
	var rows int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM ai_budget_ledger").Scan(&rows); err != nil || rows != 0 || calls.Load() != 0 {
		t.Fatalf("expected 0 rows and 0 HTTP calls, got rows=%d calls=%d (%v)", rows, calls.Load(), err)
	}
}

func TestLocalQwenResponseErrorsAndPrivacy(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	const canary = "CANARY_SECRET_SYNTHETIC_999"

	var redirectHits atomic.Int32
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirectHits.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{}"}}]}`))
	}))
	defer redirectTarget.Close()

	l := store.Ledger{Pool: p}
	base := store.Call{World: true, Model: "qwen35-9b", Ref: 1, Persona: "a", Reason: "world_tick_regular", Attempt: 1}

	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		wantErr error
		timeout bool
	}{
		{"empty-choices", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[]}`))
		}, genai.ErrResponse, false},
		{"length-stop", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"length","message":{"content":"{}"}}]}`))
		}, genai.ErrResponse, false},
		{"markdown-json", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"` + "```json\\n{}\\n```" + `"}}]}`))
		}, genai.ErrResponse, false},
		{"multi-json", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{}{}"}}]}`))
		}, genai.ErrResponse, false},
		{"json-array", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"[1,2]"}}]}`))
		}, genai.ErrResponse, false},
		{"oversize", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("a", (1<<20)+10)))
		}, genai.ErrResponse, false},
		{"redirect", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, redirectTarget.URL, http.StatusFound)
		}, genai.ErrConfig, false},
		{"bad-request", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, canary, http.StatusBadRequest)
		}, genai.ErrConfig, false},
		{"rate-limit", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, canary, http.StatusTooManyRequests)
		}, genai.ErrTemporary, false},
		{"server-error", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, canary, http.StatusInternalServerError)
		}, genai.ErrTemporary, false},
		{"timeout", func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
		}, genai.ErrTemporary, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			c, err := New(l, srv.URL+"/v1", "qwen35-9b")
			if err != nil {
				t.Fatal(err)
			}
			callCtx := ctx
			if tc.timeout {
				var cancel context.CancelFunc
				callCtx, cancel = context.WithTimeout(ctx, 50*time.Millisecond)
				defer cancel()
			}
			_, err = c.GenerateWith(callCtx, genai.Request{Text: canary, Call: base}, nil)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
			if strings.Contains(err.Error(), canary) {
				t.Fatalf("error leaked canary string: %q", err.Error())
			}
		})
	}
	if redirectHits.Load() != 0 {
		t.Fatalf("redirect target received %d requests", redirectHits.Load())
	}
	var timedOutRows, reservedRows, failedRows int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM ai_budget_ledger WHERE status='failed' AND error_code='E_TIMEOUT' AND settled_micros IS NULL").Scan(&timedOutRows); err != nil || timedOutRows != 1 {
		t.Fatalf("expected 1 E_TIMEOUT failed row, got %d (%v)", timedOutRows, err)
	}
	if err := p.QueryRow(ctx, "SELECT count(*) FROM ai_budget_ledger WHERE status='reserved'").Scan(&reservedRows); err != nil || reservedRows != 0 {
		t.Fatalf("expected 0 reserved rows, got %d (%v)", reservedRows, err)
	}
	if err := p.QueryRow(ctx, "SELECT count(*) FROM ai_budget_ledger WHERE status='failed' AND settled_micros IS NULL").Scan(&failedRows); err != nil || failedRows != 11 {
		t.Fatalf("expected 11 failed rows with NULL settled_micros, got %d (%v)", failedRows, err)
	}
}

func TestLocalQwenSerializesAndCancelsWaiter(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var inFlight, maxInFlight atomic.Int32
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cur := inFlight.Add(1)
		for {
			prev := maxInFlight.Load()
			if cur <= prev || maxInFlight.CompareAndSwap(prev, cur) {
				break
			}
		}
		started <- struct{}{}
		<-release
		inFlight.Add(-1)
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"{\"ok\":true}"}}]}`))
	}))
	defer srv.Close()

	c, err := New(store.Ledger{Pool: p}, srv.URL+"/v1", "qwen35-9b")
	if err != nil {
		t.Fatal(err)
	}
	req := genai.Request{
		Text: "hello",
		Call: store.Call{World: true, Model: "qwen35-9b", Ref: 1, Persona: "a", Reason: "world_tick_regular", Attempt: 1},
	}

	firstDone := make(chan error, 1)
	go func() {
		_, err := c.GenerateWith(ctx, req, nil)
		firstDone <- err
	}()
	<-started

	waitCtx, cancel := context.WithTimeout(ctx, 40*time.Millisecond)
	defer cancel()
	if _, err := c.GenerateWith(waitCtx, req, nil); !errors.Is(err, genai.ErrTemporary) {
		t.Fatalf("expected cancelled waiter to return ErrTemporary, got %v", err)
	}

	secondDone := make(chan error, 1)
	go func() {
		_, err := c.GenerateWith(ctx, req, nil)
		secondDone <- err
	}()
	close(release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first call failed: %v", err)
	}
	<-started
	if err := <-secondDone; err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if maxInFlight.Load() != 1 {
		t.Fatalf("expected max in-flight 1, got %d", maxInFlight.Load())
	}
}
