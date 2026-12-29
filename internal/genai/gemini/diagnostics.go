package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
)

func finishCode(reason string) string {
	switch reason {
	case "", "FINISH_REASON_UNSPECIFIED", "STOP", "MAX_TOKENS", "SAFETY", "RECITATION", "LANGUAGE", "OTHER", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "MALFORMED_FUNCTION_CALL", "IMAGE_SAFETY", "IMAGE_PROHIBITED_CONTENT", "IMAGE_OTHER", "NO_IMAGE", "IMAGE_RECITATION", "UNEXPECTED_TOOL_CALL", "TOO_MANY_TOOL_CALLS", "MISSING_THOUGHT_SIGNATURE", "MALFORMED_RESPONSE", "ESCALATION", "PUP_LIMITED_DISABLED", "CONTINUATION":
		return reason
	default:
		return "UNKNOWN"
	}
}

type callEvent struct {
	Event    string `json:"event"`
	ID       string `json:"call_id"`
	Model    string `json:"model"`
	Reason   string `json:"reason"`
	Finish   string `json:"finish"`
	Outcome  string `json:"outcome"`
	Searches *int   `json:"searches"`
}

func (c Client) settle(ctx context.Context, id string, call store.Call, res *sendResult) error {
	rate := c.ledger.Rates[call.Model]
	limits := rate.Limits(call.Reason, call.World, call.Photos, call.ExtraInput)
	if u := res.usage; u != nil {
		over := u.Output > limits.Output || u.Thinking > limits.Thinking
		if rate.Level != "" {
			combined := limits.Output + limits.Thinking
			over = u.Output > combined || u.Thinking > combined-u.Output
		}
		if (over || u.Input > limits.Input) && res.err == nil {
			res.err = ErrResponse
			res.diagnostic = "usage_limit"
		}
	}
	switch {
	case res.timedOut || res.err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.diagnostic = "timeout"
	case res.err != nil && errors.Is(ctx.Err(), context.Canceled):
		res.diagnostic = "canceled"
	case res.err != nil && res.diagnostic == "":
		res.diagnostic = "invalid_response"
	}
	meta := store.SettleMeta{FinishReason: res.finishReason, SearchQueries: res.queries, Diagnostic: res.diagnostic}
	for _, tool := range res.calls {
		meta.ToolCalls = append(meta.ToolCalls, tool.Name)
	}
	settle, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	reason, err := c.ledger.SettleWithMeta(settle, id, res.usage, failureCode(call.World, ctx, res.timedOut, res.err), meta)
	outcome := res.diagnostic
	if err != nil {
		outcome = "settlement_failed"
	} else if outcome == "" {
		outcome = "ok"
	}
	if reason == "" {
		reason = call.Reason
		if call.DryRun {
			reason = "admin_dry_run"
		}
	}
	if c.events != nil {
		_ = json.NewEncoder(c.events).Encode(callEvent{"gemini_call", id, call.Model, reason, res.finishReason, outcome, res.queries})
	}
	return err
}
