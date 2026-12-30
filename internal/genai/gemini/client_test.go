package gemini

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

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
)

func TestWire(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("x-goog-api-key") != "AQ.synthetic-key_1" {
			t.Error("unexpected authentication header")
		}
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  struct{ ThinkingBudget int }
				ResponseSchema  map[string]any
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.ServiceTier != "flex" || body.GenerationConfig.MaxOutputTokens != 2048 || body.GenerationConfig.ThinkingConfig.ThinkingBudget != 64 || body.GenerationConfig.ResponseSchema["type"] != "OBJECT" {
			t.Error("missing limits or responseSchema")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":42,"cachedContentTokenCount":30,"candidatesTokenCount":8,"thoughtsTokenCount":6,"totalTokenCount":56,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, CachedInput: 100000, Output: 2000000, Thinking: 3000000, Cap: 64}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 90000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}
	c := New(l, "bad\nkey")
	c.endpoint = srv.URL + "/"
	r := Request{Text: "synthetic", ResponseSchema: map[string]any{"type": "OBJECT"}, Call: store.Call{Model: "gemini-test", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1}}
	if _, err := c.Generate(ctx, r); !errors.Is(err, ErrConfig) {
		t.Fatal("bad key accepted", err)
	}
	c.key = "AQ.synthetic-key_1"
	data, err := c.Generate(ctx, r)
	if err != nil || string(data) != "{}" {
		t.Fatal(err)
	}
	for _, bad := range []Request{
		{Text: strings.Repeat("x", 20001), Call: r.Call},
		{Text: strings.Repeat("x", 4001), Call: store.Call{World: true, Model: "gemini-test"}},
		{Text: "test", Call: store.Call{Model: "unknown"}},
		{Text: "test", Call: r.Call, Images: [][]byte{{1}}},
	} {
		if _, err := c.Generate(ctx, bad); err == nil {
			t.Fatal("invalid request")
		}
	}
	// (12*1e6 + 30*1e5 + 8*2e6 + 6*3e6)/1e6 = 12 + 3 + 16 + 18 = 49
	// saved_micros = ((1e6 - 1e5) * 30) / 1e6 = 27
	var amount, cached, saved int64
	var finishReason string
	if err := p.QueryRow(ctx, "SELECT sum(settled_micros)::bigint, sum(cached_tokens)::bigint, sum((trigger_meta->>'saved_micros')::bigint)::bigint, min(trigger_meta->>'finish_reason') FROM ai_budget_ledger HAVING count(*)=1").Scan(&amount, &cached, &saved, &finishReason); err != nil || amount != 49 || cached != 30 || saved != 27 || finishReason != "STOP" || calls.Load() != 1 {
		t.Fatalf("expected amount=49 cached=30 saved=27 finish=STOP calls=1, got amount=%d cached=%d saved=%d finish=%q calls=%d err=%v", amount, cached, saved, finishReason, calls.Load(), err)
	}
	badCached := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":10,"cachedContentTokenCount":11,"candidatesTokenCount":1,"thoughtsTokenCount":0,"totalTokenCount":11,"serviceTier":"flex"}}`))
	}))
	defer badCached.Close()
	c.endpoint = badCached.URL + "/"
	if _, err := c.Generate(ctx, r); !errors.Is(err, ErrResponse) {
		t.Fatalf("expected ErrResponse when cached > prompt, got %v", err)
	}
}

