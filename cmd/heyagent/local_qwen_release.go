//go:build release

package main

import (
	"context"
	"net/http"
	"os"

	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func localQwenEnabled() bool {
	return false
}

func startLocalQwen(context.Context, *http.ServeMux, httpapi.API, billing.Ledger, mail.Worker) (bool, error) {
	if os.Getenv("HEYAGENT_LOCAL_QWEN_MODEL") != "" || os.Getenv("HEYAGENT_LOCAL_QWEN_URL") != "" {
		return false, errSettings
	}
	return false, nil
}
