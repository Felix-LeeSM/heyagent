package store

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/jackc/pgx/v5"
)

func TestRecallWorldHistoryAndOurLetters(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	written := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	exec(`INSERT INTO users(id) VALUES(1),(2);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a','2026-06-15',now()),('b','2026-06-15',now());
INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,milestone_note,photo_tag,keywords) VALUES
('a',1,'2026-03-10','routine_variation','교토 카페 방문','교토 첫 방문','cafe',ARRAY['kyoto','coffee']),
('a',2,'2026-04-05','routine_variation','비 오는 교토 홍차',NULL,NULL,ARRAY['kyoto','tea','rain']),
('a',3,'2026-05-01','routine_variation','오사카 커피 로스터리',NULL,'roaster',ARRAY['osaka','coffee']),
('a',4,'2026-06-20','routine_variation','미래 교토 커피',NULL,NULL,ARRAY['kyoto','coffee']),
('b',1,'2026-03-15','routine_variation','타 캐릭터 교토 커피',NULL,NULL,ARRAY['kyoto','coffee']);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a'),(2,2,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at,topic_summary,keywords) VALUES
(1,1,1,'user','[["Kyoto coffee"]]','` + strings.Repeat("가", 260) + `','2026-03-01T10:00:00Z','2026-03-01T10:00:00Z','교토 카페 질문',ARRAY['kyoto','coffee']),
(2,1,2,'persona','[["Kyoto rain tea"]]','비 오는 날 홍차 이야기','2026-04-02T10:00:00Z','2026-04-02T10:00:00Z','비 오는 교토',ARRAY['kyoto','tea','rain']),
(3,1,3,'user','[["Kyoto tea"]]','홍차 추천','2026-05-03T10:00:00Z','2026-05-03T10:00:00Z','홍차 추천',ARRAY['kyoto','tea']),
(4,1,4,'persona','[["Future"]]','미래 편지','2026-06-20T10:00:00Z','2026-06-20T10:00:00Z','미래',ARRAY['kyoto','coffee']),
(5,1,5,'user','[["Undelivered"]]','미배달','2026-05-10T10:00:00Z',NULL,'미배달',ARRAY['kyoto','coffee']),
(6,2,1,'user','[["Other user"]]','타 사용자 비밀','2026-03-02T10:00:00Z','2026-03-02T10:00:00Z','비밀',ARRAY['kyoto','coffee']);`)

	j := Job{Thread: 1, User: 1, Persona: "a", Written: written}
	// (kyoto OR osaka) AND (coffee OR tea) AND NOT (rain)
	wq := letters.RecallQuery{
		MustAnyGroups: [][]string{{"kyoto", "osaka"}, {"coffee", "tea"}},
		Exclude:       []string{"rain"},
		FromDate:      "2026-03-01",
		ToDate:        "2026-06-15",
		Limit:         5,
	}
	wItems, err := j.RecallWorldHistory(ctx, p, "UTC", wq)
	if err != nil {
		t.Fatal(err)
	}
	if len(wItems) != 2 || wItems[0].Date != "2026-05-01" || wItems[1].Date != "2026-03-10" || wItems[1].MilestoneNote != "교토 첫 방문" {
		t.Fatalf("unexpected world recall items: %+v", wItems)
	}

	// Same CNF on our letters scoped to user 1 / thread 1.
	lq := letters.RecallQuery{
		MustAnyGroups: [][]string{{"kyoto"}, {"coffee", "tea"}},
		Exclude:       []string{"rain"},
		Sender:        "user",
		FromDate:      "2026-03-01",
		ToDate:        "2026-06-15",
		Limit:         5,
	}
	lItems, err := j.RecallOurLetters(ctx, p, "UTC", lq)
	if err != nil {
		t.Fatal(err)
	}
	if len(lItems) != 2 || lItems[0].LetterID != "3" || lItems[1].LetterID != "1" {
		t.Fatalf("unexpected letter recall items: %+v", lItems)
	}
	if !strings.HasSuffix(lItems[1].Excerpt, "…") || utf8.RuneCountInString(lItems[1].Excerpt) != maxRecalledExcerptRunes+1 {
		t.Fatalf("expected rune-truncated excerpt, got len=%d excerpt=%q", utf8.RuneCountInString(lItems[1].Excerpt), lItems[1].Excerpt)
	}

	// Ensure future, undelivered, and user 2's letters are never visible even without filters.
	allUser1, err := j.RecallOurLetters(ctx, p, "UTC", letters.RecallQuery{Limit: 8})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range allUser1 {
		if item.LetterID == "4" || item.LetterID == "5" || item.LetterID == "6" {
			t.Fatalf("leaked restricted letter %s: %+v", item.LetterID, allUser1)
		}
	}
}