func TestReservationGate(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "private", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	r := Request{Text: "private", Call: store.Call{World: true, Model: "gemini-test", Ref: 1, Attempt: 1, Persona: "synthetic", Reason: "world_tick_regular"}}
	for _, paused := range []bool{true, false} {
		models := []string{}
		if paused {
			models = append(models, r.Call.Model)
		}
		if err := l.Configure(ctx, 50000, models, paused); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Generate(ctx, r); !errors.Is(err, budget.ErrLimit) {
			t.Fatal(err)
		}
	}
	if err := l.Configure(ctx, 50000, []string{r.Call.Model}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GenerateWith(ctx, r, func(pgx.Tx) error { return ErrConfig }); !errors.Is(err, ErrConfig) || calls.Load() != 0 {
		t.Fatal(err)
	}
	if _, err := c.Generate(ctx, r); !errors.Is(err, ErrTemporary) || calls.Load() != 1 {
		t.Fatal(err)
	}
	var failedOK bool
	if err := p.QueryRow(ctx, "SELECT trigger_meta->>'diagnostic'='http_503' AND status='failed' AND error_code='E_WORLD' AND settled_micros IS NULL AND COALESCE(settled_micros,reserved_micros)=4800 FROM ai_budget_ledger").Scan(&failedOK); err != nil || !failedOK {
		t.Fatalf("expected failed world ledger entry with conservative reservation: %v %v", failedOK, err)
	}
}

func TestHeliumThinkingLevelWire(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var step atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  map[string]any
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil ||
			body.ServiceTier != "flex" ||
			body.GenerationConfig.MaxOutputTokens != 4096 ||
			body.GenerationConfig.ThinkingConfig["thinkingLevel"] != "low" {
			t.Errorf("unexpected helium payload: %+v", body)
		}
		if _, hasBudget := body.GenerationConfig.ThinkingConfig["thinkingBudget"]; hasBudget {
			t.Error("thinkingBudget must be omitted when thinkingLevel is set")
		}
		if step.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":14048,"candidatesTokenCount":1500,"thoughtsTokenCount":2400,"totalTokenCount":17948,"serviceTier":"flex"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":1000,"candidatesTokenCount":2000,"thoughtsTokenCount":2097,"totalTokenCount":5097,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-helium": {Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 100000, []string{"gemini-helium"}, false); err != nil {
		t.Fatal(err)
	}
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	req := Request{Text: "synthetic", Images: [][]byte{{1}}, Call: store.Call{Photos: 1, Model: "gemini-helium", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1}}
	data, err := c.Generate(ctx, req)
	if err != nil || string(data) != "{}" {
		t.Fatalf("valid combined output+thinking rejected: %s %v", data, err)
	}
	var settled int64
	if err := p.QueryRow(ctx, "SELECT settled_micros FROM ai_budget_ledger LIMIT 1").Scan(&settled); err != nil || settled != 25161 {
		t.Fatalf("unexpected settled cost: %d %v", settled, err)
	}
	req.Call.Attempt = 2
	if _, err := c.Generate(ctx, req); !errors.Is(err, ErrResponse) {
		t.Fatalf("expected ErrResponse on combined overflow, got %v", err)
	}
}

func TestHeliumThinkingLevelWorldAndInt64Overflow(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var step atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  map[string]any
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil ||
			body.ServiceTier != "flex" ||
			body.GenerationConfig.MaxOutputTokens != 2848 ||
			body.GenerationConfig.ThinkingConfig["thinkingLevel"] != "low" {
			t.Errorf("unexpected helium world payload: %+v", body)
		}
		if step.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":1000,"candidatesTokenCount":700,"thoughtsTokenCount":1500,"totalTokenCount":3200,"serviceTier":"flex"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":9223372036854775806,"thoughtsTokenCount":2,"totalTokenCount":-9223372036854775807,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-helium": {Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"}}}
	if err := l.Configure(ctx, 100000, []string{"gemini-helium"}, false); err != nil {
		t.Fatal(err)
	}
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	req := Request{Text: "synthetic", Call: store.Call{World: true, Model: "gemini-helium", Ref: 1, Persona: "a", Reason: "world_tick_regular", Attempt: 1}}
	data, err := c.Generate(ctx, req)
	if err != nil || string(data) != "{}" {
		t.Fatalf("valid world helium call failed: %s %v", data, err)
	}
	req.Call.Attempt = 2
	// Overflowing sum is now rejected directly in send() before settlement.
	if _, err := c.Generate(ctx, req); !errors.Is(err, ErrResponse) {
		t.Fatalf("expected ErrResponse on int64 near-max combined usage, got %v", err)
	}
	var failedAttempt2 bool
	if err := p.QueryRow(ctx, "SELECT trigger_meta->>'diagnostic'='invalid_usage' AND status='failed' AND error_code='E_WORLD' AND settled_micros IS NULL FROM ai_budget_ledger WHERE attempt_no=2").Scan(&failedAttempt2); err != nil || !failedAttempt2 {
		t.Fatalf("expected attempt 2 to be rejected by send() overflow guard: %v %v", failedAttempt2, err)
	}
}

