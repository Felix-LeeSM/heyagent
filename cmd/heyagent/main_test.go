package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScaffoldRouteRemoved(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	routes().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/hello", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /api/hello returned %d", rec.Code)
	}
}
