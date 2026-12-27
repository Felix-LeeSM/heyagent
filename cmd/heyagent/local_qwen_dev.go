//go:build !release

package main

import (
	"context"
	"net/http"
	"os"

	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/localqwen"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func localQwenEnabled() bool {
	return os.Getenv("HEYAGENT_LOCAL_QWEN_MODEL") != "" &&
		os.Getenv("HEYAGENT_LOCAL_AUTH") == "1" &&
		os.Getenv("HEYAGENT_PAID_FLEX") != "1"
}

func startLocalQwen(ctx context.Context, mux *http.ServeMux, api httpapi.API, ledger billing.Ledger, worker mail.Worker) (bool, error) {
	model := os.Getenv("HEYAGENT_LOCAL_QWEN_MODEL")
	endpoint := os.Getenv("HEYAGENT_LOCAL_QWEN_URL")
	if model == "" && endpoint == "" {
		return false, nil
	}
	if os.Getenv("HEYAGENT_LOCAL_AUTH") != "1" || os.Getenv("HEYAGENT_PAID_FLEX") == "1" || model == "" {
		return false, errSettings
	}
	client, err := localqwen.New(ledger, endpoint, model)
	if err != nil {
		return false, errSettings
	}
	worker.World.Model = model
	worker.World.Client = client
	httpapi.Controls{API: api, Ledger: ledger, Worker: worker}.Register(mux)
	go ledger.Maintain(ctx)
	go worker.World.Run(ctx)
	go worker.Run(ctx)
	return true, nil
}