func TestToolCallingLoopPrefixAndCaps(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	l := store.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 2000000, Thinking: 3000000, Cap: 64}}}
	if err := l.Configure(ctx, 200000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}

	var step atomic.Int32
	var firstPrefix string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Contents []json.RawMessage `json:"contents"`
			Tools    []json.RawMessage `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
			return
		}
		switch step.Add(1) {
		case 1:
			firstPrefix = string(body.Contents[0])
			if len(body.Tools) != 1 || len(body.Contents) != 1 {
				t.Errorf("turn 1 unexpected tools=%d contents=%d", len(body.Tools), len(body.Contents))
			}
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"functionCall":{"name":"recall_our_letters","args":{"must_any_groups":[["coffee"]]}},"thoughtSignature":"sig-abc"}]}}],"usageMetadata":{"promptTokenCount":50,"candidatesTokenCount":10,"thoughtsTokenCount":0,"totalTokenCount":60,"serviceTier":"flex"}}`))
		case 2:
			if string(body.Contents[0]) != firstPrefix {
				t.Errorf("turn 2 altered prefix content for implicit cache")
			}
			if len(body.Tools) != 1 || len(body.Contents) != 3 {
				t.Errorf("turn 2 unexpected tools=%d contents=%d", len(body.Tools), len(body.Contents))
			}
			if !strings.Contains(string(body.Contents[1]), `"thoughtSignature":"sig-abc"`) {
				t.Errorf("turn 2 lost thoughtSignature: %s", body.Contents[1])
			}
			if !strings.Contains(string(body.Contents[2]), `"error":"unavailable"`) {
				t.Errorf("turn 2 expected safe unavailable error: %s", body.Contents[2])
			}
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"functionCall":{"name":"recall_world_history","args":{}}}]}}],"usageMetadata":{"promptTokenCount":13500,"candidatesTokenCount":10,"thoughtsTokenCount":0,"totalTokenCount":13510,"serviceTier":"flex"}}`))
		case 3:
			if len(body.Tools) != 0 || len(body.Contents) != 5 {
				t.Errorf("turn 3 must omit tools: tools=%d contents=%d", len(body.Tools), len(body.Contents))
			}
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"text":"{\"reply_paragraphs\":[[\"ok\"]]}"}]}}],"usageMetadata":{"promptTokenCount":15000,"candidatesTokenCount":1500,"thoughtsTokenCount":64,"totalTokenCount":16564,"serviceTier":"flex"}}`))
		}
	}))
	defer srv.Close()

	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	var logs strings.Builder
	c.events = &logs
	var claims atomic.Int32
	var toolCalls atomic.Int32
	req := Request{
		Text: "synthetic prompt",
		Call: store.Call{Model: "gemini-test", Ref: 1, User: 1, Persona: "a", Thread: 1, Reason: "user_letter_reply", Attempt: 1},
		Tools: []genai.Tool{{
			Name:        "recall_our_letters",
			Description: "search",
			Parameters:  map[string]any{"type": "OBJECT"},
		}},
		MaxToolRounds: 5, // must clamp to 2
		HandleTool: func(_ context.Context, name string, _ json.RawMessage) (map[string]any, error) {
			if toolCalls.Add(1) == 1 {
				return nil, errors.New("raw db error must not leak")
			}
			return map[string]any{"results": []string{"hit"}}, nil
		},
	}
	data, err := c.GenerateWith(ctx, req, func(pgx.Tx) error {
		claims.Add(1)
		return nil
	})
	if err != nil || string(data) != `{"reply_paragraphs":[["ok"]]}` {
		t.Fatalf("unexpected result: %s %v", data, err)
	}
	if claims.Load() != 1 || toolCalls.Load() != 2 || step.Load() != 3 {
		t.Fatalf("claims=%d toolCalls=%d steps=%d", claims.Load(), toolCalls.Load(), step.Load())
	}
	var ledgerOK bool
	if err := p.QueryRow(ctx, "SELECT count(*)=3 AND min(reserved_micros)=24288 AND max(reserved_micros)=28288 FROM ai_budget_ledger WHERE status='settled'").Scan(&ledgerOK); err != nil || !ledgerOK {
		t.Fatalf("expected 3 settled ledger rows with expanded follow-up reservation: %v (%v)", ledgerOK, err)
	}
	var metaOK bool
	if err := p.QueryRow(ctx, "SELECT count(*)=1 FROM ai_budget_ledger WHERE (trigger_meta->>'tool_round')::int=0 AND trigger_meta->'tool_calls' ? 'recall_our_letters' AND NOT (trigger_meta::text LIKE '%coffee%')").Scan(&metaOK); err != nil || !metaOK {
		t.Fatalf("expected tool call name telemetry without args: %v (%v)", metaOK, err)
	}
	var notPaused bool
	if err := p.QueryRow(ctx, "SELECT NOT ai_calls_paused FROM app_settings").Scan(&notPaused); err != nil || !notPaused {
		t.Fatalf("follow-up tool round unexpectedly paused AI calls: %v (%v)", notPaused, err)
	}
	rows, err := l.ListCalls(ctx, store.CallFilter{})
	if err != nil || len(rows) != 3 {
		t.Fatal(err)
	}
	for _, row := range rows {
		if !strings.Contains(logs.String(), `"call_id":"`+row.ID+`","model":"`+row.Model+`","reason":"`+row.Reason+`"`) {
			t.Error("audit reason mismatch")
		}
	}
	worldReq := req
	worldReq.Call.World = true
	if _, err := c.Generate(ctx, worldReq); !errors.Is(err, ErrConfig) {
		t.Fatalf("world call with tools must fail closed: %v", err)
	}
}

