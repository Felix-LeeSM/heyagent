package store

import (
	"errors"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/jackc/pgx/v5"
)

func TestDelivery(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	exec := func(sql string) {
		t.Helper()
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users(id) VALUES(1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(1,now());
INSERT INTO reply_jobs(thread_id,status,scheduled_write_at,actual_written_at,deliver_at,draft_payload) VALUES(1,'scheduled',now(),now(),now()+interval '1 hour',
'{"Candidates":[{"category":"music","title":"Cloud","city":"private"},{"category":"book","title":"a@example.org"}],"Body":[["Hello."]],"Photo":"one","Correction":{"target_letter_id":"1","paragraph_index":1,"sentence_index":1,"suggestion":"hello","explanation":"hello"},"Memory":{"Facts":[{"key":"cat","value":"a","source_letter_id":"1"}],"Stage":1}}');
INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at) SELECT 1,i,'user','[["Hi."]]','Hi.',now() FROM generate_series(1,3)i;
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(1,1,1);`)
	var at time.Time
	if err := p.QueryRow(ctx, "SELECT now()").Scan(&at); err != nil {
		t.Fatal(err)
	}
	w := Worker{}
	w.World.Pool = p
	w.World.Clock = func() time.Time { return at }
	w.World.Roster = make([]persona.Sheet, 2)
	w.World.Roster[0] = persona.Sheet{PersonaID: "a", Profile: persona.Profile{TimeZone: "Asia/Tokyo", ReplyTempo: "hours_to_day", ScheduleProfile: "weekday_office"}}
	if err := w.Deliver(ctx, nil); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	exec("UPDATE reply_jobs SET deliver_at=now()")
	if err := w.Deliver(ctx, nil); !errors.Is(err, ErrLost) {
		t.Fatal(err)
	}
	assert := func(sql string) {
		t.Helper()
		var ok bool
		if err := p.QueryRow(ctx, sql).Scan(&ok); err != nil || !ok {
			t.Fatal(sql, err)
		}
	}
	assert("SELECT count(*)=3 AND NOT EXISTS(SELECT FROM relationship_facts) AND NOT EXISTS(SELECT FROM notifications) FROM letters")
	exec(`INSERT INTO users(id) VALUES(2);
INSERT INTO threads(id,user_id,persona_id) VALUES(2,2,'b');
INSERT INTO relationship_state(thread_id,first_letter_at) VALUES(2,now());
INSERT INTO reply_jobs(thread_id,status,scheduled_write_at,actual_written_at,deliver_at,draft_payload) VALUES(2,'scheduled',now(),now(),now(),'{"Body":[["Hi."]],"Photo":"one"}')`)
	w.World.Roster[1] = w.World.Roster[0]
	w.World.Roster[1].PersonaID = "b"
	assets := map[string]map[string]Asset{"b": {"one": {"other", "thumb_b", 1, 1}}}
	if err := w.Deliver(ctx, assets); err != nil {
		t.Fatal("blocked unrelated delivery", err)
	}
	assert("SELECT status='delivered' FROM reply_jobs WHERE thread_id=2")
	assert("SELECT next_attempt_at>now() AND status='scheduled' FROM reply_jobs WHERE thread_id=1")
	exec("UPDATE reply_jobs SET next_attempt_at=now() WHERE thread_id=1")
	assets["a"] = map[string]Asset{"one": {"full", "thumb", 1, 1}}
	ready := make(chan struct{}, 4)
	start := make(chan struct{})
	done := make(chan error, 4)
	for range 4 {
		go func() {
			ready <- struct{}{}
			<-start
			done <- w.Deliver(ctx, assets)
		}()
	}
	for range 4 {
		<-ready
	}
	close(start)
	count := 0
	for range 4 {
		if err := <-done; err == nil {
			count++
		} else if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal(err)
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	assert(`SELECT search_candidates='[{"title":"Cloud","category":"music"}]'::jsonb FROM letters WHERE reply_job_id=1`)
	assert("SELECT count(*)=1 FROM notifications WHERE user_id=1")
	assert("SELECT count(*)=2 AND bool_and(f.object_key=CASE WHEN l.thread_id=1 THEN 'full' ELSE 'other' END) FROM letter_photos f JOIN letters l ON l.id=f.letter_id")
	assert("SELECT count(*)=1 AND max(original_text)='Hi.' FROM letter_notes")
	assert("SELECT count(*)=1 AND max(source_letter_seq)=1 FROM relationship_facts")
	assert("SELECT count(*)=2 FROM reply_job_inputs i JOIN reply_jobs j ON j.id=i.job_id WHERE j.status='queued' AND i.letter_id IN (2,3)")
}
