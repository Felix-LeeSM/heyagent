package objectstore

import (
	"bytes"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestPhotoCatalogAssets(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var puts int
	objects := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == "PUT" {
			objects[r.URL.Path] = true
			puts++
			return
		}
		if !objects[r.URL.Path] {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	b := connect(srv.URL, "test", "test")
	makeImage := func(width int) []byte {
		t.Helper()
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, 400)), nil); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	for _, width := range []int{801, 399} {
		if _, err := b.SyncPhoto(t.Context(), "a", "test", makeImage(width), width == 399); err == nil {
			t.Fatal(width)
		}
	}
	for range 2 {
		if _, err := b.SyncPhoto(t.Context(), "a", "avatar", makeImage(400), true); err != nil {
			t.Fatal(err)
		}
		if _, err := b.SyncPhoto(t.Context(), "a", "street", makeImage(800), false); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if puts != 3 {
		t.Fatal(puts)
	}
}
