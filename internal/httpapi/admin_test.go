package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

func TestAuditScope(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO user_profiles(user_id,display_name,handle,bio,japanese_level,english_level) VALUES(1,'test','test','SECRET',1,1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,1,'user','[["SECRET"]]','SECRET',now(),now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,draft_payload) VALUES(1,1,now(),now(),'"SECRET"');
INSERT INTO persona_world_state(persona_id,local_date,daily_anchors,next_tick_at) VALUES('a',current_date,'{"meal_note":"카레","commute_note":"자전거","small_detail":"노을"}',now()),('b',current_date,'[]',now());
INSERT INTO works_catalog(work_id,title,category,summary,event_period,source) VALUES('film_past_lives','Past Lives','film','Two childhood friends reunite.','','tmdb');
INSERT INTO persona_events(persona_id,occurred_at,kind,work_id,reaction_id,prompted_by_recommendation) VALUES('a',now(),'watched','work-1','SECRET_REACTION',true),('a',now(),'recommended','perfect_days','SECRET_REACTION',true),('a',now(),'recommended','film_past_lives','SECRET_REACTION',true);
INSERT INTO ai_budget_ledger(purpose,trigger_reason,trigger_meta,persona_id,ref_id,attempt_no,model,tier,reserved_micros)
VALUES('world_tick','world_tick_manual','{"private":"SECRET"}','a',1,1,'test','flex',12)`); err != nil {
		t.Fatal(err)
	}
	roster := make([]persona.Sheet, 1)
	roster[0] = persona.Sheet{
		PersonaID: "a",
		Profile: persona.Profile{
			DisplayName:     persona.NaturalText{Text: "はるか"},
			CurrentCity:     persona.NaturalText{Text: "도쿄"},
			Country:         persona.NaturalText{Text: "일본"},
			PrimaryLanguage: "ja",
			TimeZone:        "Asia/Tokyo",
		},
		Base: persona.Biography{
			EducationAndWork: persona.NaturalText{Text: "사진 현상소"},
		},
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p, Rates: budget.Rates{
		"gemini-helium": {Input: 750000, CachedInput: 75000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"},
		"gemini-lite":   {Input: 100000, Output: 400000, Thinking: 800000, Cap: 512},
	}}}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, roster, false)
	muxEnabled := http.NewServeMux()
	a.RegisterAudit(muxEnabled, roster, true, "gemini-helium", "gemini-lite")
	for _, id := range []int{1, 2} {
		token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(id & 255)}, 32))
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token), id); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"llm-calls", "world-status", "llm-calls?reason=world_tick_regular"} {
			req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/"+path, nil)
			req.Header.Set("Cookie", sessionCookie+"="+token)
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			body := res.Body.String()
			if id == 1 && res.Code != 401 || id == 2 && res.Code != 200 {
				t.Fatal(path, res.Code)
			}
			for _, forbidden := range []string{"SECRET", "SECRET_REACTION", "prompted_by_recommendation"} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("%s leaked %s", path, forbidden)
				}
			}
			if id == 2 && path == "llm-calls" && !strings.Contains(body, `"cached":`) {
				t.Fatalf("llm-calls missing cached field in %s", body)
			}
			if id == 2 && (path == "llm-calls") != strings.Contains(body, "world_tick_manual") {
				t.Fatal("reason filter")
			}
			if id == 2 && path == "world-status" {
				for _, want := range []string{
					`"workerEnabled":false`,
					`"name":"はるか"`,
					`"city":"도쿄"`,
					`"country":"일본"`,
					`"language":"ja"`,
					`"job":"사진 현상소"`,
					`"zone":"Asia/Tokyo"`,
					`"meal":"카레"`,
					`"commute":"자전거"`,
					`"detail":"노을"`,
					`"workId":"work-1"`,
					`"kind":"watched"`,
					`"title":"work-1"`,
					`"category":"other"`,
					`"source":"unknown"`,
					`"title":"Perfect Days"`,
					`"category":"film"`,
					`"source":"catalog"`,
					`"title":"Past Lives"`,
					`"summary":"Two childhood friends reunite."`,
					`"source":"tmdb"`,
				} {
					if !strings.Contains(body, want) {
						t.Fatalf("world-status missing %s in %s", want, body)
					}
				}
			}
		}
		if id == 2 {
			req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/world-status", nil)
			req.Header.Set("Cookie", sessionCookie+"="+token)
			res := httptest.NewRecorder()
			muxEnabled.ServeHTTP(res, req)
			if res.Code != 200 || !strings.Contains(res.Body.String(), `"workerEnabled":true`) || !strings.Contains(res.Body.String(), `"availableModels":["gemini-helium","gemini-lite"]`) {
				t.Fatalf("workerEnabled=true or availableModels missing: %d %s", res.Code, res.Body.String())
			}
			var payload struct {
				ModelCatalog []adminModelView `json:"modelCatalog"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decode world-status: %v", err)
			}
			if len(payload.ModelCatalog) != 2 {
				t.Fatalf("expected 2 modelCatalog entries, got %d: %s", len(payload.ModelCatalog), res.Body.String())
			}
			// Hand-derived:
			// gemini-helium reply(0 photos): (750000*12000 + 3750000*2048 + 3750000*2048 + 999999)/1e6 = 24360
			// gemini-helium world: (750000*4000 + 3750000*800 + 3750000*2048 + 999999)/1e6 = 13680
			// gemini-lite reply(0 photos): (100000*12000 + 400000*2048 + 800000*512 + 999999)/1e6 = 2429
			// gemini-lite world: (100000*4000 + 400000*800 + 800000*512 + 999999)/1e6 = 1130
			helium := payload.ModelCatalog[0]
			if helium.ID != "gemini-helium" || !helium.IsDefault || helium.InputMicros != 750000 || helium.CachedInputMicros != 75000 || helium.OutputMicros != 3750000 || helium.ThinkingMicros != 3750000 || helium.Cap != 2048 || helium.Level != "low" || helium.ReplyMaxMicros != 24360 || helium.WorldMaxMicros != 13680 {
				t.Fatalf("unexpected helium catalog entry: %+v", helium)
			}
			lite := payload.ModelCatalog[1]
			if lite.ID != "gemini-lite" || lite.IsDefault || lite.InputMicros != 100000 || lite.CachedInputMicros != 0 || lite.OutputMicros != 400000 || lite.ThinkingMicros != 800000 || lite.Cap != 512 || lite.Level != "" || lite.ReplyMaxMicros != 2429 || lite.WorldMaxMicros != 1130 {
				t.Fatalf("unexpected lite catalog entry: %+v", lite)
			}
		}
	}
}

