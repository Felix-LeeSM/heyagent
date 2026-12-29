package store

import (
	"context"
	"errors"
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
	Reason, Persona, Model      string
	Thread, User, Ref           int64
	Photos, Attempt, ExtraInput int
	World, Catchup, DryRun      bool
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
		if c.DryRun {
			if c.World || c.Photos != 0 || c.ExtraInput != 0 || c.Thread != 0 || c.User != 0 || c.Persona == "" {
				return budget.ErrLimit
			}
			if !rates.AllowsDryRun(free, c.Model) {
				return budget.ErrLimit
			}
		} else if !rates.AllowsWithExtraInput(free, c.Model, c.World, c.Photos, c.ExtraInput) {
			return budget.ErrLimit
		}
		maxCost, err := rates[c.Model].MaximumWithExtraInput(c.World, c.Photos, c.ExtraInput)
		if err != nil {
			return err
		}
		if claim != nil {
			if err = claim(tx); err != nil {
				return err
			}
		}
		purpose := "reply"
		var thread, user any = c.Thread, c.User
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
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'flex',$9,jsonb_build_object('photo_count',$10::int,'catchup',$11::boolean)) RETURNING call_id::text`,
			purpose, c.Reason, c.Persona, user, thread, c.Ref, c.Attempt, c.Model, maxCost, c.Photos, c.Catchup).Scan(&id)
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
		if claim != nil {
			if err := claim(tx); err != nil {
				return err
			}
		}
		purpose := "reply"
		var thread, user any = c.Thread, c.User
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
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'local',0,jsonb_build_object('photo_count',$9::int,'catchup',$10::boolean)) RETURNING call_id::text`,
			purpose, c.Reason, c.Persona, user, thread, c.Ref, c.Attempt, c.Model, c.Photos, c.Catchup).Scan(&id)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (l Ledger) ReleaseUnsent(ctx context.Context, id string) error {
	return l.finish(ctx, id, true, nil, "", nil)
}
func (l Ledger) Settle(ctx context.Context, id string, usage *budget.Usage, errorCode string) error {
	return l.finish(ctx, id, false, usage, errorCode, nil)
}

func (l Ledger) SettleSearch(ctx context.Context, id string, usage *budget.Usage, code string, queries *int) error {
	return l.finish(ctx, id, false, usage, code, queries)
}

func (l Ledger) finish(ctx context.Context, id string, unsent bool, usage *budget.Usage, errorCode string, queries *int) error {
	result := pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT singleton FROM app_settings FOR UPDATE"); err != nil {
			return err
		}
		var reserved int64
		var model, tier string
		err := tx.QueryRow(ctx, "SELECT reserved_micros,model,tier FROM ai_budget_ledger WHERE call_id=$1 AND status='reserved' FOR UPDATE", id).Scan(&reserved, &model, &tier)
		if err != nil {
			return err
		}
		state := "settled"
		var cost any = reserved
		var input, cached, output, thinking any
		var code any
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
		_, err = tx.Exec(ctx, `UPDATE ai_budget_ledger SET status=$2,settled_micros=$3,input_tokens=$4,cached_tokens=$5,output_tokens=$6,thinking_tokens=$7,error_code=$8,search_queries=$9,
 finished_at=clock_timestamp(),latency_ms=GREATEST(0,extract(epoch FROM clock_timestamp()-started_at)*1000)::bigint WHERE call_id=$1`, id, state, cost, input, cached, output, thinking, code, queries)
		return err
	})
	if result == nil && l.Reevaluate != nil {
		_ = l.Resume(ctx, l.Reevaluate)
	}
	return result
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
	for _, name := range models {
		if _, err := l.Rates[name].Maximum(false, 4); err != nil {
			return err
		}
	}
	return pgx.BeginFunc(ctx, l.Pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE app_settings SET monthly_limit_micros=$1,allowed_models=$2,ai_calls_paused=$3", limit, models, paused)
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
