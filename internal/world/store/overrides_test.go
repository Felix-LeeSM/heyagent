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
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/Felix-LeeSM/heyagent/personas"
)

func TestWorldMemoryAndOverridesCRUD(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	sheets, err := personas.All()
	if err != nil || len(sheets) == 0 {
		t.Fatalf("load personas: %v", err)
	}
	base := sheets[0]
	now := time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC)
	if err := SeedWorld(ctx, p, now, []persona.Sheet{base}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,milestone_note,keywords)
VALUES($1,1,'2026-12-28','goal_progress_or_hiccup','initial episode','first milestone',ARRAY['tea','book'])`, base.PersonaID); err != nil {
		t.Fatal(err)
	}
	s := Store{Pool: p}

	goal := "updated goal"
	if err := s.UpdateScene(ctx, base.PersonaID, "updated scene", &goal, AdminAnchors{Meal: "soup", Commute: "walk", Detail: "scarf"}); err != nil {
		t.Fatalf("UpdateScene: %v", err)
	}
	if err := s.UpdateScene(ctx, base.PersonaID, "   ", nil, AdminAnchors{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for blank headline, got %v", err)
	}
	if err := s.UpdateScene(ctx, base.PersonaID, "bad\x00scene", nil, AdminAnchors{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for NUL byte headline, got %v", err)
	}

	digests := []world.SeasonDigest{{Season: "2026년 가을", Summary: "가을 요약"}}
	if err := s.UpdateSeasonDigests(ctx, base.PersonaID, digests); err != nil {
		t.Fatalf("UpdateSeasonDigests: %v", err)
	}
	tooMany := make([]world.SeasonDigest, 5)
	for i := range tooMany {
		tooMany[i] = world.SeasonDigest{Season: "s", Summary: "sum"}
	}
	if err := s.UpdateSeasonDigests(ctx, base.PersonaID, tooMany); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid for >4 digests, got %v", err)
	}

	milestone := "new milestone"
	if err := s.UpdateEpisode(ctx, base.PersonaID, 1, "edited summary", &milestone, []string{"Coffee", "walk"}); err != nil {
		t.Fatalf("UpdateEpisode: %v", err)
	}

	states, err := s.ListAdminStates(ctx)
	if err != nil || len(states) != 1 {
		t.Fatalf("ListAdminStates: %v len=%d", err, len(states))
	}
	st := states[0]
	if st.Headline != "updated scene" || st.Goal == nil || *st.Goal != "updated goal" || st.Anchors.Meal != "soup" {
		t.Fatalf("unexpected scene state: %+v", st)
	}
	if len(st.SeasonDigests) != 1 || st.SeasonDigests[0].Season != "2026년 가을" {
		t.Fatalf("unexpected digests: %+v", st.SeasonDigests)
	}
	if len(st.Episodes) != 1 || st.Episodes[0].Seq != 1 || st.Episodes[0].Text != "edited summary" || st.Episodes[0].Milestone == nil || *st.Episodes[0].Milestone != "new milestone" {
		t.Fatalf("unexpected episodes: %+v", st.Episodes)
	}

	if err := s.DeleteEpisode(ctx, base.PersonaID, 1); err != nil {
		t.Fatalf("DeleteEpisode: %v", err)
	}
	if err := s.DeleteEpisode(ctx, base.PersonaID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	quote := "overridden quote"
	merged, err := s.UpsertOverride(ctx, base, persona.OverridePatch{Quote: &quote})
	if err != nil {
		t.Fatalf("UpsertOverride: %v", err)
	}
	if merged.Profile.ShortQuote.Text != quote {
		t.Fatalf("expected overridden quote, got %q", merged.Profile.ShortQuote.Text)
	}
	eff, overridden, err := s.EffectiveSheet(ctx, base)
	if err != nil || !overridden || eff.Profile.ShortQuote.Text != quote {
		t.Fatalf("EffectiveSheet mismatch: overridden=%v quote=%q err=%v", overridden, eff.Profile.ShortQuote.Text, err)
	}
	states, err = s.ListAdminStates(ctx)
	if err != nil || !states[0].Overridden {
		t.Fatalf("expected Overridden=true in ListAdminStates: err=%v val=%v", err, states[0].Overridden)
	}
	if err := s.DeleteOverride(ctx, base.PersonaID); err != nil {
		t.Fatalf("DeleteOverride: %v", err)
	}
	_, overridden, err = s.EffectiveSheet(ctx, base)
	if err != nil || overridden {
		t.Fatalf("expected Overridden=false after delete: err=%v overridden=%v", err, overridden)
	}
}

func TestManualForceTickClearsRetryingBackoff(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	sheets, err := personas.All()
	if err != nil || len(sheets) == 0 {
		t.Fatal(err)
	}
	base := sheets[0]
	now := time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC)
	if err := SeedWorld(ctx, p, now, []persona.Sheet{base}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `UPDATE app_settings SET world_scheduler_state='active', last_user_active_at=$1, monthly_limit_micros=1000000, allowed_models=ARRAY['gemini-test'], ai_calls_paused=false`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `UPDATE persona_world_state SET status='retrying', attempt_count=2, next_attempt_at=$2, next_tick_at=$2, last_interaction_at=$1 WHERE persona_id=$3`, now, now.Add(2*time.Hour), base.PersonaID); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"current_status\":\"맑은 아침 산책\",\"active_goal_note\":\"차 우려 마시기\",\"episode_summary\":\"따뜻한 차를 마시며 아침을 보냈다.\",\"daily_anchors\":{\"meal_note\":\"토스트\",\"commute_note\":\"도보\",\"small_detail\":\"노트\"},\"photo_tag\":null,\"milestone_note\":null,\"keywords\":[\"아침\",\"차\",\"산책\"]}"}]}}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":10,"totalTokenCount":20,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()

	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localOnly{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()

	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000, Output: 1000}}}
	worker := Worker{Pool: p, Client: gemini.New(l, "synthetic"), Model: "gemini-test", Roster: []persona.Sheet{base}, Clock: func() time.Time { return now }}

	if err := worker.Tick(ctx, 0, "manual"); !errors.Is(err, ErrRetrying) {
		t.Fatalf("expected ErrRetrying on retrying persona, got %v", err)
	}
	if err := worker.Tick(ctx, 0, "manual_force"); err != nil {
		t.Fatalf("expected manual_force tick to succeed, got %v", err)
	}
	var status string
	var attempts int
	if err := p.QueryRow(ctx, `SELECT status, attempt_count FROM persona_world_state WHERE persona_id=$1`, base.PersonaID).Scan(&status, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != "ok" || attempts != 0 {
		t.Fatalf("expected ok/0 after manual_force, got status=%s attempts=%d", status, attempts)
	}
}

func TestManualForceTickConcurrentBarrier(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	sheets, err := personas.All()
	if err != nil || len(sheets) == 0 {
		t.Fatal(err)
	}
	base := sheets[0]
	now := time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC)
	if err := SeedWorld(ctx, p, now, []persona.Sheet{base}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `UPDATE app_settings SET world_scheduler_state='active', last_user_active_at=$1, monthly_limit_micros=1000000, allowed_models=ARRAY['gemini-test'], ai_calls_paused=false`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `UPDATE persona_world_state SET status='retrying', attempt_count=2, next_attempt_at=$2, next_tick_at=$2, last_interaction_at=$1 WHERE persona_id=$3`, now, now.Add(2*time.Hour), base.PersonaID); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"current_status\":\"맑은 아침 산책\",\"active_goal_note\":\"차 우려 마시기\",\"episode_summary\":\"따뜻한 차를 마시며 아침을 보냈다.\",\"daily_anchors\":{\"meal_note\":\"토스트\",\"commute_note\":\"도보\",\"small_detail\":\"노트\"},\"photo_tag\":null,\"milestone_note\":null,\"keywords\":[\"아침\",\"차\",\"산책\"]}"}]}}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":10,"totalTokenCount":20,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()

	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localOnly{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()

	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000, Output: 1000}}}
	worker := Worker{Pool: p, Client: gemini.New(l, "synthetic"), Model: "gemini-test", Roster: []persona.Sheet{base}, Clock: func() time.Time { return now }}

	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			ready <- struct{}{}
			<-start
			errs <- worker.Tick(ctx, 0, "manual_force")
		}()
	}
	<-ready
	<-ready
	close(start)

	var okCount, unavailableCount int
	for range 2 {
		e := <-errs
		switch {
		case e == nil:
			okCount++
		case errors.Is(e, ErrUnavailable):
			unavailableCount++
		default:
			t.Fatalf("unexpected concurrent tick error: %v", e)
		}
	}
	if okCount != 1 || unavailableCount != 1 || calls.Load() != 1 {
		t.Fatalf("expected 1 ok / 1 unavailable / 1 HTTP call, got ok=%d unavail=%d calls=%d", okCount, unavailableCount, calls.Load())
	}
}