func TestAuditRetriedReplyCountsUniqueInputs(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(2,true);
INSERT INTO threads(id,user_id,persona_id) VALUES(10,2,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(100,10,1,'user','[["hi"]]','hi',now(),now());
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,status) VALUES(20,10,now(),now(),'scheduled');
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(20,10,100);
INSERT INTO ai_budget_ledger(purpose,trigger_reason,involved_user_id,thread_id,persona_id,ref_id,attempt_no,model,tier,reserved_micros)
VALUES('reply','user_letter_reply',2,10,'a',20,1,'test','flex',12),
      ('reply','user_letter_reply_retry',2,10,'a',20,2,'test','flex',12)`); err != nil {
		t.Fatal(err)
	}
	token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,2,now(),now()+interval '1 hour')", auth.Digest(token)); err != nil {
		t.Fatal(err)
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, nil, false)
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/llm-calls", nil)
	req.Header.Set("Cookie", sessionCookie+"="+token)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var rows []struct {
		Reason  string `json:"reason"`
		Letters int    `json:"letters"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	for _, row := range rows {
		if row.Letters != 1 {
			t.Fatalf("reason=%s letters=%d, want 1", row.Reason, row.Letters)
		}
	}
}

func TestAdminPersonaDetail(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true)`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{1, 2} {
		tok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte((id + 10) & 255)}, 32))
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tok), id); err != nil {
			t.Fatal(err)
		}
	}
	sheet, err := persona.Load([]byte(`persona_id: haruka
version: 1
as_of: "2026-12-01"
density_seed: 101
profile:
  display_name: {lang: ja, text: はるか}
  handle: "@haruka"
  primary_language: ja
  gender: female
  birth_date: "1999-01-12"
  display_age: 27
  hometown: {lang: ko, text: 도쿄}
  current_city: {lang: ko, text: 도쿄}
  country: {lang: ko, text: 일본}
  time_zone: Asia/Tokyo
  distance_km: 1160
  reply_tempo: half_day_to_day
  schedule_profile: weekday_office
  photo_cadence: frequent
  reply_pace_label: {lang: ko, text: 반나절~하루}
  traits: [담백함]
  interests: [{lang: ko, text: 필름 사진}]
  dislikes: [{lang: ko, text: 단체 스포츠}]
  short_quote: {lang: ja, text: 帰りに一枚。}
  about_me_native: {lang: ja, text: 東京で編集事務をしています。}
  about_me: {lang: ko, text: 소개글}
  hometown_note_native: {lang: ja, text: 駅裏の写真館の前を通ります。}
  hometown_note: {lang: ko, text: 동네}
  avatar_photo_id: haruka-avatar
  visual_brief: {lang: ko, text: 자연광}
initial_world_state:
  current_status: {lang: ko, text: 산책 중}
  active_goal_note: {lang: ko, text: 필름 한 롤}
  daily_anchors:
    meal_note: {lang: ko, text: 토스트}
    commute_note: {lang: ko, text: 도보}
    small_detail: {lang: ko, text: 의자}
