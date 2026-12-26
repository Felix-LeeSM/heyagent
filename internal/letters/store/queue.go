package store

import (
	"context"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
)

// The caller owns the thread row lock.
func Queue(ctx context.Context, tx pgx.Tx, thread int64, s persona.Sheet, at time.Time) error {
	var active bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM reply_jobs WHERE thread_id=$1 AND status NOT IN ('delivered','abandoned'))`, thread).Scan(&active); err != nil || active {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id,original_text,(SELECT count(*) FROM letter_photos WHERE letter_id=l.id) FROM letters l
WHERE thread_id=$1 AND sender='user' AND NOT EXISTS(SELECT FROM reply_job_inputs WHERE letter_id=l.id) ORDER BY seq`, thread)
	if err != nil {
		return err
	}
	var inputs []letters.Input
	var ids []int64
	var input letters.Input
	var id int64
	_, err = pgx.ForEachRow(rows, []any{&id, &input.Text, &input.Photos}, func() error { inputs = append(inputs, input); ids = append(ids, id); return nil })
	if err != nil || len(ids) == 0 {
		return err
	}
	n := letters.Prefix(inputs)
	if n == 0 {
		return letters.ErrOverflow
	}
	loc, err := time.LoadLocation(s.Profile.TimeZone)
	if err != nil {
		return err
	}
	written, err := world.Schedule(at.In(loc), s.Profile.ReplyTempo, s.Profile.ScheduleProfile, int(ids[0]%1001))
	if err != nil {
		return err
	}
	due := world.Delivery(written, at, s.Profile.DistanceKm)
	_, err = tx.Exec(ctx, `WITH added AS (INSERT INTO reply_jobs(thread_id,scheduled_write_at,deliver_at) VALUES($1,$2,$3) RETURNING id)
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) SELECT id,$1,unnest($4::bigint[]) FROM added`, thread, written, due, ids[:n])
	return err
}
