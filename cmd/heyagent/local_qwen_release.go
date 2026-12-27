//go:build release

package main

import (
	"context"
	"net/http"

	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func localQwenEnabled() bool {
	return false
}

func startLocalQwen(context.Context, *http.ServeMux, httpapi.API, billing.Ledger, mail.Worker) (bool, error) {
	return false, nil
}
