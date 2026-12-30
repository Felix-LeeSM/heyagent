package store

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Ledger struct {
	Pool       *pgxpool.Pool
	Rates      budget.Rates
	Reevaluate Reevaluate
}

type Call struct {
	Reason, Persona, Model                 string
	Thread, User, Ref                      int64
	Photos, Attempt, ExtraInput, ToolRound int
	World, Catchup, DryRun                 bool
}

// SettleMeta carries non-sensitive telemetry merged into ai_budget_ledger.trigger_meta.
type SettleMeta struct {
	Diagnostic    string
	SearchQueries *int
	ToolCalls     []string
	FinishReason  string
}

func (l Ledger) ActiveModel(ctx context.Context, fallback string) string {
	return l.ModelFor(ctx, "reply", fallback)
}

func (l Ledger) ModelFor(ctx context.Context, purpose, fallback string) string {
	if l.Pool == nil {
		return fallback
	}
	return ModelForTx(ctx, l.Pool, purpose, fallback)
}

func (l Ledger) ExplicitModelFor(ctx context.Context, purpose string) string {
	if l.Pool == nil {
		return ""
	}
	var m *string
	if err := l.Pool.QueryRow(ctx, "SELECT NULLIF(model_routes->>$1,'') FROM app_settings WHERE singleton", purpose).Scan(&m); err != nil || m == nil {
		return ""
	}
	return *m
}

type modelRowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func ActiveModelTx(ctx context.Context, q modelRowQuerier, fallback string) string {
	return ModelForTx(ctx, q, "reply", fallback)
}

func ModelForTx(ctx context.Context, q modelRowQuerier, purpose, fallback string) string {
	if q == nil {
		return fallback
	}
	var m *string
	if err := q.QueryRow(ctx, "SELECT COALESCE(NULLIF(model_routes->>$1,''), NULLIF(model_routes->>'reply',''), allowed_models[1]) FROM app_settings WHERE singleton", purpose).Scan(&m); err != nil || m == nil || *m == "" {
		return fallback
	}
	return *m
}

func (l Ledger) available(ctx context.Context, tx pgx.Tx) (budget.Rates, int64, error) {
	var limit int64
	var models []string
	var paused bool
	err := tx.QueryRow(ctx, `SELECT monthly_limit_micros,allowed_models,ai_calls_paused
 FROM app_settings WHERE singleton FOR UPDATE`).Scan(&limit, &models, &paused)
	if err != nil {
		return nil, 0, err
	}
	if paused || limit <= 0 {
		return nil, 0, budget.ErrLimit
	}
	rates := budget.Rates{}
	for _, model := range models {
		rates[model] = l.Rates[model]
	}
	var used int64
	err = tx.QueryRow(ctx, `SELECT COALESCE(sum(COALESCE(settled_micros,reserved_micros)),0)::bigint
 FROM ai_budget_ledger WHERE status!='released' AND started_at>=date_trunc('month',now(),'UTC')`).Scan(&used)
	return rates, limit - used, err
}

func (l Ledger) Reserve(ctx context.Context, c Call) (string, error) {
	return l.ReserveWith(ctx, c, nil)
}