func TestWorkerRecallToolAndLetterIndexPersistence(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	var now time.Time
	if err := p.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO users(id) VALUES(1);
INSERT INTO user_profiles(user_id,display_name,handle,japanese_level,english_level) VALUES(1,'test','test',1,1);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now()+interval '1 day');
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(1,now()-interval '90 days');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at,topic_summary,keywords) VALUES
(1,1,1,'user','[["Past Kyoto coffee."]]','Past Kyoto coffee.',now()-interval '60 days',now()-interval '60 days','past coffee',ARRAY['kyoto','coffee']),
(2,1,2,'user','[["Remember that cafe?"]]','Remember that cafe?',now()-interval '1 hour',now()-interval '1 hour',NULL,'{}');
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,next_attempt_at) VALUES(1,1,now()-interval '10 minutes',now()-interval '1 minute',now()-interval '10 minutes');
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(1,1,2);
SELECT setval(pg_get_serial_sequence('letters','id'), 10);
SELECT setval(pg_get_serial_sequence('reply_jobs','id'), 10);`)

	var turn atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Contents []json.RawMessage `json:"contents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
			return
		}
		if turn.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"functionCall":{"name":"recall_our_letters","args":{"must_any_groups":[["kyoto"]],"sender":"user"}}}]}}],"usageMetadata":{"promptTokenCount":120,"candidatesTokenCount":12,"thoughtsTokenCount":0,"totalTokenCount":132,"serviceTier":"flex"}}`))
			return
		}
		if len(body.Contents) != 3 || !strings.Contains(string(body.Contents[2]), "Past Kyoto coffee.") {
			t.Errorf("expected recalled letter in turn 2 functionResponse: %s", body.Contents)
		}
		replyJSON := `{"reply_paragraphs":[["Yes, I still remember that quiet cafe in Kyoto."]],"letter_index":{"reply_topic":"remembered kyoto cafe","reply_keywords":["Kyoto","Cafe","Memory"],"user_letters":[{"letter_id":"2","topic":"asking about kyoto cafe","keywords":["Kyoto","Cafe"]}]}}`
		encoded, _ := json.Marshal(replyJSON)
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"role":"model","parts":[{"text":` + string(encoded) + `}]}}],"usageMetadata":{"promptTokenCount":180,"candidatesTokenCount":40,"thoughtsTokenCount":0,"totalTokenCount":220,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localModel{dest, srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()

	l := billing.Ledger{Pool: p, Rates: budget.Rates{"gemini-test": {Input: 1000000, Output: 1000000}}}
	if err := l.Configure(ctx, 500000, []string{"gemini-test"}, false); err != nil {
		t.Fatal(err)
	}
	sheet := persona.Sheet{PersonaID: "a"}
	sheet.Profile.PrimaryLanguage = "en"
	sheet.Profile.TimeZone = "UTC"
	sheet.Profile.ReplyTempo = "hours_to_day"
	sheet.Profile.ScheduleProfile = "weekday_office"
	w := Worker{World: public.Worker{Pool: p, Client: gemini.New(l, "synthetic"), Model: "gemini-test", Roster: []persona.Sheet{sheet}, Clock: func() time.Time { return now }}}
	if err := w.Once(ctx); err != nil {
		t.Fatalf("Worker.Once failed: %v", err)
	}
	exec("UPDATE reply_jobs SET deliver_at=now()-interval '1 second' WHERE id=1")
	if err := w.Deliver(ctx, nil); err != nil {
		t.Fatalf("Worker.Deliver failed: %v", err)
	}
	if turn.Load() != 2 {
		t.Fatalf("expected 2 model turns, got %d", turn.Load())
	}
	var userTopic, replyTopic string
	var userKW, replyKW []string
	if err := p.QueryRow(ctx, "SELECT coalesce(topic_summary,''), keywords FROM letters WHERE id=2").Scan(&userTopic, &userKW); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, "SELECT coalesce(topic_summary,''), keywords FROM letters WHERE sender='persona' AND reply_job_id=1").Scan(&replyTopic, &replyKW); err != nil {
		t.Fatal(err)
	}
	if userTopic != "asking about kyoto cafe" || !slices.Equal(userKW, []string{"kyoto", "cafe"}) {
		t.Fatalf("unexpected user letter index: topic=%q kw=%v", userTopic, userKW)
	}
	if replyTopic != "remembered kyoto cafe" || !slices.Equal(replyKW, []string{"kyoto", "cafe", "memory"}) {
		t.Fatalf("unexpected reply letter index: topic=%q kw=%v", replyTopic, replyKW)
	}
}

func TestPromptChronicleShedding(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	// Seed oldest-first matching MergeSeasonDigests production order.
	seasonJSON := `[{"season":"2025년 겨울","summary":"` + strings.Repeat("겨", 100) + `"},{"season":"2026년 봄","summary":"` + strings.Repeat("봄", 100) + `"}]`
	exec(`INSERT INTO users(id) VALUES(1);
