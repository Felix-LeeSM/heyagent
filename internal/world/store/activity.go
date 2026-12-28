package store

import (
	"context"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Population []string

func (ids Population) Sync(ctx context.Context, pool *pgxpool.Pool, now time.Time, activity bool) error {
	// Skip FOR UPDATE on steady-state reads and polls when no scheduler transition is due.
	var state string
	var last *time.Time
	if err := pool.QueryRow(ctx, "SELECT world_scheduler_state,last_user_active_at FROM app_settings").Scan(&state, &last); err != nil {
		return err
	}
	if activity && state == "active" && last != nil && now.Sub(*last) < time.Minute {
		return nil
	}
	if !activity && (state == "paused_idle" || (state == "awaiting_first_login" && last == nil) || (state == "active" && last != nil && now.Sub(*last) < 14*24*time.Hour)) {
		return nil
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var s world.Scheduler
		if err := tx.QueryRow(ctx, "SELECT world_scheduler_state,last_user_active_at FROM app_settings FOR UPDATE").Scan(&s.State, &last); err != nil {
			return err
		}
		if last != nil {
			s.Last = *last
		}
		isFirst := last == nil
		isAsleep := !isFirst && s.Sync(now, false).State == "paused_idle"
		s.People = make([]world.Tick, len(ids))
		if activity && (isFirst || isAsleep) {
			rows, err := tx.Query(ctx, "SELECT persona_id,status,last_interaction_at FROM persona_world_state WHERE persona_id=ANY($1) FOR UPDATE", []string(ids))
			if err != nil {
				return err
			}
			indexByID := make(map[string]int, len(ids))
			for i, id := range ids {
				indexByID[id] = i
			}
			var pid, status string
			var lastInteraction *time.Time
			if _, err := pgx.ForEachRow(rows, []any{&pid, &status, &lastInteraction}, func() error {
				idx := indexByID[pid]
				s.People[idx].Status = status
				if lastInteraction != nil {
					s.People[idx].LastInteraction = *lastInteraction
				}
				return nil
			}); err != nil {
				return err
			}
		}
		update := s.Sync(now, activity)
		if activity && (isFirst || isAsleep) {
			for i, id := range ids {
				_, err := tx.Exec(ctx, `UPDATE persona_world_state SET
next_tick_at=$2,pending_catchup=$3,lease_generation=lease_generation+1,lease_until=NULL,
status=CASE WHEN status='paused' THEN status ELSE 'ok' END,attempt_count=0,next_attempt_at=NULL,last_error_code=NULL
WHERE persona_id=$1`, id, update.People[i].Next, update.People[i].Catchup)
				if err != nil {
					return err
				}
			}
		}
		if activity {
			last = &update.Last
		}
		_, err := tx.Exec(ctx, "UPDATE app_settings SET world_scheduler_state=$1,last_user_active_at=$2", update.State, last)
		return err
	})
}