func (l Ledger) ReserveWith(ctx context.Context, c Call, claim func(pgx.Tx) error) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		rates, free, err := l.available(ctx, tx)
		if err != nil {
			return err
		}
		var maxCost int64
		switch {
		case c.DryRun:
			if c.World || c.Photos != 0 || c.ExtraInput != 0 || c.Thread != 0 || c.User != 0 || c.Persona == "" {
				return budget.ErrLimit
			}
			if !rates.AllowsDryRun(free, c.Model) {
				return budget.ErrLimit
			}
			maxCost, err = rates[c.Model].MaximumWithExtraInput(c.World, c.Photos, c.ExtraInput)
			if err != nil {
				return err
			}
		case c.Reason == "note_explain":
			if c.World || c.Photos != 0 || c.ExtraInput != 0 || c.User == 0 || (c.Thread == 0) != (c.Persona == "") {
				return budget.ErrLimit
			}
			price, ok := l.Rates[c.Model]
			if !ok {
				return budget.ErrLimit
			}
			maxCost, err = price.Cost(price.Limits(c.Reason, false, 0, 0))
			if err != nil || maxCost > free {
				return budget.ErrLimit
			}
		default:
			if !rates.AllowsWithExtraInput(free, c.Model, c.World, c.Photos, c.ExtraInput) {
				return budget.ErrLimit
			}
			maxCost, err = rates[c.Model].MaximumWithExtraInput(c.World, c.Photos, c.ExtraInput)
			if err != nil {
				return err
			}
			if c.Reason == "work_search" || c.Reason == "work_commentary" {
				price := rates[c.Model]
				maxCost, err = price.Cost(price.Limits(c.Reason, c.World, c.Photos, c.ExtraInput))
				if err != nil || maxCost > free {
					return budget.ErrLimit
				}
			}
		}
		if claim != nil {
			if err = claim(tx); err != nil {
				return err
			}
		}
		purpose := "reply"
		var thread, user, persona any = c.Thread, c.User, c.Persona
		switch {
		case c.DryRun:
			purpose = "admin_dry_run"
			c.Reason = "admin_dry_run"
			c.Ref = 0
			c.Attempt = 1
			thread, user = nil, nil
		case c.World:
			if c.Thread != 0 || c.User != 0 {
				return budget.ErrLimit
			}
			purpose = "world_tick"
			thread, user = nil, nil
		case c.Reason == "work_commentary":
			c.Attempt = 1
		case c.Reason == "note_explain":
			purpose = "note_explain"
			c.Attempt = 1
			if c.Thread == 0 {
				thread = nil
			}
			if c.Persona == "" {
				persona = nil
			}
		case c.Reason == "work_search":
			// Keep one search in flight. Missing usage blocks further requests until the UTC reset.
			var count, pending int
			if err = tx.QueryRow(ctx, searchTotals).Scan(&count, &pending); err != nil {
				return err
			}
			if pending != 0 || count >= MonthlySearchLimit {
				return budget.ErrLimit
			}
		default:
			var previous int
			if err = tx.QueryRow(ctx, "SELECT coalesce(max(attempt_no),0) FROM ai_budget_ledger WHERE purpose='reply' AND ref_id=$1", c.Ref).Scan(&previous); err != nil {
				return err
			}
			if previous > 0 {
				c.Attempt = previous + 1
				c.Reason = "user_letter_reply_retry"
			}
		}
		return tx.QueryRow(ctx, `INSERT INTO ai_budget_ledger
 (purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros,trigger_meta)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'flex',$9,jsonb_build_object('photo_count',$10::int,'catchup',$11::boolean,'tool_round',$12::int)) RETURNING call_id::text`,
			purpose, c.Reason, persona, user, thread, c.Ref, c.Attempt, c.Model, maxCost, c.Photos, c.Catchup, c.ToolRound).Scan(&id)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (l Ledger) ReserveLocalWith(ctx context.Context, c Call, claim func(pgx.Tx) error) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT singleton FROM app_settings FOR UPDATE"); err != nil {
			return err
		}
		if c.Model == "" {
			return budget.ErrLimit
		}
		if c.DryRun && (c.World || c.Photos != 0 || c.ExtraInput != 0 || c.Thread != 0 || c.User != 0 || c.Persona == "") {
			return budget.ErrLimit
		}
		if c.Reason == "note_explain" && (c.World || c.Photos != 0 || c.ExtraInput != 0 || c.User == 0 || (c.Thread == 0) != (c.Persona == "")) {
			return budget.ErrLimit
		}
		if claim != nil {
			if err := claim(tx); err != nil {
				return err
			}
		}
		purpose := "reply"
		var thread, user, persona any = c.Thread, c.User, c.Persona
		switch {
		case c.DryRun:
			purpose = "admin_dry_run"
			c.Reason = "admin_dry_run"
			c.Ref = 0
			c.Attempt = 1
			thread, user = nil, nil
		case c.World:
			if c.Thread != 0 || c.User != 0 {
				return budget.ErrLimit
			}
			purpose = "world_tick"
			thread, user = nil, nil
		case c.Reason == "note_explain":
			purpose = "note_explain"
			c.Attempt = 1
			if c.Thread == 0 {
				thread = nil
			}
			if c.Persona == "" {
				persona = nil
			}
		default:
			var previous int
			if err := tx.QueryRow(ctx, "SELECT coalesce(max(attempt_no),0) FROM ai_budget_ledger WHERE purpose='reply' AND ref_id=$1", c.Ref).Scan(&previous); err != nil {
				return err
			}
			if previous > 0 {
				c.Attempt = previous + 1
				c.Reason = "user_letter_reply_retry"
			}
		}
		return tx.QueryRow(ctx, `INSERT INTO ai_budget_ledger
 (purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros,trigger_meta)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'local',0,jsonb_build_object('photo_count',$9::int,'catchup',$10::boolean,'tool_round',$11::int)) RETURNING call_id::text`,
			purpose, c.Reason, persona, user, thread, c.Ref, c.Attempt, c.Model, c.Photos, c.Catchup, c.ToolRound).Scan(&id)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (l Ledger) ReleaseUnsent(ctx context.Context, id string) error {
	_, err := l.finish(ctx, id, true, nil, "", SettleMeta{})
	return err
}
func (l Ledger) Settle(ctx context.Context, id string, usage *budget.Usage, errorCode string) error {
	_, err := l.finish(ctx, id, false, usage, errorCode, SettleMeta{})
	return err
}
func (l Ledger) SettleWithMeta(ctx context.Context, id string, usage *budget.Usage, errorCode string, meta SettleMeta) (string, error) {
	return l.finish(ctx, id, false, usage, errorCode, meta)
}

