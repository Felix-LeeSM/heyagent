package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/persona"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/Felix-LeeSM/heyagent/personas"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"
)

func TestConcurrentEvents(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,last_interaction_at) VALUES('a',current_date,now(),$1)", at.Add(-2*time.Hour)); err != nil {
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
	if _, err := p.Exec(ctx, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,last_interaction_at) VALUES
('a',current_date,now(),$1),
('b',current_date,now(),NULL),
('c',current_date,now(),$2)`, at.Add(-2*time.Hour), at.Add(-100*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	ids := Population{"a", "b", "c"}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Roster: make([]persona.Sheet, 3)}
	for i, id := range ids {
		w.Roster[i].PersonaID = id
		w.Roster[i].PhotoCatalog = []persona.Photo{{EpisodeTags: []string{"walk"}}}
		w.Roster[i].Profile.TimeZone = "Asia/Tokyo"
	}
	if !errors.Is(w.Tick(ctx, 0, "manual"), ErrUnavailable) {
		t.Fatal("before login")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	at = at.Add(336 * time.Hour)
	if !errors.Is(w.Tick(ctx, 0, "manual"), ErrUnavailable) {
		t.Fatal("idle")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := p.QueryRow(ctx, `SELECT
(SELECT pending_catchup FROM persona_world_state WHERE persona_id='a') AND
(SELECT NOT pending_catchup FROM persona_world_state WHERE persona_id='b') AND
(SELECT NOT pending_catchup FROM persona_world_state WHERE persona_id='c')`).Scan(&ok); err != nil || !ok {
		t.Fatal("wake catchup mismatch", err)
	}
	if !errors.Is(w.Tick(ctx, 1, "regular"), ErrUnavailable) || !errors.Is(w.Tick(ctx, 2, "regular"), ErrUnavailable) {
		t.Fatal("expected dormant personas to stay skipped on regular tick")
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
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,last_interaction_at) VALUES('a',current_date,now(),$1)", at.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := (Population{"a"}).Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO works_catalog(work_id,title,category,source) VALUES('book','Cloud','book','seed');
INSERT INTO persona_events(persona_id,occurred_at,kind,work_id) VALUES('a','2025-12-31','watched','book'),('a','2025-12-30','recommended','book')`); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	started := make(chan int32, 2)
	resume := make(chan struct{})
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		status, tag := "산책", "walk"
		n := calls.Add(1)
		if n == 4 || n == 5 {
			started <- n
			select {
			case <-resume:
			case <-ctx.Done():
				return
			}
		}
		switch n {
		case 2:
			tag = "other"
		case 3:
			status = strings.Repeat("가", 26)
		}
		text, _ := json.Marshal(map[string]any{"work_review": fmt.Sprintf("내 감상 %d", n), "current_status": status, "active_goal_note": "목표", "daily_anchors": map[string]string{"meal_note": "밥", "commute_note": "버스", "small_detail": "꽃"}, "episode_summary": strings.Repeat("가", 150), "photo_tag": tag})
		_, _ = fmt.Fprintf(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":%q}]}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`, text)
	}))
	defer srv.Close()
	defer func() {
		select {
		case <-resume:
		default:
			close(resume)
		}
	}()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localOnly{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Model: "gemini-test", Client: gemini.New(l, "synthetic"), Roster: make([]persona.Sheet, 1)}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].PhotoCatalog = []persona.Photo{{EpisodeTags: []string{"walk"}}}
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, budget.ErrLimit) || calls.Load() != 0 {
		t.Fatal(err)
	}
	if _, err = p.Exec(ctx, "UPDATE persona_world_state SET next_tick_at=$1,pending_catchup=false", at.Add(-96*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err = l.Configure(ctx, 90000, []string{w.Model}, false); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	var tagged bool
	if err = p.QueryRow(ctx, `SELECT count(*)=1 AND max(review)='내 감상 1' FROM persona_events WHERE review IS NOT NULL AND kind='watched'`).Scan(&tagged); err != nil || !tagged {
		t.Fatal("missing stable review", err)
	}
	if err = p.QueryRow(ctx, `SELECT count(*)=2 AND count(*) FILTER(WHERE trigger_meta->>'catchup'='true')=1 FROM ai_budget_ledger WHERE trigger_reason='world_tick_manual' AND involved_user_id IS NULL`).Scan(&tagged); err != nil || !tagged {
		t.Fatal("manual catchup audit", err)
	}
	if err = p.QueryRow(ctx, "SELECT count(*)=2 AND count(photo_tag)=1 AND max(photo_tag)='walk' FROM persona_episodes").Scan(&tagged); err != nil || !tagged {
		t.Fatal(err)
	}
	if err = w.Tick(ctx, 0, "manual"); err == nil {
		t.Fatal("expected failure")
	}
	if err = w.Tick(ctx, 0, "manual"); !errors.Is(err, ErrUnavailable) || calls.Load() != 3 {
		t.Fatal(err)
	}
	var ok bool
	if err = p.QueryRow(ctx, "SELECT version=2 AND current_status='산책' AND status='retrying' AND attempt_count=1 AND next_attempt_at=$1 FROM persona_world_state", at.Add(10*time.Minute)).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
	at = at.Add(10 * time.Minute)
	done := make(chan error, 1)
	start := func() {
		go func() { done <- w.Tick(ctx, 0, "manual") }()
		select {
		case <-started:
		case e := <-done:
			t.Fatal("missing request", e)
		case <-time.After(5 * time.Second):
			t.Fatal("timeout")
		}
	}
	start()
	if err = pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return (Catalog{"a": "book"}).Recommend(ctx, tx, "a", []string{"a"}, at) }); err != nil {
		t.Fatal(err)
	}
	resume <- struct{}{}
	if err = <-done; err == nil {
		t.Fatal("stale event snapshot")
	}
	if err = p.QueryRow(ctx, "SELECT version=3 AND status='retrying' AND last_error_code='E_WORLD_CONFLICT' FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal("version conflict", err)
	}
	at = at.Add(30 * time.Minute)
	start()
	newer := w
	newer.Clock = func() time.Time { return at.Add(4 * time.Minute) }
	if err = newer.Tick(ctx, 0, "manual"); err != nil {
		t.Fatal(err)
	}
	resume <- struct{}{}
	if err = <-done; err == nil {
		t.Fatal("stale worker")
	}
	if err = p.QueryRow(ctx, "SELECT version=4 AND status='ok' AND (SELECT count(*)=3 FROM persona_episodes) FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}

}

