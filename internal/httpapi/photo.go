package httpapi

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
)

type Media struct {
	API
	Avatars map[string]string
	Get     func(context.Context, string) ([]byte, error)
}

func (m Media) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/photos/{id}", m.Guard(false, m.attachment))
	mux.HandleFunc("GET /api/avatars/{id}", m.Guard(false, m.avatar))
}

func (m Media) avatar(w http.ResponseWriter, r *http.Request, user auth.Account) {
	key := m.Avatars[r.PathValue("id")]
	if key == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	m.serve(w, r, user, photos.Photo{Source: photos.Avatar}, key)
}

func (m Media) attachment(w http.ResponseWriter, r *http.Request, user auth.Account) {
	var p photos.Photo
	var full, thumb string
	err := m.Accounts.Pool.QueryRow(r.Context(), `SELECT f.source,t.user_id,l.delivered_at IS NOT NULL,f.object_key,coalesce(f.thumb_object_key,f.object_key)
FROM letter_photos f JOIN letters l ON l.id=f.letter_id JOIN threads t ON t.id=l.thread_id WHERE f.id=$1 AND l.delivered_at<=now()`, r.PathValue("id")).Scan(&p.Source, &p.Owner, &p.Delivered, &full, &thumb)
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	switch r.URL.Query().Get("size") {
	case "thumb":
		full = thumb
	case "full", "":
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.serve(w, r, user, p, full)
}

func (m Media) serve(w http.ResponseWriter, r *http.Request, user auth.Account, p photos.Photo, key string) {
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(key)))
	decision := p.Read(user.ID, etag, r.Header.Get("If-None-Match"))
	if decision == photos.Denied {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if decision == photos.NotModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if m.Get == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	data, err := m.Get(r.Context(), key)
	if err != nil {
		w.Header().Del("ETag")
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}
