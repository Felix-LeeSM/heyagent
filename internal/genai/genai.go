package genai

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/jackc/pgx/v5"
)

var (
	ErrResponse  = errors.New("invalid model response")
	ErrConfig    = errors.New("model unavailable")
	ErrTemporary = errors.New("transient model failure")
)

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type ToolHandler func(ctx context.Context, name string, args json.RawMessage) (map[string]any, error)

type Request struct {
	Call           store.Call
	Text           string
	Images         [][]byte
	Tools          []Tool
	HandleTool     ToolHandler
	MaxToolRounds  int
	ResponseSchema map[string]any
}

type Client interface {
	GenerateWith(ctx context.Context, r Request, claim func(pgx.Tx) error) ([]byte, error)
}