func TestWorldPromptRecentEpisodesAndSize(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	sheets, err := personas.All()
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2027, 1, 15, 1, 0, 0, 0, time.UTC)
	if err := SeedWorld(ctx, p, at, sheets); err != nil {
		t.Fatal(err)
	}
	ids := make(Population, len(sheets))
	for i, s := range sheets {
		ids[i] = s.PersonaID
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Roster: sheets}
	for i, s := range sheets {
		r, err := w.prepare(ctx, i, "manual", at)
		if err != nil {
			t.Fatalf("prepare(%s) failed: %v", s.PersonaID, err)
		}
		if len(r.prompt) > 4000 {
			t.Fatalf("prepare(%s) exceeded 4000 bytes: %d", s.PersonaID, len(r.prompt))
		}
	}
	targetIdx := -1
	var haruka persona.Sheet
	for i, s := range sheets {
		if s.PersonaID == "haruka" {
			targetIdx = i
			haruka = s
			break
		}
	}
	if targetIdx < 0 {
		t.Fatal("haruka missing from roster")
	}
	for seq := 1; seq <= 5; seq++ {
		if _, err := p.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary)
			VALUES('haruka',$1,$2,'routine_variation',$3)`, seq, fmt.Sprintf("2027-01-%02d", seq), fmt.Sprintf("합성 에피소드 %d", seq)); err != nil {
			t.Fatal(err)
		}
	}
	r, err := w.prepare(ctx, targetIdx, "manual", at)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.prompt, "금요일") {
		t.Fatal("expected Korean weekday 금요일 in prompt")
	}
	for _, forbidden := range []string{"밀도", "routine_variation", "goal_progress_or_hiccup", "social_or_local_happening", haruka.Profile.ShortQuote.Text, haruka.Base.Voice.SampleLetters.OrdinaryDay.Text} {
		if forbidden != "" && strings.Contains(r.prompt, forbidden) {
			t.Fatalf("unexpected token/sample %q in world prompt", forbidden)
		}
	}
	if strings.Contains(r.prompt, "합성 에피소드 1") {
		t.Fatal("expected only the 4 most recent episodes in prompt")
	}
	prevPos := -1
	for seq := 2; seq <= 5; seq++ {
		date := fmt.Sprintf("2027-01-%02d", seq)
		summary := fmt.Sprintf("합성 에피소드 %d", seq)
		pos := strings.Index(r.prompt, summary)
		if pos < 0 || !strings.Contains(r.prompt, date) {
			t.Fatalf("missing episode %s %s in prompt", date, summary)
		}
		if pos <= prevPos {
			t.Fatalf("expected chronological order for %q", summary)
		}
		prevPos = pos
	}

	// Verify 4,000-byte truncation keeps newest episodes in chronological order and drops older ones.
	if _, err := p.Exec(ctx, "DELETE FROM persona_episodes WHERE persona_id='haruka'"); err != nil {
		t.Fatal(err)
	}
	longGoal := strings.Repeat("목", 50)
	longAnchor := strings.Repeat("가", 45)
	if _, err := p.Exec(ctx, `UPDATE persona_world_state SET active_goal_note=$1, daily_anchors=jsonb_build_object('meal_note',$2::text,'commute_note',$2::text,'small_detail',$2::text) WHERE persona_id='haruka'`, longGoal, longAnchor); err != nil {
		t.Fatal(err)
	}
	for seq := 1; seq <= 4; seq++ {
		summary := fmt.Sprintf("긴%d-%s", seq, strings.Repeat("가", 120))
		if _, err := p.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary)
			VALUES('haruka',$1,$2,'routine_variation',$3)`, seq, fmt.Sprintf("2027-02-%02d", seq), summary); err != nil {
			t.Fatal(err)
		}
	}
	r, err = w.prepare(ctx, targetIdx, "manual", at)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.prompt) > 4000 {
		t.Fatalf("prompt exceeded 4000 bytes: %d", len(r.prompt))
	}
	if !strings.Contains(r.prompt, "긴4-") {
		t.Fatal("expected newest episode 긴4- to be retained")
	}
	if strings.Contains(r.prompt, "긴1-") {
		t.Fatal("expected oldest episode 긴1- to be dropped under 4000B cap")
	}
	pos3, pos4 := strings.Index(r.prompt, "긴3-"), strings.Index(r.prompt, "긴4-")
	if pos3 < 0 {
		t.Fatal("expected recent episode 긴3- to be retained under 4000B cap")
	}
	if pos3 >= pos4 {
		t.Fatalf("expected chronological order between 긴3- (%d) and 긴4- (%d)", pos3, pos4)
	}
}

