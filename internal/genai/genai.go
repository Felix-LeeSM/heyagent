package genai

import (
	"context"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/jackc/pgx/v5"
)

var (
	ErrResponse  = errors.New("invalid model response")
	ErrConfig    = errors.New("model unavailable")
	ErrTemporary = errors.New("transient model failure")
)

type Request struct {
	Call   store.Call
	Text   string
	Images [][]byte
}

type Client interface {
	GenerateWith(ctx context.Context, r Request, claim func(pgx.Tx) error) ([]byte, error)
}
