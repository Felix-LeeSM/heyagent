package db

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
)

func TestProfile(t *testing.T) {
	p := database(t)
	ctx := t.Context()
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "INSERT INTO users(id) VALUES(1),(2)")
	token := strings.Repeat("A", 43)
	other := strings.Repeat("B", 42) + "A"
	for i, v := range []string{token, other} {
		if _, err := p.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,authenticated_at,expires_at) VALUES($1,$2,now(),now()+interval '1 day')`, auth.Digest(v), i+1); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	if err := httpapi.Register(mux, store.Store{Pool: p}); err != nil {
		t.Fatal(err)
	}
	call := func(method, cookie, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(ctx, method, "/api/profile", strings.NewReader(body))
		r.Header.Set("Origin", auth.Origin)
		r.Header.Set("Cookie", "__Host-heyagent="+cookie)
		httpapi.Protect(mux).ServeHTTP(w, r)
		return w
	}
	const body = `{"display_name":"테스트","handle":"one","bio":"private","english_level":1,"japanese_level":3}`
	if call("PUT", token, body).Code != 200 || !strings.Contains(call("GET", token, "").Body.String(), "private") {
		t.Fatal("own profile")
	}
	if call("GET", other, "").Code != 204 || call("GET", "", "").Code != 401 {
		t.Fatal("profile disclosure")
	}
	if call("PUT", other, strings.Replace(body, "{", `{"user_id":1,`, 1)).Code != 400 {
		t.Fatal("user override")
	}
}