func TestDecayPromptAndEpisodeCompaction(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2027, 1, 15, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,last_interaction_at,lease_until,lease_generation,version) VALUES('a','2027-01-15',$1,$2,NULL,1,15)", at, at.Add(-20*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, "UPDATE app_settings SET world_scheduler_state='active',last_user_active_at=$1", at); err != nil {
		t.Fatal(err)
	}
	for seq := 1; seq <= 15; seq++ {
		kind := "routine_variation"
		switch seq {
		case 1:
			kind = "goal_progress_or_hiccup"
		case 2:
			kind = "social_or_local_happening"
		}
		if _, err := p.Exec(ctx, "INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary) VALUES('a',$1,'2027-01-01',$2,'ep')", seq, kind); err != nil {
			t.Fatal(err)
		}
	}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Roster: []persona.Sheet{{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo"}}}}
	r, err := w.prepare(ctx, 0, "regular", at)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.prompt, "장기 근황 모드") || len(r.prompt) > 4000 {
		t.Fatalf("expected relaxed decay hint within 4000B, got len=%d", len(r.prompt))
	}
	if _, err := p.Exec(ctx, "UPDATE persona_world_state SET lease_until=$1,lease_generation=$2,pending_catchup=$3 WHERE persona_id='a'", at.Add(time.Minute), r.Generation, r.Catchup); err != nil {
		t.Fatal(err)
	}
	scene := world.Scene{Status: "근황", Goal: "목표", Episode: "새 사건"}
	scene.Daily.Meal = "밥"
	scene.Daily.Commute = "길"
	scene.Daily.Detail = "빛"
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		return r.finish(ctx, tx, 0, 1, at, scene, "")
	}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := p.QueryRow(ctx, `SELECT
EXISTS(SELECT FROM persona_episodes WHERE persona_id='a' AND seq=1) AND
EXISTS(SELECT FROM persona_episodes WHERE persona_id='a' AND seq=2) AND
NOT EXISTS(SELECT FROM persona_episodes WHERE persona_id='a' AND seq=3) AND
EXISTS(SELECT FROM persona_episodes WHERE persona_id='a' AND seq=5)`).Scan(&ok); err != nil || !ok {
		t.Fatal("episode compaction did not preserve milestones and recent 12 rows", err)
	}
	// Verify a failed manual tick on a dormant persona clears pending_catchup and does not arm background retries.
	if _, err := p.Exec(ctx, "UPDATE persona_world_state SET last_interaction_at=NULL,pending_catchup=true,lease_until=NULL,lease_generation=2,version=17 WHERE persona_id='a'"); err != nil {
		t.Fatal(err)
	}
	dr, err := w.prepare(ctx, 0, "manual", at)
	if err != nil {
		t.Fatal(err)
	}
	if dr.Catchup {
		t.Fatal("expected manual dormant tick to clear Catchup")
	}
	if _, err := p.Exec(ctx, "UPDATE persona_world_state SET lease_until=$1,lease_generation=$2,pending_catchup=$3 WHERE persona_id='a'", at.Add(time.Minute), dr.Generation, dr.Catchup); err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		return dr.finish(ctx, tx, 0, 1, at, world.Scene{}, world.ErrCodeWorld)
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, "SELECT status='error' AND NOT pending_catchup AND attempt_count=0 AND next_attempt_at IS NULL FROM persona_world_state WHERE persona_id='a'").Scan(&ok); err != nil || !ok {
		t.Fatal("failed manual dormant tick armed background retries", err)
	}
}

