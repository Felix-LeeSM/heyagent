package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
)

func TestAuthOrigin(t *testing.T) {
	t.Parallel()
	for _, origin := range []string{"", "null", "https://example.invalid", auth.Origin} {
		r := httptest.NewRequestWithContext(t.Context(), "POST", "/api/auth/logout", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		Protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, r)
		if (w.Code == 204) != (origin == auth.Origin) || w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Error(origin, w.Code)
		}
	}
}
