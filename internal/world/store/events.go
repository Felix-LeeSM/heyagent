package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Catalog map[string]string

func lock(ctx context.Context, tx pgx.Tx, id string) error {
	var version int64
	return tx.QueryRow(ctx, "SELECT version FROM persona_world_state WHERE persona_id=$1 FOR UPDATE", id).Scan(&version)
}

func (c Catalog) Recommend(ctx context.Context, tx pgx.Tx, id string, works []string, written time.Time) error {
	if err := lock(ctx, tx, id); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, work := range works {
		if c[work] == "" || seen[work] {
			continue
		}
		seen[work] = true
		tag, err := tx.Exec(ctx, `WITH slots AS (
 SELECT count(*) AS pending,greatest($3::timestamptz,max(scheduled_at)) AS last FROM persona_schedules WHERE persona_id=$1 AND status='scheduled'
), added AS (
 INSERT INTO persona_events(persona_id,occurred_at,kind,work_id,prompted_by_recommendation)
 SELECT $1,$3,'recommended',$2,true FROM slots WHERE pending<3 AND NOT EXISTS(SELECT FROM persona_events WHERE persona_id=$1 AND work_id=$2) AND NOT EXISTS(SELECT FROM persona_schedules WHERE persona_id=$1 AND work_id=$2 AND status='scheduled')
 RETURNING work_id)
 INSERT INTO persona_schedules(persona_id,work_id,scheduled_at)
 SELECT $1,work_id,last+interval '24 hours' FROM added,slots`, id, work, written)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if err = bump(ctx, tx, id); err != nil {
				return err
			}
		}
		if len(seen) == 2 {
			break
		}
	}
	return nil
}

func Settle(ctx context.Context, tx pgx.Tx, id string, at time.Time) error {
	if err := lock(ctx, tx, id); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `WITH done AS (
UPDATE persona_schedules SET status='completed' WHERE persona_id=$1 AND scheduled_at<=$2 AND status='scheduled' RETURNING *)
INSERT INTO persona_events(persona_id,schedule_id,occurred_at,kind,work_id,reaction_id,prompted_by_recommendation)
SELECT persona_id,id,scheduled_at,'watched',work_id,'reflective',true FROM done ON CONFLICT DO NOTHING`, id, at)
	if err == nil && tag.RowsAffected() > 0 {
		return bump(ctx, tx, id)
	}
	return err
}

func bump(ctx context.Context, tx pgx.Tx, id string) error {
	_, err := tx.Exec(ctx, "UPDATE persona_world_state SET version=version+1 WHERE persona_id=$1", id)
	return err
}

type Event struct {
	Work, Kind, Reaction string
	Recommended          bool
}

func Snapshot(ctx context.Context, tx pgx.Tx, id string, at time.Time) ([]Event, error) {
	if err := Settle(ctx, tx, id, at); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT work_id,kind,coalesce(review,reaction_id,''),prompted_by_recommendation FROM persona_events WHERE persona_id=$1 AND occurred_at<=$2 ORDER BY occurred_at DESC,event_id DESC`, id, at)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
}