INSERT INTO user_profiles(user_id,display_name,handle,japanese_level,english_level) VALUES(1,'test','test',1,1);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at,season_digests) VALUES('a','2026-06-15',now(),'` + seasonJSON + `');
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(1,'2026-01-01T00:00:00Z');
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,'2026-06-15T11:30:00Z','2026-06-15T11:30:00Z');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES
(1,1,1,'user','[["` + strings.Repeat("a", 2000) + `"]]','long','2026-06-15T11:00:00Z','2026-06-15T11:00:00Z');
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(1,1,1);
INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,milestone_note) VALUES
('a',1,'2026-01-10','routine_variation','old','이정표_1'),
('a',2,'2026-02-10','routine_variation','mid','이정표_2'),
('a',3,'2026-05-10','routine_variation','new','이정표_3');`)

	sheet := persona.Sheet{PersonaID: "a"}
	sheet.Profile.PrimaryLanguage = "en"
	sheet.Profile.TimeZone = "UTC"
	sheet.Profile.ReplyTempo = "hours_to_day"
	sheet.Profile.ScheduleProfile = "weekday_office"
	j := Job{ID: 1, Thread: 1, User: 1, Persona: "a", Written: now}

	// Normal case: Seasons and Milestones are both emitted under 12,000B.
	var text string
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		b, err := j.build(ctx, tx, sheet, nil)
		text = b.Text
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(text) > 12000 || !strings.Contains(text, "2026년 봄") || !strings.Contains(text, "2025년 겨울") || !strings.Contains(text, "이정표_3") || !strings.Contains(text, "이정표_1") {
		t.Fatalf("expected full seasons and milestones under 12000B (len=%d)", len(text))
	}

	// Compute letter length that exceeds 12,000B with both seasons + milestones, yet fits with 0 milestones and 1 newest season.
	var fullPayload struct {
		Milestones []json.RawMessage
		Seasons    []json.RawMessage
	}
	idx0 := strings.Index(text, `{"Profile"`)
	if idx0 < 0 || json.Unmarshal([]byte(text[idx0:]), &fullPayload) != nil {
		t.Fatalf("failed to decode initial prompt payload JSON")
	}
	mRaw, _ := json.Marshal(fullPayload.Milestones)
	oldestSeasonRaw, _ := json.Marshal(fullPayload.Seasons[0])
	// With letter id=1 ("a"*2000), both seasons and all 3 milestones are present in `text`.
	// Adding `delta` grows `original_text`/paragraphs by ~`delta` bytes (in `Letters[0].Body`),
	// so subtracting `len(mRaw)` and `len(oldestSeasonRaw)/2` forces all milestones and the oldest season out while keeping the newest season.
	delta := 12000 - len(text) + len(mRaw) + len(oldestSeasonRaw)/2
	huge := strings.Repeat("b", 2000+delta)
	if _, err := p.Exec(ctx, `UPDATE letters SET paragraphs=jsonb_build_array(jsonb_build_array($1::text)) WHERE id=1`, huge); err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		b, err := j.build(ctx, tx, sheet, nil)
		text = b.Text
		return err
	}); err != nil {
		t.Fatalf("expected shedding instead of overflow, got %v", err)
	}
	if len(text) > 12000 {
		t.Fatalf("built prompt exceeded 12000B: %d", len(text))
	}
	var payload struct {
		Seasons    []json.RawMessage
		Milestones []json.RawMessage
	}
	idx := strings.Index(text, `{"Profile"`)
	if idx < 0 || json.Unmarshal([]byte(text[idx:]), &payload) != nil {
		t.Fatalf("failed to decode prompt payload JSON")
	}
	if len(payload.Milestones) != 0 || len(payload.Seasons) != 1 || !strings.Contains(string(payload.Seasons[0]), "2026년 봄") {
		t.Fatalf("expected 0 milestones and only newest season 2026년 봄, got milestones=%d seasons=%s", len(payload.Milestones), payload.Seasons)
	}
}
