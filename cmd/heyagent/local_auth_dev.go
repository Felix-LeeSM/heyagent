//go:build !release

package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"os"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
)

func wrapLocalNoAuth(ctx context.Context, accounts store.Store, next http.Handler) (http.Handler, error) {
	if os.Getenv("HEYAGENT_LOCAL_NO_AUTH") != "1" {
		return next, nil
	}
	if os.Getenv("HEYAGENT_LOCAL_AUTH") != "1" || os.Getenv("HEYAGENT_PAID_FLEX") == "1" {
		return nil, errSettings
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if err := accounts.EnsureLocalSession(ctx, token); err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/auth/logout" {
			next.ServeHTTP(w, r)
			return
		}
		if _, err := r.Cookie(httpapi.SessionCookie); err != nil {
			req := r.Clone(r.Context())
			req.AddCookie(&http.Cookie{
				Name:     httpapi.SessionCookie,
				Value:    token,
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteLaxMode,
			})
			next.ServeHTTP(w, req)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}
