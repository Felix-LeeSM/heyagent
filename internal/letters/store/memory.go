package store

import (
	"context"

	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/jackc/pgx/v5"
)

func (j Job) apply(ctx context.Context, tx pgx.Tx, r letters.Reply) error {
	m := r.Memory
	_, err := tx.Exec(ctx, `UPDATE relationship_state SET delivered_reply_count=delivered_reply_count+1,tone_stage=greatest(tone_stage,$2),
sent_photo_ids=CASE WHEN $3::text='' THEN sent_photo_ids ELSE array_append(sent_photo_ids,$3) END WHERE thread_id=$1`, j.Thread, m.Stage, r.Photo)
	if err != nil {
		return err
	}
	for _, f := range m.Facts {
		_, err = tx.Exec(ctx, `INSERT INTO relationship_facts(user_id,persona_id,thread_id,fact_key,value,source_letter_seq,source_letter_id,last_referenced_at)
SELECT $1,$2,l.thread_id,$3,$4,l.seq,l.id,now() FROM letters l JOIN reply_job_inputs i ON i.letter_id=l.id
WHERE i.job_id=$5 AND l.id::text=$6 AND l.thread_id=$7
ON CONFLICT(user_id,persona_id,fact_key) DO UPDATE SET value=excluded.value,source_letter_seq=excluded.source_letter_seq,
source_letter_id=excluded.source_letter_id,status='active',last_referenced_at=now() WHERE excluded.source_letter_seq>=relationship_facts.source_letter_seq`, j.User, j.Persona, f.Key, f.Value, j.ID, f.Source, j.Thread)
		if err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, "UPDATE relationship_facts SET status='archived' WHERE thread_id=$1 AND fact_key=ANY($2)", j.Thread, m.Archive); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE relationship_open_loops SET status='resolved' WHERE thread_id=$1 AND id::text=ANY($2)", j.Thread, m.Resolve); err != nil {
		return err
	}
	for _, l := range m.Loops {
		_, err = tx.Exec(ctx, `INSERT INTO relationship_open_loops(thread_id,summary,due_hint,related_work_id,source_letter_id,source_sender)
SELECT thread_id,$1,$2,nullif($3,''),letter_id,'user' FROM reply_job_inputs WHERE job_id=$4 AND letter_id::text=$5 AND thread_id=$6`, l.Summary, l.Due, l.Work, j.ID, l.Source, j.Thread)
		if err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, "UPDATE relationship_shared_moments SET cooldown_until_reply_seq=$3 WHERE thread_id=$1 AND id::text=ANY($2)", j.Thread, m.Used, m.CooldownUntil); err != nil {
		return err
	}
	for _, v := range m.Moments {
		_, err = tx.Exec(ctx, `INSERT INTO relationship_shared_moments(thread_id,summary) SELECT $1,$2 WHERE (SELECT count(*) FROM relationship_shared_moments WHERE thread_id=$1)<10`, j.Thread, v.Summary)
		if err != nil {
			return err
		}
	}
	return nil
}
