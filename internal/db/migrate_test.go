package db

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func database(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	admin, err := Open(ctx, os.Getenv("HEYAGENT_TEST_DSN"))
	if err != nil {
		t.Fatal("set HEYAGENT_TEST_DSN to a disposable database or run scripts/ci/go.sh")
	}
	t.Cleanup(admin.Close)
	schema := pgx.Identifier{"test_" + rand.Text()}.Sanitize()
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	cfg := admin.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func execute(t *testing.T, p *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := p.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

func reject(t *testing.T, p *pgxpool.Pool, code, sql string) string {
	t.Helper()
	_, err := p.Exec(t.Context(), sql)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != code {
		t.Fatalf("%s: want %s, got %v", sql, code, err)
	}
	return pg.ConstraintName
}

func rejectDuplicate(t *testing.T, p *pgxpool.Pool, index, sql string) {
	t.Helper()
	if got := reject(t, p, "23505", sql); got != index {
		t.Fatalf("want violation of %s, got %s", index, got)
	}
}

func TestMigrate(t *testing.T) {
	p := database(t)
	ctx := t.Context()
	done := make(chan error, 4)
	ready := make(chan struct{}, cap(done))
	start := make(chan struct{})
	for range cap(done) {
		go func() { ready <- struct{}{}; <-start; done <- Migrate(ctx, p) }()
	}
	for range cap(done) {
		<-ready
	}
	close(start)
	for range cap(done) {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	execute(t, p, "INSERT INTO users(id) VALUES(1)")
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	reject(t, p, "23505", "INSERT INTO users(id) VALUES(1)")
	execute(t, p, "UPDATE schema_migrations SET checksum='broken'")
	if Migrate(ctx, p) == nil {
		t.Fatal("accepted modified history")
	}
}

func TestForwardUpgrade(t *testing.T) {
	p := database(t)
	ctx := t.Context()
	first, err := migrations.ReadFile("001_accounts.sql")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"001_accounts.sql": {Data: first}}
	if err := apply(ctx, p, files); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "INSERT INTO users(id) VALUES(9)")
	files["002_failure.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE partial(id int); SELECT 1/0")}
	if apply(ctx, p, files) == nil {
		t.Fatal("accepted invalid migration")
	}
	reject(t, p, "42P01", "SELECT * FROM partial")
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "INSERT INTO threads(user_id,persona_id) VALUES(9,'a')")
}