var validToolCallName = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

const maxLoggedToolCalls = 8

func safeMetaJSON(meta SettleMeta, savedMicros int64) string {
	extra := map[string]any{}
	if meta.Diagnostic != "" {
		extra["diagnostic"] = meta.Diagnostic
	}
	if len(meta.ToolCalls) > 0 {
		names := make([]string, 0, min(len(meta.ToolCalls), maxLoggedToolCalls))
		for _, name := range meta.ToolCalls {
			cleaned := strings.TrimSpace(name)
			if validToolCallName.MatchString(cleaned) {
				names = append(names, cleaned)
			}
			if len(names) == maxLoggedToolCalls {
				break
			}
		}
		if len(names) > 0 {
			extra["tool_calls"] = names
		}
	}
	if reason := strings.TrimSpace(meta.FinishReason); reason != "" && len(reason) <= 40 {
		extra["finish_reason"] = reason
	}
	if savedMicros > 0 {
		extra["saved_micros"] = savedMicros
	}
	if len(extra) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(extra)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func (l Ledger) finish(ctx context.Context, id string, unsent bool, usage *budget.Usage, errorCode string, meta SettleMeta) (string, error) {
	var reason string
	result := pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT singleton FROM app_settings FOR UPDATE"); err != nil {
			return err
		}
		var reserved int64
		var model, tier string
		err := tx.QueryRow(ctx, "SELECT reserved_micros,model,tier,trigger_reason FROM ai_budget_ledger WHERE call_id=$1 AND status='reserved' FOR UPDATE", id).Scan(&reserved, &model, &tier, &reason)
		if err != nil {
			return err
		}
		state := "settled"
		var cost any = reserved
		var input, cached, output, thinking any
		var code any
		var savedMicros int64
		if tier == "local" {
			if usage != nil {
				input, cached, output, thinking = usage.Input, usage.Cached, usage.Output, usage.Thinking
			}
			switch {
			case unsent:
				state = "released"
				cost = nil
			case errorCode != "":
				state = "failed"
				cost = nil
				code = errorCode
			default:
				cost = int64(0)
			}
		} else {
			switch {
			case unsent:
				state = "released"
				cost = nil
			case usage != nil:
				if errorCode != "" {
					code = errorCode
				}
				actual, e := l.Rates[model].Cost(*usage)
				if e == nil {
					cost = actual
					input, cached, output, thinking = usage.Input, usage.Cached, usage.Output, usage.Thinking
					savedMicros = l.Rates[model].CachedSavings(*usage)
					if actual > reserved {
						if _, err = tx.Exec(ctx, "UPDATE app_settings SET ai_calls_paused=true"); err != nil {
							return err
						}
					}
				}
			case errorCode != "":
				state = "failed"
				cost = nil
				code = errorCode
			}
		}
		_, err = tx.Exec(ctx, `UPDATE ai_budget_ledger SET status=$2,settled_micros=$3,input_tokens=$4,cached_tokens=$5,output_tokens=$6,thinking_tokens=$7,error_code=$8,
 trigger_meta=trigger_meta || $9::jsonb,search_queries=$10,
 finished_at=clock_timestamp(),latency_ms=GREATEST(0,extract(epoch FROM clock_timestamp()-started_at)*1000)::bigint WHERE call_id=$1`, id, state, cost, input, cached, output, thinking, code, safeMetaJSON(meta, savedMicros), meta.SearchQueries)
		return err
	})
	if result == nil && l.Reevaluate != nil {
		_ = l.Resume(ctx, l.Reevaluate)
	}
	return reason, result
}

