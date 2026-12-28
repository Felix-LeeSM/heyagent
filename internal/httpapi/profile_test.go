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
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestDatabaseOutageReturns503(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32))
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}
	p.Close()

	// Auth Guard with closed DB returns 503 rather than 401.
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/profile", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	res := httptest.NewRecorder()
	a.Guard(false, a.profile).ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("guard on closed db: got %d, want 503", res.Code)
	}

	// Profile PUT with closed DB returns 503 rather than 409.
	putReq := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/profile", strings.NewReader(`{"display_name":"t","handle":"t_1","japanese_level":1,"english_level":1}`))
	putRes := httptest.NewRecorder()
	a.profile(putRes, putReq, auth.Account{ID: 1})
	if putRes.Code != http.StatusServiceUnavailable {
		t.Fatalf("profile PUT on closed db: got %d, want 503", putRes.Code)
	}

	// Photo attachment lookup with closed DB returns 503 rather than 403.
	m := Media{API: a}
	photoReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/photos/00000000-0000-0000-0000-000000000001", nil)
	photoReq.SetPathValue("id", "00000000-0000-0000-0000-000000000001")
	photoRes := httptest.NewRecorder()
	m.attachment(photoRes, photoReq, auth.Account{ID: 1})
	if photoRes.Code != http.StatusServiceUnavailable {
		t.Fatalf("photo lookup on closed db: got %d, want 503", photoRes.Code)
	}
}

func TestProfileHandleAutoAssignedAndImmutable(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, "INSERT INTO users(id) VALUES(42)"); err != nil {
		t.Fatal(err)
	}
	a := API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}

	firstReq := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/profile", strings.NewReader(`{"display_name":"민수","city":"서울","japanese_level":1,"english_level":2}`))
	firstRes := httptest.NewRecorder()
	a.profile(firstRes, firstReq, auth.Account{ID: 42})
	if firstRes.Code != http.StatusOK {
		t.Fatalf("first PUT profile: got %d, want 200", firstRes.Code)
	}
	var first auth.Profile
	if err := json.Unmarshal(firstRes.Body.Bytes(), &first); err != nil || first.Handle != "user_42" {
		t.Fatalf("expected auto-assigned handle user_42, got %q (%v)", first.Handle, err)
	}

	secondReq := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/profile", strings.NewReader(`{"display_name":"민수2","handle":"different_handle","city":"도쿄","japanese_level":2,"english_level":3}`))
	secondRes := httptest.NewRecorder()
	a.profile(secondRes, secondReq, auth.Account{ID: 42})
	if secondRes.Code != http.StatusOK {
		t.Fatalf("second PUT profile: got %d, want 200", secondRes.Code)
	}
	var second auth.Profile
	if err := json.Unmarshal(secondRes.Body.Bytes(), &second); err != nil || second.Handle != "user_42" || second.Name != "민수2" || second.City != "도쿄" {
		t.Fatalf("expected preserved handle user_42 with updated fields, got %+v (%v)", second, err)
	}
}