func TestWorldChroniclePersistenceAndFolding(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 12, 28, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,last_interaction_at,lease_until,lease_generation,version,season_digests) VALUES('a','2026-12-28',$1,$1,NULL,1,20,'[{\"season\":\"2026년 여름\",\"summary\":\"여름 요약\"}]'::jsonb)", at); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, "UPDATE app_settings SET world_scheduler_state='active',last_user_active_at=$1", at); err != nil {
		t.Fatal(err)
	}
	// Insert 15 episodes: seq 1..9 carry milestone notes (seq 1 is routine_variation with milestone_note).
	for seq := 1; seq <= 15; seq++ {
		var note *string
		if seq <= 9 {
			s := fmt.Sprintf("이정표%d", seq)
			note = &s
		}
		if _, err := p.Exec(ctx, "INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,milestone_note) VALUES('a',$1,'2026-12-01','routine_variation','일상',$2)", seq, note); err != nil {
			t.Fatal(err)
		}
	}
	w := Worker{Pool: p, Clock: func() time.Time { return at }, Roster: []persona.Sheet{{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo"}}}}
	r, err := w.prepare(ctx, 0, "regular", at)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.prompt, "압축 대상 이정표") || !strings.Contains(r.prompt, "지난 계절 2026년 여름") || len(r.foldableSeqs) == 0 || len(r.prompt) > 4000 {
		t.Fatalf("expected foldable milestones and season digest within 4000B, foldable=%v len=%d", r.foldableSeqs, len(r.prompt))
	}
	if _, err := p.Exec(ctx, "UPDATE persona_world_state SET lease_until=$1,lease_generation=$2,pending_catchup=$3 WHERE persona_id='a'", at.Add(time.Minute), r.Generation, r.Catchup); err != nil {
		t.Fatal(err)
	}
	scene := world.Scene{
		Status:        "근황",
		Goal:          "목표",
		Episode:       "새 사건",
		MilestoneNote: " 카메라 수리 맡김 ",
		SeasonDigest:  &world.SeasonDigest{Season: "2026년 가을", Summary: "가을 이정표 압축"},
		Keywords:      []string{" Camera ", "camera", "수리"},
	}
	scene.Daily.Meal, scene.Daily.Commute, scene.Daily.Detail = "밥", "길", "빛"
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		return r.finish(ctx, tx, 0, 1, at, scene, "")
	}); err != nil {
		t.Fatal(err)
	}
	var kw []string
	var savedNote string
	if err := p.QueryRow(ctx, "SELECT milestone_note,keywords FROM persona_episodes WHERE persona_id='a' AND seq=21").Scan(&savedNote, &kw); err != nil {
		t.Fatal(err)
	}
	if savedNote != "카메라 수리 맡김" || len(kw) != 2 || kw[0] != "camera" || kw[1] != "수리" {
		t.Fatalf("unexpected saved milestone/keywords: %q %v", savedNote, kw)
	}
	// Folded routine rows (seq=1..3) get cleared and pruned; unfolded seq=4 and recent seq=9 stay intact.
	var ok bool
	if err := p.QueryRow(ctx, `SELECT
NOT EXISTS(SELECT FROM persona_episodes WHERE persona_id='a' AND seq=$1) AND
(SELECT milestone_note IS NOT NULL FROM persona_episodes WHERE persona_id='a' AND seq=4) AND
(SELECT milestone_note IS NOT NULL FROM persona_episodes WHERE persona_id='a' AND seq=9) AND
(SELECT jsonb_typeof(season_digests)='array' AND jsonb_array_length(season_digests)=2 FROM persona_world_state WHERE persona_id='a')`, r.foldableSeqs[0]).Scan(&ok); err != nil || !ok {
		t.Fatalf("expected folded row pruned and unfolded milestones preserved, ok=%v err=%v", ok, err)
	}
}
