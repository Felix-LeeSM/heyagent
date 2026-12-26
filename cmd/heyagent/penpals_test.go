//go:build !release

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
)

func TestPenpals(t *testing.T) {
	t.Setenv("HEYAGENT_PAID_FLEX", "")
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
	if err := p.QueryRow(ctx, "SELECT count(*)=16 AND NOT EXISTS(SELECT FROM ai_budget_ledger) FROM persona_world_state").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}