func TestOwnership(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1),(2);
 INSERT INTO threads(id,user_id,persona_id) VALUES(10,1,'a'),(20,2,'a'),(30,1,'b');
 INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(5,10,now(),now());
 INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,reply_job_id) VALUES
 (1,10,1,'user','[["x"]]','x',now(),null),(2,20,1,'user','[["x"]]','x',now(),null),
 (3,10,2,'persona','[["x"]]','x',now(),5),(4,10,3,'user','[["x"]]','x',now(),null);
 INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(5,10,1),(5,10,4);
 INSERT INTO letter_notes(id,thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(8,10,1,'correction',1,1,'x','y','z',now());
 INSERT INTO saved_notes(user_id,thread_id,letter_note_id) VALUES(1,10,8)`)
	reject(t, p, "23502", "INSERT INTO reply_job_inputs(thread_id,letter_id) VALUES(20,2)")
	for _, sql := range []string{
		"INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(5,10,2)",
		"INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) VALUES(5,10,3)",
		"UPDATE saved_notes SET user_id=2",
		"UPDATE saved_notes SET thread_id=30",
		"UPDATE letters SET thread_id=30 WHERE id=3",
		"INSERT INTO notifications(user_id,thread_id,kind) VALUES(2,10,'reply')",
	} {
		reject(t, p, "23503", sql)
	}
	execute(t, p, `INSERT INTO relationship_facts(user_id,persona_id,thread_id,fact_key,value,source_letter_seq,source_letter_id)
 VALUES(1,'a',10,'k','v',3,4)`)
	reject(t, p, "23514", "UPDATE relationship_facts SET source_letter_seq=1,source_letter_id=1")
	for _, change := range []string{"user_id=2", "persona_id='b'", "source_letter_id=2", "source_letter_id=3,source_letter_seq=4"} {
		reject(t, p, "23503", "UPDATE relationship_facts SET "+change)
	}
	const photo = "INSERT INTO letter_photos(letter_id,source,catalog_photo_id,object_key,width,height) VALUES "
	reject(t, p, "23514", photo+"(1,'user_upload','cat','u',1,1)")
	reject(t, p, "23514", photo+"(3,'persona_catalog',null,'c',1,1)")
	reject(t, p, "23503", photo+"(1,'persona_catalog','cat','c',1,1)")
	execute(t, p, photo+"(1,'user_upload',null,'u',1,1),(3,'persona_catalog','cat','c',1,1)")
	reject(t, p, "22P02", "SELECT * FROM letter_photos WHERE id='cat'")
	const job = "INSERT INTO reply_jobs(thread_id,scheduled_write_at,deliver_at) VALUES(10,now(),now())"
	for _, status := range []string{"queued", "generating", "scheduled", "budget_hold", "failed_hold"} {
		if _, err := p.Exec(t.Context(), "UPDATE reply_jobs SET status=$1 WHERE id=5", status); err != nil {
			t.Fatal(err)
		}
		rejectDuplicate(t, p, "unfinished_reply", "INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(6,10,now(),now())")
	}
	execute(t, p, "UPDATE reply_jobs SET status='delivered';"+job+";UPDATE reply_jobs SET status='abandoned';"+job)
	reject(t, p, "23505", "INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) SELECT id,thread_id,1 FROM reply_jobs WHERE status='queued'")
	reject(t, p, "23514", "UPDATE letters SET reply_job_id=(SELECT id FROM reply_jobs WHERE status='queued') WHERE id=1")
}

func TestWorld(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now()),('b',current_date,now());
 INSERT INTO persona_schedules(id,persona_id,work_id,scheduled_at) VALUES(1,'a','film',now())`)
	rejectDuplicate(t, p, "open_schedule", "INSERT INTO persona_schedules(id,persona_id,work_id,scheduled_at) VALUES(2,'a','film',now())")
	const event = "INSERT INTO persona_events(persona_id,work_id,kind,schedule_id,occurred_at) VALUES "
	reject(t, p, "23503", event+"('b','film','watched',1,now())")
	execute(t, p, event+"('a','film','watched',1,now())")
	reject(t, p, "23505", event+"('a','film','watched',null,now())")
	reject(t, p, "23505", event+"('a','film','recommended',1,now())")
	execute(t, p, event+"('b','film','watched',null,now())")
}

func TestBudgetAndCredentials(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1),(2);
 INSERT INTO threads(id,user_id,persona_id) VALUES(10,1,'a');
 INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(5,10,now(),now());
 INSERT INTO recovery_codes(user_id,code_hash,expires_at) VALUES(1,repeat('x',32)::bytea,now()+interval '1 day');
 INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('reply','user_letter_reply','a',1,10,5,1,'test','flex',10),
 ('world_tick','world_tick_regular','a',null,null,1,1,'test','flex',20)`)
	reject(t, p, "23514", "UPDATE recovery_codes SET code_hash='short'")
	reject(t, p, "23514", "UPDATE recovery_codes SET used_by=2,used_at=now()")
	reject(t, p, "23503", "UPDATE ai_budget_ledger SET involved_user_id=2 WHERE purpose='reply'")
	reject(t, p, "23514", "UPDATE ai_budget_ledger SET involved_user_id=1 WHERE purpose='world_tick'")
	reject(t, p, "23514", "UPDATE ai_budget_ledger SET reserved_micros=-1")
	reject(t, p, "23514", "UPDATE ai_budget_ledger SET status='settled'")
	var paused bool
	if err := p.QueryRow(t.Context(), "SELECT ai_calls_paused AND monthly_limit_micros=0 AND world_scheduler_state='awaiting_first_login' FROM app_settings").Scan(&paused); err != nil || !paused {
		t.Fatal("unsafe initial settings", err)
	}
}

func TestPersonaOverridesMigration(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('haruka',current_date,now());
 INSERT INTO persona_overrides(persona_id,patch) VALUES('haruka','{"quote":"override"}'::jsonb)`)
	var quote string
	if err := p.QueryRow(t.Context(), `SELECT patch->>'quote' FROM persona_overrides WHERE persona_id='haruka'`).Scan(&quote); err != nil || quote != "override" {
		t.Fatalf("unexpected override row: quote=%q err=%v", quote, err)
	}
	execute(t, p, `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('admin_dry_run','admin_dry_run','haruka',null,null,0,1,'test','flex',10)`)
	reject(t, p, "23514", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('invalid_purpose','admin_dry_run','haruka',null,null,0,1,'test','flex',10)`)
	reject(t, p, "23514", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('admin_dry_run','invalid_reason','haruka',null,null,0,1,'test','flex',10)`)
	reject(t, p, "23514", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros,input_tokens,cached_tokens)
 VALUES ('admin_dry_run','admin_dry_run','haruka',null,null,0,1,'test','flex',10,10,11)`)
	execute(t, p, `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros,input_tokens,cached_tokens)
 VALUES ('admin_dry_run','admin_dry_run','haruka',null,null,0,1,'test','flex',10,100,80)`)
}

func TestWorksCatalogMigration(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO works_catalog(work_id,title,category,summary,event_period,source)
 VALUES('film_past_lives','Past Lives','film','Two friends reunite.','','tmdb')`)
	reject(t, p, "23514", `INSERT INTO works_catalog(work_id,title,category,source) VALUES('x','   ','film','seed')`)
	reject(t, p, "23514", `INSERT INTO works_catalog(work_id,title,category,source) VALUES('y','Title','podcast','seed')`)
	reject(t, p, "23514", `INSERT INTO works_catalog(work_id,title,category,source) VALUES('z','Title','film','unknown')`)
}

