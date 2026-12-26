package store

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"
)

func TestConcurrentEvents(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	c := Catalog{"1": "one", "2": "two", "3": "three", "4": "four"}
	done := make(chan error, 4)
	for _, works := range [][]string{{"1", "1", "2", "3"}, {"3", "4"}, {"1", "unknown"}, {"4"}} {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return c.Recommend(ctx, tx, "a", works, at) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	for range 4 {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return Settle(ctx, tx, "a", at.Add(96*time.Hour)) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		for days, want := range []int{3, 4, 5, 6, 6} {
			events, err := Snapshot(ctx, tx, "a", at.Add(time.Duration(days)*24*time.Hour))
			if err != nil {
				return err
			}
			if len(events) != want {
				t.Errorf("day %d got %d", days, len(events))
			}
			for _, e := range events {
				if c[e.Work] == "" {
					t.Error("noncatalog event")
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestActivityAndFence(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	ids := Population{"a"}
	w := Worker{Pool: p, Clock: func() time.Time { return at }}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if _, err := w.prepare(ctx, 0, "manual", at); err == nil {
		t.Fatal("before login")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	at = at.Add(336 * time.Hour)
	if _, err := w.prepare(ctx, 0, "manual", at); err == nil {
		t.Fatal("idle")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	r, err := w.prepare(ctx, 0, "catchup", at)
	if err != nil || !r.Catchup {
		t.Fatal(err)
	}
	if _, err = p.Exec(ctx, "UPDATE persona_world_state SET lease_generation=$1,lease_until=$2", r.Generation, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	save := func() error {
		return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return r.finish(ctx, tx, 0, at, scene{"a", "b", "c", "d", "e", "f"}, "") })
	}
	if err = save(); err != nil {
		t.Fatal(err)
	}
	if err = save(); err == nil {
		t.Fatal("duplicate finish")
	}
	if _, err = w.prepare(ctx, 0, "catchup", at); err == nil {
		t.Fatal("duplicate catchup")
	}
}

type localOnly struct {
	dest      *url.URL
	transport http.RoundTripper
}

func (l localOnly) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.URL.Scheme, req.URL.Host, req.Host = l.dest.Scheme, l.dest.Host, l.dest.Host
	return l.transport.RoundTrip(req)
}

func TestPublication(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	if err := (Population{"a"}).Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) > 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"Status\":\"walk\",\"Goal\":\"g\",\"Meal\":\"m\",\"Commute\":\"c\",\"Detail\":\"d\",\"Episode\":\"e\"}"}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localOnly{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Model: "gemini-test", Client: gemini.New(l, "synthetic")}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, budget.ErrLimit) || calls.Load() != 0 {
		t.Fatal(err)
	}
	if err = l.Configure(ctx, 90000, []string{w.Model}, false); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err == nil {
		t.Fatal("expected failure")
	}
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, ErrUnavailable) || calls.Load() != 2 {
		t.Fatal(err)
	}
	var ok bool
	if err = p.QueryRow(ctx, "SELECT version=1 AND current_status='walk' AND status='retrying' AND attempt_count=1 AND next_attempt_at=$1 FROM persona_world_state", at.Add(10*time.Minute)).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

func TestDensityMix(t *testing.T) {
	t.Parallel()
	for seed := range 16 {
		seen := map[string]bool{}
		for slot := range 40 {
			seen[density(int64(slot), seed)] = true
		}
		if len(seen) != 3 {
			t.Fatal(seed, seen)
		}
	}
}