base:
  upbringing_and_habit: {lang: ko, text: 사진관}
  education_and_work: {lang: ko, text: 출판사}
  weekday_and_weekend_routine: {lang: ko, text: 퇴근 후 산책}
  money_contradiction:
    usual_behavior: {lang: ko, text: 절약}
    exception_and_trigger: {lang: ko, text: 필름}
  people:
    - {person_id: p0, relationship_and_name: {lang: ko, text: 동료 유이}, history_and_current_vibe: {lang: ko, text: 친함}}
    - {person_id: p1, relationship_and_name: {lang: ko, text: 엄마}, history_and_current_vibe: {lang: ko, text: 자주 연락}}
    - {person_id: p2, relationship_and_name: {lang: ko, text: 사촌}, history_and_current_vibe: {lang: ko, text: 명절}}
  voice:
    register_and_progression: {lang: ko, text: 담백한 반말}
    length_rhythm_and_punctuation: {lang: ko, text: 짧음}
    humor_and_emoji_policy: {lang: ko, text: 적음}
    avoids: [{lang: ko, text: 과장}]
    sample_letters:
      ordinary_day: {lang: ja, text: 今日も歩いた。}
      after_a_long_silence: {lang: ja, text: 久しぶり。}
      disagreement_or_boundary: {lang: ja, text: そこは違うかな。}
trusted:
  - {key: k1, min_tone_stage: 2, detail: {lang: ko, text: 속내2}}
boundaries: [{lang: ko, text: 실명 비공개}]
photo_catalog:
  - {photo_id: ph1, episode_tags: [walk], default_caption: {lang: ko, text: 산책길}}
  - {photo_id: ph2, episode_tags: [cafe], default_caption: {lang: ko, text: 카페}}
author_notes: [{lang: ko, text: AUTHOR_ONLY}]
`))
	if err != nil {
		t.Fatal(err)
	}
	roster := []persona.Sheet{sheet}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}, World: public.Store{Pool: p}, Budget: billing.Ledger{Pool: p}}
	mux := http.NewServeMux()
	a.RegisterAudit(mux, roster, true)

	userTok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{11}, 32))
	adminTok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{12}, 32))
	cases := []struct {
		name string
		tok  string
		path string
		want int
	}{
		{"unauthenticated blocked", "", "/api/admin/personas/haruka", http.StatusUnauthorized},
		{"non-admin blocked", userTok, "/api/admin/personas/haruka", http.StatusUnauthorized},
		{"unknown persona", adminTok, "/api/admin/personas/missing", http.StatusNotFound},
		{"admin ok", adminTok, "/api/admin/personas/haruka", http.StatusOK},
	}
	for _, tc := range cases {
		req := httptest.NewRequestWithContext(ctx, "GET", tc.path, nil)
		if tc.tok != "" {
			req.Header.Set("Cookie", sessionCookie+"="+tc.tok)
		}
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.name, res.Code, tc.want)
		}
		if tc.want == http.StatusOK {
			body := res.Body.String()
			for _, want := range []string{`"id":"haruka"`, `"aboutNative":"東京で編集事務をしています。"`, `"hometownNoteNative":"駅裏の写真館の前を通ります。"`, `"속내2"`, `"今日も歩いた。"`, `"실명 비공개"`, `"ph1"`} {
				if !strings.Contains(body, want) {
					t.Fatalf("missing %s in %s", want, body)
				}
			}
			if strings.Contains(body, "AUTHOR_ONLY") {
				t.Fatalf("leaked author_notes in %s", body)
			}
		}
	}
}

func TestGuardAdminPages(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true)`); err != nil {
		t.Fatal(err)
	}
	userTok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{21}, 32))
	adminTok := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{22}, 32))
	for _, s := range []struct {
		tok string
		id  int
	}{{userTok, 1}, {adminTok, 2}} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(s.tok), s.id); err != nil {
			t.Fatal(err)
		}
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := API{Accounts: store.Store{Pool: p}}.GuardAdminPages(next)
	cases := []struct {
		name string
		tok  string
		path string
		want int
	}{
		{"anon /admin", "", "/admin", http.StatusNotFound},
		{"anon /admin/", "", "/admin/", http.StatusNotFound},
		{"anon /admin/world", "", "/admin/world", http.StatusNotFound},
		{"anon /admin//world", "", "/admin//world", http.StatusNotFound},
		{"anon /admin%2fworld", "", "/admin%2fworld", http.StatusNotFound},
		{"anon /admin/persona", "", "/admin/persona", http.StatusNotFound},
		{"non-admin /admin", userTok, "/admin", http.StatusNotFound},
		{"non-admin /admin/world", userTok, "/admin/world", http.StatusNotFound},
		{"admin /admin", adminTok, "/admin", http.StatusOK},
		{"admin /admin/persona", adminTok, "/admin/persona", http.StatusOK},
		{"non-admin /inbox passthrough", userTok, "/inbox", http.StatusOK},
	}
	for _, tc := range cases {
		req := httptest.NewRequestWithContext(ctx, "GET", tc.path, nil)
		if tc.tok != "" {
			req.Header.Set("Cookie", sessionCookie+"="+tc.tok)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.name, res.Code, tc.want)
		}
	}
}
