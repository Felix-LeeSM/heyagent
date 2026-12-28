package httpapi

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
)

const maxVariantCacheEntries = 256

type variantCache struct {
	mu    sync.Mutex
	order []string
	items map[string][]byte
}

func newVariantCache() *variantCache {
	return &variantCache{items: make(map[string][]byte, maxVariantCacheEntries)}
}

func (c *variantCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.items[key]
	return v, ok
}

func (c *variantCache) set(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.items[key]; exists {
		c.items[key] = data
		return
	}
	if len(c.order) >= maxVariantCacheEntries {
		evict := c.order[0]
		c.order = c.order[1:]
		delete(c.items, evict)
	}
	c.order = append(c.order, key)
	c.items[key] = data
}

type Media struct {
	API
	Avatars map[string]string
	Get     func(context.Context, string) ([]byte, error)
	cache   *variantCache
}

func (m Media) Register(mux *http.ServeMux) {
	m.cache = newVariantCache()
	mux.HandleFunc("GET /api/photos/{id}", m.Guard(false, m.attachment))
	mux.HandleFunc("GET /api/avatars/{id}", m.Guard(false, m.avatar))
}

func (m Media) avatar(w http.ResponseWriter, r *http.Request, user auth.Account) {
	key := m.Avatars[r.PathValue("id")]
	if key == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	size := r.URL.Query().Get("size")
	var maxSide int
	switch size {
	case "sm":
		maxSide = 96
	case "md":
		maxSide = 200
	case "lg", "":
		size = "lg"
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.serve(w, r, user, photos.Photo{Source: photos.Avatar}, key, size, maxSide)
}

func (m Media) attachment(w http.ResponseWriter, r *http.Request, user auth.Account) {
	rec, err := m.Mail.LookupPhoto(r.Context(), r.PathValue("id"))
	if errors.Is(err, mail.ErrNotFound) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	size := r.URL.Query().Get("size")
	key := rec.Full
	var maxSide int
	switch size {
	case "sm":
		key = rec.Thumb
		maxSide = 240
	case "thumb":
		key = rec.Thumb
	case "full", "":
		size = "full"
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.serve(w, r, user, rec.Photo, key, size, maxSide)
}

func (m Media) serve(w http.ResponseWriter, r *http.Request, user auth.Account, p photos.Photo, key, size string, maxSide int) {
	cacheKey := key + "|" + size
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(cacheKey)))
	decision := p.Read(user.ID, etag, r.Header.Get("If-None-Match"))
	if decision == photos.Denied {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	control := photos.PhotoCacheControl
	if p.Source == photos.Avatar {
		control = photos.AvatarCacheControl
	}
	w.Header().Set("Cache-Control", control)
	w.Header().Set("ETag", etag)
	w.Header().Set("Vary", "Cookie")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if decision == photos.NotModified {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if m.cache != nil {
		if data, ok := m.cache.get(cacheKey); ok {
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(data)
			return
		}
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
	if maxSide > 0 {
		resized, err := photos.ResizeVariant(data, maxSide)
		if err != nil {
			w.Header().Del("ETag")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		data = resized
	}
	if m.cache != nil {
		m.cache.set(cacheKey, data)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}