func TestSearchLimit(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	const model = "gemini-helium"
	l := store.Ledger{Pool: p, Rates: budget.Rates{model: {Input: 10000, Output: 10000, Thinking: 10000, Cap: 64, Level: "low"}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 1000000, []string{model}, false); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 2 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"MAX_TOKENS","groundingMetadata":{"webSearchQueries":["a","b"]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`))
			return
		}
		var body struct {
			ServiceTier      string
			Tools            []struct{ GoogleSearch json.RawMessage }
			GenerationConfig struct {
				ResponseMimeType string
				MaxOutputTokens  int
				ResponseSchema   json.RawMessage
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.ServiceTier != "flex" || len(body.Tools) != 1 || body.Tools[0].GoogleSearch == nil || body.GenerationConfig.MaxOutputTokens != 8192 || body.GenerationConfig.ResponseMimeType == "application/json" || len(body.GenerationConfig.ResponseSchema) != 0 {
			t.Error("missing grounded Flex request")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"Film"}]},"groundingMetadata":{"webSearchQueries":["a","b"],"searchEntryPoint":{"renderedContent":"<div>suggestions</div>"}}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"toolUsePromptTokenCount":4,"totalTokenCount":54,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	call := store.Call{Model: model, Ref: 1, Thread: 1, Persona: "a", User: 1, Attempt: 1, Reason: "work_search"}
	if req, err := c.request(ctx, Request{Text: "synthetic", Call: call, ResponseSchema: map[string]any{"type": "OBJECT"}}, []any{}, false, true); err != nil {
		t.Fatal(err)
	} else {
		var body struct {
			GenerationConfig struct {
				ResponseSchema json.RawMessage
			}
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil || len(body.GenerationConfig.ResponseSchema) != 0 {
			t.Fatalf("expected responseSchema omitted on search request, got %s err=%v", body.GenerationConfig.ResponseSchema, err)
		}
	}
	got, err := c.Search(ctx, call, "synthetic", nil)
	if err != nil || got.Text != "Film" || got.Suggestions == "" {
		t.Fatal(err, got)
	}
	var reserved int
	if err = p.QueryRow(ctx, "SELECT reserved_micros FROM ai_budget_ledger").Scan(&reserved); err != nil || reserved != 282 {
		t.Fatal(reserved, err)
	}
	s, err := l.GetSettings(ctx)
	if err != nil || s.SearchQueries != 2 || s.SearchPending != 0 {
		t.Fatal(err, s)
	}
	if _, err = c.Search(ctx, call, "synthetic", nil); !errors.Is(err, ErrResponse) {
		t.Fatal(err)
	}
	s, err = l.GetSettings(ctx)
	if err != nil || s.SearchQueries != 4 || s.SearchPending != 0 {
		t.Fatal("lost known search count", s, err)
	}
	if _, err = p.Exec(ctx, "UPDATE ai_budget_ledger SET search_queries=1500"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Search(ctx, call, "synthetic", nil); !errors.Is(err, budget.ErrLimit) || calls.Load() != 2 {
		t.Fatal("cap bypassed", err)
	}

	if _, err = p.Exec(ctx, "UPDATE ai_budget_ledger SET started_at=date_trunc('month',now(),'UTC')-interval '1 day'"); err != nil {
		t.Fatal(err)
	}
	if _, err = l.Reserve(ctx, call); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Search(ctx, call, "synthetic", nil); !errors.Is(err, budget.ErrLimit) || calls.Load() != 2 {
		t.Fatal("unsettled request did not block", err)
	}
}

func TestCommentaryDiagnostics(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	const model = "gemini-4-neon"
	ledger := store.Ledger{Pool: p, Rates: budget.Rates{model: {Input: 1000000, Output: 1000000, Thinking: 1000000, Cap: 2048, Level: "low"}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	responses := []string{
		`{"promptFeedback":{"blockReason":"SAFETY","blockReasonMessage":"PRIVATE"}}`,
		`{"candidates":[{"finishReason":"PRIVATE"}]}`,
		`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":5000,"thoughtsTokenCount":3000,"totalTokenCount":8100,"serviceTier":"flex"}}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ GenerationConfig struct{ MaxOutputTokens int } }
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.GenerationConfig.MaxOutputTokens != 8192 || r.URL.Path != "/gemini-4-neon:generateContent" {
			t.Error("incorrect model or commentary limit")
		}
		n := int(calls.Add(1))
		if n <= len(responses) {
			_, _ = w.Write([]byte(responses[n-1]))
		}
	}))
	defer srv.Close()
	c := New(ledger, "PRIVATE")
	var logs strings.Builder
	c.events = &logs
	c.endpoint = srv.URL + "/"
	req := Request{Text: "PRIVATE", Call: store.Call{Reason: "work_commentary", Thread: 1, Ref: 1, User: 1, Persona: "a", Model: model, Attempt: 1}}
	if err := ledger.Configure(ctx, 28191, []string{model}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Generate(ctx, req); !errors.Is(err, budget.ErrLimit) || calls.Load() != 0 {
		t.Fatal("insufficient budget", err)
	}
	if err := ledger.Configure(ctx, 90000, []string{model}, false); err != nil {
		t.Fatal(err)
	}
	for i := range responses {
		data, err := c.Generate(ctx, req)
		if i < 2 && !errors.Is(err, ErrResponse) || i == 2 && (err != nil || string(data) != "{}") {
			t.Fatal(i, err)
		}
	}
	rows, err := ledger.ListCalls(ctx, store.CallFilter{})
	if err != nil || len(rows) != 3 || rows[2].Diagnostic == nil || *rows[2].Diagnostic != "prompt_blocked" || rows[1].FinishReason == nil || *rows[1].FinishReason != "UNKNOWN" || rows[0].Reserved != 28192 {
		t.Fatal("unexpected diagnostics", err)
	}
	for _, part := range []string{"gemini_call", rows[0].ID, model, "SAFETY", "prompt_blocked", "generation_stopped", "STOP"} {
		if !strings.Contains(logs.String(), part) || strings.Contains(logs.String(), "PRIVATE") {
			t.Fatal("unsafe or missing call event")
		}
	}
}

