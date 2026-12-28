//go:build release

package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// all: includes the _app assets produced by SvelteKit.
//
//go:embed all:build
var files embed.FS

func Register(mux *http.ServeMux) {
	staticPages := map[string]string{
		"GET /{$}":           "build/index.html",
		"GET /login":         "build/login.html",
		"GET /landing":       "build/landing.html",
		"GET /inbox":         "build/inbox.html",
		"GET /pool":          "build/pool.html",
		"GET /notes":         "build/notes.html",
		"GET /notifications": "build/notifications.html",
		"GET /profile":       "build/profile.html",
		"GET /admin":         "build/admin.html",
		"GET /admin/world":   "build/admin/world.html",
		"GET /admin/persona": "build/admin/persona.html",
		"GET /threads/{id}":  "build/200.html",
		"GET /pool/{id}":     "build/200.html",
	}
	for pattern, file := range staticPages {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, files, file)
		})
	}
	assets, err := fs.Sub(files, "build")
	if err != nil {
		panic(err)
	}
	server := http.FileServerFS(assets)
	serve := func(w http.ResponseWriter, r *http.Request) {
		name := "build" + r.URL.Path
		info, err := fs.Stat(files, name)
		if err != nil || !info.Mode().IsRegular() || strings.HasSuffix(name, ".map") {
			http.NotFound(w, r)
			return
		}
		server.ServeHTTP(w, r)
	}
	mux.HandleFunc("GET /_app/", serve)
	mux.HandleFunc("GET /robots.txt", serve)
	mux.HandleFunc("GET /apple-touch-icon.png", serve)
	mux.HandleFunc("GET /icon-192.png", serve)
	mux.HandleFunc("GET /icon-512.png", serve)
	mux.HandleFunc("GET /manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
		serve(w, r)
	})
}
