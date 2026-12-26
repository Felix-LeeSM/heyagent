package gemini

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
)

func TestWire(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ServiceTier      string
			GenerationConfig struct {
				MaxOutputTokens int
				ThinkingConfig  struct{ ThinkingBudget int }
			}
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.ServiceTier != "flex" || body.GenerationConfig.MaxOutputTokens != 2048 || body.GenerationConfig.ThinkingConfig.ThinkingBudget != 64 {
			t.Error("missing limits")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{}"}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"thoughtsTokenCount":6,"totalTokenCount":56,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	c := New(store.Ledger{Rates: budget.Rates{"gemini-test": {Input: 1, Output: 1, Thinking: 1, Cap: 64}}}, "synthetic")
	c.endpoint = srv.URL + "/"
	r := Request{Text: "test", Call: store.Call{Model: "gemini-test"}}
	req, err := c.request(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	data, u, err := send(srv.Client(), req)
	if err != nil || string(data) != "{}" || *u != (budget.Usage{Input: 42, Output: 8, Thinking: 6}) {
		t.Fatal(err)
	}
	for _, bad := range []Request{
		{Text: strings.Repeat("x", 12001), Call: r.Call},
		{Text: strings.Repeat("x", 4001), Call: store.Call{World: true, Model: "gemini-test"}},
		{Text: "test", Call: store.Call{Model: "unknown"}},
		{Text: "test", Call: r.Call, Images: [][]byte{{1}}},
	} {
		if _, err := c.request(t.Context(), bad); err == nil {
			t.Fatal("invalid request")
		}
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
	var total int64
	if err := p.QueryRow(ctx, "SELECT sum(settled_micros)::bigint FROM ai_budget_ledger").Scan(&total); err != nil || total != 4800 {
		t.Fatal(total, err)
	}
}
