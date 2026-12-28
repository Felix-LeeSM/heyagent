//go:build !release

package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
)

func TestPenpals(t *testing.T) {
	t.Setenv("HEYAGENT_PAID_FLEX", "")
	t.Setenv("HEYAGENT_LOCAL_AUTH", "")
	t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "")
	t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "")
	t.Setenv("HEYAGENT_OCI_NAMESPACE", "")
	t.Setenv("HEYAGENT_CATALOG_JSON", "")
	p := dbtest.Open(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	for range 2 {
		mux := http.NewServeMux()
		if err := penpals(ctx, mux, store.Store{Pool: p}); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(ctx, "GET", "/api/people", nil)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != 401 {
			t.Fatal(res.Code)
		}
	}
	var ok bool
	if err := p.QueryRow(ctx, "SELECT count(*)>=16 AND NOT EXISTS(SELECT FROM ai_budget_ledger) FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

func TestPenpalsLocalQwenGuard(t *testing.T) {
	p := dbtest.Open(t)
	accounts := store.Store{Pool: p}
	t.Setenv("HEYAGENT_OCI_NAMESPACE", "")
	t.Setenv("HEYAGENT_CATALOG_JSON", "")

	t.Run("requires-local-auth", func(t *testing.T) {
		t.Setenv("HEYAGENT_PAID_FLEX", "")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "")
		t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "qwen35-9b")
		t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if err := penpals(ctx, http.NewServeMux(), accounts); !errors.Is(err, errSettings) {
			t.Fatalf("expected errSettings, got %v", err)
		}
	})

	t.Run("rejects-with-paid-flex", func(t *testing.T) {
		t.Setenv("HEYAGENT_PAID_FLEX", "1")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "1")
		t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "qwen35-9b")
		t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if err := penpals(ctx, http.NewServeMux(), accounts); !errors.Is(err, errSettings) {
			t.Fatalf("expected errSettings, got %v", err)
		}
	})

	t.Run("enables-with-local-auth-and-loopback-url", func(t *testing.T) {
		t.Setenv("HEYAGENT_PAID_FLEX", "")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "1")
		t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "qwen35-9b")
		t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "http://127.0.0.1:18125/v1")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if !localQwenEnabled() {
			t.Fatal("expected localQwenEnabled to be true")
		}
		if err := penpals(ctx, http.NewServeMux(), accounts); err != nil {
			t.Fatalf("expected local qwen startup to succeed, got %v", err)
		}
	})
}

func TestWrapLocalNoAuth(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	accounts := store.Store{Pool: p}
	mux := http.NewServeMux()
	site := httpapi.Site{Local: true}
	if err := site.Register(mux, accounts); err != nil {
		t.Fatal(err)
	}

	t.Run("disabled-by-default", func(t *testing.T) {
		t.Setenv("HEYAGENT_LOCAL_NO_AUTH", "")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "1")
		t.Setenv("HEYAGENT_PAID_FLEX", "")
		h, err := wrapLocalNoAuth(ctx, accounts, mux)
		if err != nil {
			t.Fatal(err)
		}
		res := httptest.NewRecorder()
		site.Protect(h).ServeHTTP(res, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/session", nil))
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", res.Code)
		}
	})

	t.Run("requires-local-auth", func(t *testing.T) {
		t.Setenv("HEYAGENT_LOCAL_NO_AUTH", "1")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "")
		t.Setenv("HEYAGENT_PAID_FLEX", "")
		if _, err := wrapLocalNoAuth(ctx, accounts, mux); !errors.Is(err, errSettings) {
			t.Fatalf("expected errSettings, got %v", err)
		}
	})

	t.Run("rejects-with-paid-flex", func(t *testing.T) {
		t.Setenv("HEYAGENT_LOCAL_NO_AUTH", "1")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "1")
		t.Setenv("HEYAGENT_PAID_FLEX", "1")
		if _, err := wrapLocalNoAuth(ctx, accounts, mux); !errors.Is(err, errSettings) {
			t.Fatalf("expected errSettings, got %v", err)
		}
	})

	t.Run("injects-admin-session", func(t *testing.T) {
		t.Setenv("HEYAGENT_LOCAL_NO_AUTH", "1")
		t.Setenv("HEYAGENT_LOCAL_AUTH", "1")
		t.Setenv("HEYAGENT_PAID_FLEX", "")
		h, err := wrapLocalNoAuth(ctx, accounts, mux)
		if err != nil {
			t.Fatal(err)
		}
		res := httptest.NewRecorder()
		site.Protect(h).ServeHTTP(res, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/session", nil))
		if res.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", res.Code)
		}
		var acct auth.Account
		if err := json.Unmarshal(res.Body.Bytes(), &acct); err != nil || !acct.Admin || acct.ID <= 0 {
			t.Fatalf("expected admin account, got %q (%v)", res.Body.String(), err)
		}
		logoutReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/auth/logout", nil)
		logoutReq.Header.Set("Origin", "http://localhost:5173")
		logoutRes := httptest.NewRecorder()
		site.Protect(h).ServeHTTP(logoutRes, logoutReq)
		if logoutRes.Code != http.StatusNoContent {
			t.Fatalf("expected logout 204, got %d", logoutRes.Code)
		}
		after := httptest.NewRecorder()
		site.Protect(h).ServeHTTP(after, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/session", nil))
		if after.Code != http.StatusOK {
			t.Fatalf("expected logout in local no-auth mode not to delete startup session, got %d", after.Code)
		}
	})
}
