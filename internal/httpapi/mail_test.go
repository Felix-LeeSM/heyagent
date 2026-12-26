package httpapi

import (
	"bytes"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
)

func TestOwnerMail(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())`); err != nil {
		t.Fatal(err)
	}
	token := func(n int) string {
		return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(n & 255)}, 32))
	}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token(id)), id); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	m := Mail{API: API{Accounts: store.Store{Pool: p}}, Clock: func() time.Time { return time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC) }}
	m.Roster[0] = persona.Sheet{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo", ReplyTempo: "hours_to_day", ScheduleProfile: "weekday_office", PrimaryLanguage: "ja", Traits: []string{"담백함"}}}
	m.Register(mux)
	call := func(id int, method, path, text string, code int) string {
		t.Helper()
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		if form.WriteField("text", text) != nil || form.Close() != nil {
			t.Fatal("form")
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/"+path, &buf)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token(id), Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		req.Header.Set("Origin", auth.Origin)
		req.Header.Set("Content-Type", form.FormDataContentType())
		res := httptest.NewRecorder()
		Protect(mux).ServeHTTP(res, req)
		if res.Code != code {
			t.Fatal(path, res.Code)
		}
		return res.Body.String()
	}
	call(0, "GET", "inbox", "", 401)
	call(1, "PUT", "people/a/favourite", "", 200)
	if !strings.Contains(call(1, "GET", "people?language=ja", "", 200), `"favourite":true`) {
		t.Fatal("missing favourite")
	}
	call(1, "POST", "threads/a", "", 400)
	call(1, "POST", "threads/a", "private1", 200)
	call(1, "POST", "threads/a", "private2", 200)
	var joined int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM reply_job_inputs").Scan(&joined); err != nil || joined != 2 {
		t.Fatal("merge", joined, err)
	}
	if _, err := p.Exec(ctx, `UPDATE reply_jobs SET status='scheduled',draft_payload='{"Body":[["secret"]]}',last_error_code='E_PRIVATE'`); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"inbox", "threads/a"} {
		own := call(1, "GET", path, "", 200)
		other := call(2, "GET", path, "", 200)
		if !strings.Contains(own, "private2") || strings.Contains(other, "private") || strings.Contains(own+other, "secret") || strings.Contains(own+other, "E_PRIVATE") {
			t.Fatal("scope", path)
		}
	}
}