func TestVocabNotesMigration(t *testing.T) {
	p := database(t)
	if err := Migrate(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1),(2);
 INSERT INTO threads(id,user_id,persona_id) VALUES(10,1,'a'),(20,2,'a');
 INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(5,10,now(),now());
 INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,reply_job_id) VALUES
 (1,10,1,'user','[["hello world"]]','hello world',now(),null),
 (3,10,2,'persona','[["nice day"]]','nice day',now(),5),
 (2,20,1,'user','[["other"]]','other',now(),null);
 INSERT INTO letter_notes(id,thread_id,letter_id,owner_user_id,language,kind,paragraph_index,sentence_index,original_text,example_sentence,suggestion,explanation,visible_at) VALUES
 (10,10,1,1,'en','vocab',1,1,'hello','Hello there.','','',now()),
 (11,10,3,1,'en','vocab',1,1,'nice','','','',now()),
 (12,null,null,1,'ja','vocab',null,null,'木漏れ日','木漏れ日がきれいですね。','나뭇잎 사이로 비치는 햇살','자연스러운 표현',now());
 INSERT INTO saved_notes(user_id,thread_id,letter_note_id) VALUES(1,10,10),(1,null,12)`)
	reject(t, p, "23503", `INSERT INTO letter_notes(thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(10,3,'correction',1,1,'nice','x','y',now())`)
	reject(t, p, "23503", `INSERT INTO letter_notes(thread_id,letter_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(10,1,'nuance',1,1,'hello','x','y',now())`)
	reject(t, p, "23503", `INSERT INTO letter_notes(thread_id,letter_id,owner_user_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(10,2,1,'vocab',1,1,'other','','',now())`)
	reject(t, p, "23514", `INSERT INTO letter_notes(thread_id,letter_id,owner_user_id,language,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(null,null,1,'ko','vocab',null,null,'안녕','','',now())`)
	rejectDuplicate(t, p, "letter_notes_vocab_unique", `INSERT INTO letter_notes(thread_id,letter_id,owner_user_id,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(10,1,1,'vocab',1,1,'hello','','',now())`)
	rejectDuplicate(t, p, "letter_notes_standalone_vocab_unique", `INSERT INTO letter_notes(thread_id,letter_id,owner_user_id,language,kind,paragraph_index,sentence_index,original_text,suggestion,explanation,visible_at)
 VALUES(null,null,1,'ja','vocab',null,null,'木漏れ日','','',now())`)
	execute(t, p, `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('note_explain','note_explain','a',1,10,10,1,'test','flex',15),
 ('note_explain','note_explain',null,1,null,12,1,'test','flex',15)`)
	reject(t, p, "23514", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('note_explain','note_explain','a',1,null,12,1,'test','flex',15)`)
	reject(t, p, "23503", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('note_explain','note_explain','a',2,10,10,1,'test','flex',15)`)
	reject(t, p, "23503", `INSERT INTO ai_budget_ledger(purpose,trigger_reason,persona_id,involved_user_id,thread_id,ref_id,attempt_no,model,tier,reserved_micros)
 VALUES ('reply','user_letter_reply','a',1,10,999,1,'test','flex',15)`)
}
