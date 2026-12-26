package db

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	"github.com/go-webauthn/webauthn/webauthn"
)

func TestInvite(t *testing.T) {
	p := database(t)
	ctx := t.Context()
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	s := store.Store{Pool: p}
	code := strings.Repeat("A", 43)
	if err := s.Bootstrap(ctx, code); err != nil {
		t.Fatal(err)
	}
	if s.Bootstrap(ctx, code) == nil {
		t.Fatal("duplicate bootstrap")
	}
	mux := http.NewServeMux()
	if err := httpapi.Register(mux, s); err != nil {
		t.Fatal(err)
	}
	post := func(path, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(ctx, "POST", "/api/auth/"+path, strings.NewReader(`{"code":"`+code+`"}`))
		r.Header.Set("Origin", origin)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		httpapi.Protect(mux).ServeHTTP(w, r)
		return w
	}
	if post("codes/preview", "https://example.invalid", nil).Code != 403 {
		t.Fatal("foreign origin")
	}
	for range 2 {
		w := post("codes/preview", auth.Origin, nil)
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), code) {
			t.Fatal("preview")
		}
	}
	start := post("register/start", auth.Origin, nil)
	if start.Code != 200 || !strings.Contains(start.Body.String(), `"userVerification":"required"`) {
		t.Fatal("registration options")
	}
	flow := start.Result()
	_ = flow.Body.Close()
	if post("finish", auth.Origin, flow.Cookies()[0]).Code != 401 {
		t.Fatal("invalid passkey accepted")
	}
	hash := auth.Digest(code)
	handle := []byte("opaque")
	attempt := func(i byte) error {
		token := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat(string(i), 32)))
		return s.Finish(ctx, store.User{Handle: handle}, &webauthn.Credential{ID: []byte{i}, PublicKey: []byte{i}}, hash, token)
	}
	barrier := make(chan struct{})
	done := make(chan error, 2)
	for _, id := range []byte{1, 2} {
		go func() { <-barrier; done <- attempt(id) }()
	}
	close(barrier)
	a, b := <-done, <-done
	if (a == nil) == (b == nil) {
		t.Fatal("expected one registration")
	}
	if post("codes/preview", auth.Origin, nil).Code != 401 {
		t.Fatal("code replay")
	}
	var uid int64
	if err := p.QueryRow(ctx, "SELECT id FROM users WHERE is_admin").Scan(&uid); err != nil {
		t.Fatal(err)
	}
	code = strings.Repeat("B", 42) + "A"
	hash = auth.Digest(code)
	if _, err := p.Exec(ctx, `INSERT INTO recovery_codes(user_id,code_hash,expires_at) VALUES($1,$2,now()+interval '1 hour')`, uid, hash); err != nil {
		t.Fatal(err)
	}
	if post("codes/preview", auth.Origin, nil).Code != 200 || attempt(3) != nil || attempt(4) == nil {
		t.Fatal("recovery")
	}
	token := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("\x03", 32)))
	if a, err := s.Session(ctx, token); err != nil || !a.Admin || a.ID != uid {
		t.Fatal("session")
	}
	w := post("logout", auth.Origin, &http.Cookie{Name: "__Host-heyagent", Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	if w.Code != 204 || w.Header().Get("Clear-Site-Data") == "" {
		t.Fatal("logout")
	}
	if _, err := s.Session(ctx, token); err == nil {
		t.Fatal("session replay")
	}
}

func TestExpiredCode(t *testing.T) {
	p := database(t)
	ctx := t.Context()
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	s := store.Store{Pool: p}
	code := strings.Repeat("A", 43)
	if err := s.Bootstrap(ctx, code); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "UPDATE invite_codes SET expires_at=now()-interval '1 hour'")
	if _, err := s.Preview(ctx, auth.Digest(code)); err == nil {
		t.Fatal("expired code")
	}
	if err := s.Finish(ctx, store.User{Handle: []byte("test")}, &webauthn.Credential{ID: []byte{1}, PublicKey: []byte{1}}, auth.Digest(code), code); err == nil {
		t.Fatal("expired registration")
	}
}
