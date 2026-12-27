//go:build release

package main

import (
	"context"
	"net/http"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
)

func wrapLocalNoAuth(_ context.Context, _ store.Store, next http.Handler) (http.Handler, error) {
	return next, nil
}
