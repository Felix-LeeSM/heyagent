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
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "build/index.html")
	})
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "build/admin.html")
	})
	mux.HandleFunc("GET /admin/world", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "build/admin/world.html")
	})
	mux.HandleFunc("GET /admin/persona", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "build/admin/persona.html")
	})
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
}
