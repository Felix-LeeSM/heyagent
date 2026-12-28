//go:build release

package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestReleaseSite(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	Register(mux)
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		return rec
	}
	page := get("/")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Hey Agent") {
		t.Fatal("missing landing page")
	}
	routes := []string{
		"/login",
		"/landing",
		"/inbox",
		"/pool",
		"/pool/haruka",
		"/threads/haruka",
		"/notes",
		"/notifications",
		"/profile",
		"/admin",
		"/admin/world",
		"/admin/persona",
	}
	for _, route := range routes {
		res := get(route)
		if res.Code != http.StatusOK || !strings.HasPrefix(res.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("missing %s route: %d %s", route, res.Code, res.Header().Get("Content-Type"))
		}
	}
	css := regexp.MustCompile(`href="([./][^"]+[.]css)"`).FindStringSubmatch(page.Body.String())
	if len(css) != 2 {
		t.Fatal("missing stylesheet")
	}
	asset := get("/" + strings.TrimPrefix(strings.TrimPrefix(css[1], "./"), "/"))
	if asset.Code != http.StatusOK || !strings.HasPrefix(asset.Header().Get("Content-Type"), "text/css") {
		t.Fatal("stylesheet unavailable")
	}
	for _, icon := range []string{"/apple-touch-icon.png", "/icon-192.png", "/icon-512.png"} {
		res := get(icon)
		if res.Code != http.StatusOK || !strings.HasPrefix(res.Header().Get("Content-Type"), "image/png") {
			t.Fatalf("missing %s: %d %s", icon, res.Code, res.Header().Get("Content-Type"))
		}
	}
	manifest := get("/manifest.webmanifest")
	if manifest.Code != http.StatusOK ||
		!strings.HasPrefix(manifest.Header().Get("Content-Type"), "application/manifest+json") ||
		!strings.Contains(manifest.Body.String(), `"heyagent"`) {
		t.Fatalf("missing manifest: %d %s", manifest.Code, manifest.Header().Get("Content-Type"))
	}
	for _, path := range []string{"/api/unknown", "/metrics", "/prototype/penpal", "/_app/"} {
		if get(path).Code != http.StatusNotFound {
			t.Errorf("unexpected access to %s", path)
		}
	}
}
