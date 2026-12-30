package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/Felix-LeeSM/heyagent/personas"
	"github.com/jackc/pgx/v5"
)

func TestControls(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO notifications(id,user_id,kind) VALUES(1,1,'delayed'),(2,1,'delivered')`); err != nil {
		t.Fatal(err)
	}
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	c := Controls{API: a}
	c.Ledger.Pool = p
	c.Worker.World.Roster = []persona.Sheet{{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo", ReplyTempo: "hours_to_day", ScheduleProfile: "weekday_office"}}}
	c.Worker.World.Clock = func() time.Time { return time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC) }
	c.Register(mux)
	call := func(user int, origin, method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequestWithContext(ctx, method, "/api/admin/"+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Cookie", sessionCookie+"="+tokens[user])
		w := httptest.NewRecorder()
		Protect(mux).ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(path, w.Code)
		}
		return w.Body.String()
	}
	call(1, auth.Origin, "POST", "invites", "", 401)
	call(2, "https://example.invalid", "POST", "invites", "", 403)
	for _, kind := range []string{"invites", "recovery-codes"} {
		var out struct{ Code string }
		data := call(2, auth.Origin, "POST", kind, `{"user":"1"}`, 200)
		if json.Unmarshal([]byte(data), &out) != nil || !auth.Valid(out.Code) {
			t.Fatal("invalid code")
		}
		u, err := c.Accounts.Preview(ctx, auth.Digest(out.Code))
		if err != nil || (u.ID == 1) != (kind == "recovery-codes") {
			t.Fatal("digest")
		}
	}
	if _, err := p.Exec(ctx, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now());
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(10,1,'failed_hold',now(),now());
INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,'user','[]','next',now(),now())`); err != nil {
		t.Fatal(err)
	}
	call(2, auth.Origin, "PATCH", "settings", `{"paused":false,"models":["x"],"limit":1}`, 400)
	call(2, auth.Origin, "PATCH", "settings", `{"paused":true,"models":[],"limit":10}`, 204)
	call(2, auth.Origin, "PATCH", "world/a/pause", `{"paused":true}`, 204)
	call(2, auth.Origin, "POST", "world/a/tick", "", 409)
	l := billing.Ledger{Pool: p, Rates: budget.Rates{"synthetic": {Input: 1000000, Output: 1000000}}}
	if _, err := p.Exec(ctx, `INSERT INTO ai_budget_ledger(purpose,trigger_reason,involved_user_id,thread_id,persona_id,ref_id,attempt_no,model,tier,reserved_micros,settled_micros,status)
 SELECT 'reply','user_letter_reply_retry',1,1,'a',10,n,'synthetic','flex',10,10,'settled' FROM generate_series(1,5) n`); err != nil {
		t.Fatal(err)
	}
	call(2, auth.Origin, "POST", "reply-jobs/10/retry", "", 204)
	if err := l.Configure(ctx, 100000, []string{"synthetic"}, false); err != nil {
		t.Fatal(err)
	}
	id, err := l.Reserve(ctx, billing.Call{Model: "synthetic", Ref: 10, Thread: 1, User: 1, Persona: "a", Attempt: 1, Reason: "user_letter_reply"})
	if err != nil {
		t.Fatal(err)
	}
	var retry bool
	if err = p.QueryRow(ctx, "SELECT attempt_no=6 AND trigger_reason='user_letter_reply_retry' FROM ai_budget_ledger WHERE call_id=$1", id).Scan(&retry); err != nil || !retry {
		t.Error("retry audit", err)
	}
	call(2, auth.Origin, "PATCH", "settings", `{"paused":true,"models":[],"limit":10}`, 204)
	call(2, auth.Origin, "POST", "reply-jobs/10/abandon", "", 409)
	if _, err := p.Exec(ctx, "UPDATE reply_jobs SET status='budget_hold' WHERE id=10"); err != nil {
		t.Fatal(err)
	}
	l.Reevaluate = func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) { return "", 0, pgx.ErrNoRows })
	}
	if err = l.Configure(ctx, 100000, []string{"synthetic"}, false); err == nil {
		t.Fatal("resume should fail")
	}
	call(2, auth.Origin, "POST", "reply-jobs/10/abandon", "", 204)
	var ok bool
	if err := p.QueryRow(ctx, `SELECT (SELECT status='paused' FROM persona_world_state) AND (SELECT monthly_limit_micros=10 AND ai_calls_paused FROM app_settings) AND EXISTS(SELECT FROM reply_jobs j JOIN reply_job_inputs i ON i.job_id=j.id WHERE j.status='queued' AND j.id<>10)`).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