func TestLateFailures(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	const model = "gemini-helium"
	l := store.Ledger{Pool: p, Rates: budget.Rates{model: {Input: 10000, Output: 10000}}}
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'); INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`); err != nil {
		t.Fatal(err)
	}
	if err := l.Configure(ctx, 90000, []string{model}, false); err != nil {
		t.Fatal(err)
	}
	var step atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if step.Add(1) == 1 {
			parts := strings.Repeat(`{"functionCall":{"name":"recall_our_letters"}},`, 5)
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[` + strings.TrimSuffix(parts, ",") + `]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	c := New(l, "synthetic")
	c.endpoint = srv.URL + "/"
	req := Request{Text: "synthetic", Call: store.Call{Reason: "user_letter_reply", Persona: "a", Thread: 1, User: 1, Ref: 1, Model: model, Attempt: 1}, MaxToolRounds: 1, Tools: []genai.Tool{{Name: "recall_our_letters"}}, HandleTool: func(context.Context, string, json.RawMessage) (map[string]any, error) {
		t.Fatal("invalid batch executed")
		return nil, nil
	}}
	if _, err := c.Generate(ctx, req); !errors.Is(err, ErrResponse) {
		t.Fatal(err)
	}
	c.httpClient.Timeout = 500 * time.Millisecond
	if _, err := c.Generate(ctx, req); !errors.Is(err, ErrTemporary) {
		t.Error("body timeout", err)
	}
	var ok bool
	if err := p.QueryRow(ctx, `SELECT count(*) FILTER(WHERE error_code='E_GENERATION' AND trigger_meta->>'diagnostic'='invalid_response' AND output_tokens=8)=1 AND count(*) FILTER(WHERE error_code='E_TIMEOUT' AND trigger_meta->>'diagnostic'='timeout')=1 FROM ai_budget_ledger`).Scan(&ok); err != nil || !ok {
		t.Fatal("late failures missing", err)
	}
}
