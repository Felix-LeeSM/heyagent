//go:build release

package main

import (
	"errors"
	"testing"

	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestStartLocalQwenReleaseRejectsLocalEnv(t *testing.T) {
	for _, paidFlex := range []string{"", "1"} {
		t.Run("paid-flex="+paidFlex, func(t *testing.T) {
			t.Setenv("HEYAGENT_PAID_FLEX", paidFlex)
			t.Run("disabled-when-unset", func(t *testing.T) {
				t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "")
				t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "")
				ok, err := startLocalQwen(t.Context(), nil, httpapi.API{}, billing.Ledger{}, mail.Worker{})
				if ok || err != nil {
					t.Fatalf("expected false, nil; got %v, %v", ok, err)
				}
			})
			for _, env := range []struct{ key, val string }{
				{"HEYAGENT_LOCAL_QWEN_MODEL", "qwen35-9b"},
				{"HEYAGENT_LOCAL_QWEN_URL", "http://127.0.0.1:18125/v1"},
			} {
				t.Run(env.key, func(t *testing.T) {
					t.Setenv("HEYAGENT_LOCAL_QWEN_MODEL", "")
					t.Setenv("HEYAGENT_LOCAL_QWEN_URL", "")
					t.Setenv(env.key, env.val)
					ok, err := startLocalQwen(t.Context(), nil, httpapi.API{}, billing.Ledger{}, mail.Worker{})
					if ok || !errors.Is(err, errSettings) {
						t.Fatalf("expected false, errSettings; got %v, %v", ok, err)
					}
				})
			}
		})
	}
}