func TestMultiModelSwitchAndDryRun(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(2,true)`); err != nil {
		t.Fatal(err)
	}
	tok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,2,now(),now()+interval '1 hour')", auth.Digest(tok)); err != nil {
		t.Fatal(err)
	}
	rates := budget.Rates{
		"gemini-helium": {Input: 750000, CachedInput: 75000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"},
		"gemini-4-neon": {Input: 1500000, CachedInput: 150000, Output: 7500000, Thinking: 7500000, Cap: 2048, Level: "low"},
	}
	var gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotModel = r.URL.Path
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"reply\":\"hi\"}"}]}}],"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":50,"candidatesTokenCount":10,"thoughtsTokenCount":0,"totalTokenCount":110,"serviceTier":"flex"}}`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	orig := http.DefaultTransport
	http.DefaultTransport = localTransport{target: u, base: orig}
	t.Cleanup(func() { http.DefaultTransport = orig })

	ledger := billing.Ledger{Pool: p, Rates: rates}
	c := Controls{
		API:    API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: ledger},
		Ledger: ledger,
	}
	c.Worker.World.Roster = []persona.Sheet{{PersonaID: "a", Profile: persona.Profile{PrimaryLanguage: "en", TimeZone: "UTC"}}}
	c.Worker.World.Model = "gemini-helium"
	c.Worker.World.Client = gemini.New(ledger, "synthetic")
	mux := http.NewServeMux()
	c.Register(mux)

	req := httptest.NewRequestWithContext(ctx, "PATCH", "/api/admin/settings", strings.NewReader(`{"paused":false,"models":["gemini-4-neon"],"limit":1000000}`))
	req.Header.Set("Origin", auth.Origin)
	req.Header.Set("Cookie", sessionCookie+"="+tok)
	res := httptest.NewRecorder()
	Protect(mux).ServeHTTP(res, req)
	if res.Code != http.StatusNoContent {
		t.Fatalf("settings switch to gemini-4-neon failed: %d %s", res.Code, res.Body.String())
	}
	if got := ledger.ActiveModel(ctx, "gemini-helium"); got != "gemini-4-neon" {
		t.Fatalf("ActiveModel=%q, want gemini-4-neon", got)
	}
	if _, err := p.Exec(ctx, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())`); err != nil {
		t.Fatal(err)
	}
	dry := httptest.NewRequestWithContext(ctx, "POST", "/api/admin/personas/a/dry-run", strings.NewReader(`{"stage":1,"letter":"hello"}`))
	dry.Header.Set("Origin", auth.Origin)
	dry.Header.Set("Cookie", sessionCookie+"="+tok)
	dryRes := httptest.NewRecorder()
	Protect(mux).ServeHTTP(dryRes, dry)
	if dryRes.Code != http.StatusOK || !strings.Contains(dryRes.Body.String(), `"model":"gemini-4-neon"`) || !strings.Contains(gotModel, "gemini-4-neon") {
		t.Fatalf("dry-run did not use switched model: code=%d path=%q body=%s", dryRes.Code, gotModel, dryRes.Body.String())
	}

	// Verify per-purpose modelRoutes save, load, and independent resolution.
	routeReq := httptest.NewRequestWithContext(ctx, "PATCH", "/api/admin/settings", strings.NewReader(`{"paused":false,"modelRoutes":{"reply":"gemini-helium","world":"gemini-4-neon","note":"gemini-helium","search":"gemini-4-neon"},"limit":1000000}`))
	routeReq.Header.Set("Origin", auth.Origin)
	routeReq.Header.Set("Cookie", sessionCookie+"="+tok)
	routeRes := httptest.NewRecorder()
	Protect(mux).ServeHTTP(routeRes, routeReq)
	if routeRes.Code != http.StatusNoContent {
		t.Fatalf("settings modelRoutes failed: %d %s", routeRes.Code, routeRes.Body.String())
	}
	if got := ledger.ModelFor(ctx, "reply", ""); got != "gemini-helium" {
		t.Fatalf("reply model=%q, want gemini-helium", got)
	}
	if got := ledger.ModelFor(ctx, "world", ""); got != "gemini-4-neon" {
		t.Fatalf("world model=%q, want gemini-4-neon", got)
	}
	if got := ledger.ExplicitModelFor(ctx, "note"); got != "gemini-helium" {
		t.Fatalf("note explicit model=%q, want gemini-helium", got)
	}
	if got := ledger.ModelFor(ctx, "search", ""); got != "gemini-4-neon" {
		t.Fatalf("search model=%q, want gemini-4-neon", got)
	}
	saved, err := ledger.GetSettings(ctx)
	if err != nil || saved.ModelRoutes.World != "gemini-4-neon" || saved.ModelRoutes.Search != "gemini-4-neon" || len(saved.Models) != 2 || saved.Models[0] != "gemini-helium" {
		t.Fatalf("unexpected saved settings: %+v err=%v", saved, err)
	}
}

type localTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t localTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	clone.URL.Scheme = t.target.Scheme
	clone.URL.Host = t.target.Host
	return t.base.RoundTrip(clone)
}

func TestAdminMemoryOverrideAndDryRun(t *testing.T) {
	p := dbtest.Open(t)
	ctx := t.Context()
	sheets, err := personas.All()
	if err != nil || len(sheets) == 0 {
		t.Fatal(err)
	}
	base := sheets[0]
	now := time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC)
	if err := public.SeedWorld(ctx, p, now, []persona.Sheet{base}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,milestone_note,keywords) VALUES($1,1,'2026-12-28','routine_variation','초기 에피소드','초기 사건',ARRAY['tea'])`, base.PersonaID); err != nil {
		t.Fatal(err)
	}
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"{\"reply\":\"こんにちは、テストの返事です。\"}"}]}}],"usageMetadata":{"promptTokenCount":20,"candidatesTokenCount":12,"totalTokenCount":32,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localTransport{target: dest, base: srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()

	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000, Output: 1000}}}
	if err := l.Configure(ctx, 1000000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: l}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, []persona.Sheet{base}, true, "gemini-test")
	c := Controls{API: a, Ledger: l}
	c.Worker.World = public.Worker{
		Pool:   p,
		Client: gemini.New(l, "synthetic"),
		Model:  "gemini-test",
		Roster: []persona.Sheet{base},
		Clock:  func() time.Time { return now },
	}
	c.Register(mux)

	req := func(user int, method, path, body string, want int) string {
		t.Helper()
		r := httptest.NewRequestWithContext(ctx, method, "/api/admin/"+path, strings.NewReader(body))
		r.Header.Set("Origin", auth.Origin)
		r.Header.Set("Cookie", sessionCookie+"="+tokens[user])
		w := httptest.NewRecorder()
		Protect(mux).ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d body=%s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}

	req(1, "PATCH", "world/"+base.PersonaID+"/scene", `{"headline":"h","anchors":{}}`, 401)
	req(1, "PUT", "personas/"+base.PersonaID+"/override", `{"quote":"blocked"}`, 401)
	req(1, "POST", "personas/"+base.PersonaID+"/dry-run", `{"stage":1,"letter":"hi"}`, 401)
	req(2, "PATCH", "world/"+base.PersonaID+"/scene", `{"headline":"수정된 근황","goal":"수정 목표","anchors":{"meal":"빵","commute":"도보","detail":"노트"}}`, 204)
	req(2, "PUT", "world/"+base.PersonaID+"/seasons", `{"digests":[{"season":"2026년 가을","summary":"요약"}]}`, 204)
	req(2, "PATCH", "world/"+base.PersonaID+"/episodes/1", `{"text":"수정된 에피소드","milestone":"새 사건","keywords":["차"]}`, 204)

	var persistedScene string
	var persistedSeasons int
	var persistedEpisode string
	if err := p.QueryRow(ctx, `SELECT current_status, jsonb_array_length(season_digests) FROM persona_world_state WHERE persona_id=$1`, base.PersonaID).Scan(&persistedScene, &persistedSeasons); err != nil || persistedScene != "수정된 근황" || persistedSeasons != 1 {
		t.Fatalf("persisted state mismatch: scene=%q seasons=%d err=%v", persistedScene, persistedSeasons, err)
	}
	if err := p.QueryRow(ctx, `SELECT summary FROM persona_episodes WHERE persona_id=$1 AND seq=1`, base.PersonaID).Scan(&persistedEpisode); err != nil || persistedEpisode != "수정된 에피소드" {
		t.Fatalf("persisted episode mismatch: %q err=%v", persistedEpisode, err)
	}
	req(2, "DELETE", "world/"+base.PersonaID+"/episodes/1", "", 204)

	body := req(2, "PUT", "personas/"+base.PersonaID+"/override", `{"quote":"새 한 줄 소개"}`, 200)
	var detail struct {
		Overridden bool `json:"overridden"`
		Profile    struct {
			Quote string `json:"quote"`
		} `json:"profile"`
		Prompts struct {
			World  string `json:"world"`
			Stage1 string `json:"stage1"`
			Stage2 string `json:"stage2"`
			Stage3 string `json:"stage3"`
		} `json:"prompts"`
	}
	if err := json.Unmarshal([]byte(body), &detail); err != nil || !detail.Overridden || detail.Profile.Quote != "새 한 줄 소개" || detail.Prompts.Stage1 == "" {
		t.Fatalf("unexpected override response: %s err=%v", body, err)
	}
	dryBody := req(2, "POST", "personas/"+base.PersonaID+"/dry-run", `{"stage":2,"letter":"안녕하세요!","override":{"quote":"임시 한 줄"}}`, 200)
	var dryRes struct {
		Reply  string `json:"reply"`
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
	}
	if err := json.Unmarshal([]byte(dryBody), &dryRes); err != nil || dryRes.Reply == "" || dryRes.Model != "gemini-test" || !strings.Contains(dryRes.Prompt, "임시 한 줄") {
		t.Fatalf("unexpected dry-run response: %s err=%v", dryBody, err)
	}
	var dryCount, letterCount int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM ai_budget_ledger WHERE purpose='admin_dry_run' AND status='settled'`).Scan(&dryCount); err != nil || dryCount != 1 {
		t.Fatalf("expected 1 settled admin_dry_run ledger row, got %d err=%v", dryCount, err)
	}
	if err := p.QueryRow(ctx, `SELECT count(*) FROM letters`).Scan(&letterCount); err != nil || letterCount != 0 {
		t.Fatalf("expected dry-run not to insert letters, got %d err=%v", letterCount, err)
	}
	req(2, "POST", "personas/"+base.PersonaID+"/dry-run", `{"stage":2,"letter":"`+strings.Repeat("가", 2000)+`","override":{"quote":"`+strings.Repeat("나", 1000)+`","routine":"`+strings.Repeat("다", 3000)+`"}}`, 400)
	req(2, "DELETE", "personas/"+base.PersonaID+"/override", "", 204)

	// Confirm structured conflict reason JSON when paused.
	req(2, "PATCH", "world/"+base.PersonaID+"/pause", `{"paused":true}`, 204)
	tickBody := req(2, "POST", "world/"+base.PersonaID+"/tick", `{"clearBackoff":true}`, 409)
	var conflict struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(tickBody), &conflict); err != nil || conflict.Reason != "paused" {
		t.Fatalf("expected paused reason, got %s err=%v", tickBody, err)
	}
}
