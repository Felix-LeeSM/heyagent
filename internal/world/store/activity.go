package store

import (
	"context"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Population [16]string

func (ids Population) Sync(ctx context.Context, pool *pgxpool.Pool, now time.Time, activity bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var last *time.Time
		var s world.Scheduler
		if err := tx.QueryRow(ctx, "SELECT world_scheduler_state,last_user_active_at FROM app_settings FOR UPDATE").Scan(&s.State, &last); err != nil {
			return err
		}
		if last != nil {
			s.Last = *last
		}
		update := s.Sync(now, activity)
		if activity && (last == nil || s.Sync(now, false).State == "paused_idle") {
			for i, id := range ids {
				_, err := tx.Exec(ctx, `UPDATE persona_world_state SET next_tick_at=$2,pending_catchup=$3,lease_generation=lease_generation+1,lease_until=NULL,
status=CASE WHEN status='paused' THEN status ELSE 'ok' END,attempt_count=0,next_attempt_at=NULL,last_error_code=NULL WHERE persona_id=$1`, id, update.People[i].Next, update.People[i].Catchup)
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