// Reevaluate runs inside the app_settings FOR UPDATE lock without coupling budget/store to reply_jobs.
type Reevaluate func(context.Context, pgx.Tx, budget.Rates, int64) error

func (l Ledger) Resume(ctx context.Context, reevaluate Reevaluate) error {
	return pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		return l.resume(ctx, tx, reevaluate)
	})
}
func (l Ledger) resume(ctx context.Context, tx pgx.Tx, reevaluate Reevaluate) error {
	rates, free, err := l.available(ctx, tx)
	if errors.Is(err, budget.ErrLimit) {
		return nil
	}
	if err != nil {
		return err
	}
	return reevaluate(ctx, tx, rates, free)
}

func (l Ledger) Configure(ctx context.Context, limit int64, models []string, paused bool) error {
	var routes budget.ModelRoutes
	if len(models) > 0 {
		routes.Reply = models[0]
	}
	return l.ConfigureWithRoutes(ctx, limit, models, routes, paused)
}

func (l Ledger) ConfigureWithRoutes(ctx context.Context, limit int64, models []string, routes budget.ModelRoutes, paused bool) error {
	for _, name := range models {
		if _, err := l.Rates[name].Maximum(false, 4); err != nil {
			return err
		}
	}
	rawRoutes, err := json.Marshal(routes)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE app_settings SET monthly_limit_micros=$1,allowed_models=$2,model_routes=$3,ai_calls_paused=$4", limit, models, rawRoutes, paused)
		if err == nil && !paused && l.Reevaluate != nil {
			return l.resume(ctx, tx, l.Reevaluate)
		}
		return err
	})
}

func (l Ledger) Maintain(ctx context.Context) {
	ticks := time.NewTicker(time.Minute)
	defer ticks.Stop()
	for {
		_ = pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SELECT singleton FROM app_settings FOR UPDATE"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, "UPDATE ai_budget_ledger SET status='settled', settled_micros=reserved_micros,finished_at=now(),error_code=$1 WHERE status='reserved' AND started_at<now()-interval '30 minutes'", string(budget.ErrCodeTimeout))
			return err
		})
		if l.Reevaluate != nil {
			_ = l.Resume(ctx, l.Reevaluate)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}
