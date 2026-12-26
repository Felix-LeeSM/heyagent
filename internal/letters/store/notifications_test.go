package store

import (
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
)

func TestDelayPerJob(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a')`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{1, 1, 2} {
		if _, err := p.Exec(ctx, `INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at,lease_until)
VALUES($1,1,'generating',now(),now(),now()+interval '3 minutes')
ON CONFLICT(id) DO UPDATE SET status='generating',lease_until=excluded.lease_until`, id); err != nil {
			t.Fatal(err)
		}
		j := Job{ID: id, Thread: 1, User: 1}
		if err := j.Fail(ctx, p, letters.ErrOverflow); err != nil {
			t.Fatal(err)
		}
		var count int64
		if err := p.QueryRow(ctx, "SELECT count(*) FROM notifications WHERE kind='delayed' AND read_at IS NULL").Scan(&count); err != nil || count != id {
			t.Fatal("unread delays", count, err)
		}
		if _, err := p.Exec(ctx, "UPDATE reply_jobs SET status='delivered' WHERE id=$1", id); err != nil {
			t.Fatal(err)
		}
	}
}
