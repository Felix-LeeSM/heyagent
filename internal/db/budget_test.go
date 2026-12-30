package db

import (
	"context"
	"errors"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/budget"
	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/jackc/pgx/v5"
)

func TestReservations(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `UPDATE app_settings SET ai_calls_paused=false,monthly_limit_micros=3524,allowed_models='{a}';
 INSERT INTO users(id) VALUES(1);
 INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
 INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(1,1,'budget_hold',now(),now())`)
	l := store.Ledger{Pool: p, Rates: budget.Rates{"a": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}}
	world := store.Call{World: true, Model: "a", Ref: 1, Persona: "a", Attempt: 1, Reason: "world_tick_manual"}
	type result struct {
		id  string
		err error
	}
	done := make(chan result, 4)
	start := make(chan struct{})
	for i := range cap(done) {
		go func() {
			<-start
			call := world
			call.Ref = int64(i + 1)
			id, err := l.Reserve(ctx, call)
			done <- result{id, err}
		}()
	}
	close(start)
	var winner string
	for range cap(done) {
		r := <-done
		if errors.Is(r.err, budget.ErrLimit) {
			continue
		}
		if r.err != nil || winner != "" {
			t.Fatal("reservation", r.err)
		}
		winner = r.id
	}
	if winner == "" {
		t.Fatal("no winner")
	}
	if err := l.Settle(ctx, winner, nil, ""); err != nil {
		t.Fatal(err)
	}
	if l.ReleaseUnsent(ctx, winner) == nil {
		t.Fatal("double accounting")
	}
	var ok bool
	if err := p.QueryRow(ctx, "SELECT settled_micros=490 AND involved_user_id IS NULL AND trigger_reason='world_tick_manual' FROM ai_budget_ledger").Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
	execute(t, p, "UPDATE app_settings SET monthly_limit_micros=3115")
	if err := l.Resume(ctx, func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) { return "a", 2, nil })
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, "SELECT status='queued' FROM reply_jobs").Scan(&ok); err != nil || !ok {
		t.Fatal("hold", err)
	}
	reply := store.Call{Model: "a", Ref: 1, Thread: 1, User: 1, Persona: "a", Photos: 2, Reason: "user_letter_reply", Attempt: 1}
	id, err := l.Reserve(ctx, reply)
	if err != nil {
		t.Fatal(err)
	}
	if err = l.ReleaseUnsent(ctx, id); err != nil {
		t.Fatal(err)
	}
	execute(t, p, "UPDATE app_settings SET ai_calls_paused=true")
	if _, err = l.Reserve(ctx, reply); !errors.Is(err, budget.ErrLimit) {
		t.Fatal(err)
	}
}

func TestMeasuredRecovery(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,status,scheduled_write_at,deliver_at) VALUES(1,1,'budget_hold',now(),now())`)
	l := store.Ledger{Pool: p, Rates: budget.Rates{"a": {Input: 1000000, Output: 2000000, Thinking: 3000000, Cap: 100}}, Reevaluate: func(ctx context.Context, tx pgx.Tx, rates budget.Rates, free int64) error {
		return mail.ResumeBudgetHolds(ctx, tx, rates, free, func(context.Context, pgx.Tx, int64) (string, int, error) {
			w, err := letters.Fit(letters.Window{Letters: 2}, false, func(w letters.Window) int { return w.Letters * 11000 })
			return "a", 2 * w.Letters, err
		})
	}}
	assert := func(query string) {
		t.Helper()
		var ok bool
		if err := p.QueryRow(ctx, query).Scan(&ok); err != nil || !ok {
			t.Fatal(query, err)
		}
	}
	const ready = "SELECT status='queued' FROM reply_jobs"
	const hold = "UPDATE reply_jobs SET status='budget_hold'"
	if err := l.Configure(ctx, 28492, []string{"a"}, false); err != nil {
		t.Fatal(err)
	}
	assert(ready)
	call := store.Call{Model: "a", Ref: 1, Thread: 1, User: 1, Persona: "a", Photos: 2, Reason: "user_letter_reply", Attempt: 1}
	reserve := func() string {
		t.Helper()
		id, err := l.Reserve(ctx, call)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := reserve()
	execute(t, p, hold)
	if err := l.ReleaseUnsent(ctx, id); err != nil {
		t.Fatal(err)
	}
	assert(ready)
	id = reserve()
	execute(t, p, hold)
	if err := l.Configure(ctx, 28515, []string{"a"}, false); err != nil {
		t.Fatal(err)
	}
	assert("SELECT status='budget_hold' FROM reply_jobs")
	if err := l.Settle(ctx, id, &budget.Usage{Input: 10, Output: 2, Thinking: 3}, ""); err != nil {
		t.Fatal(err)
	}
	assert("SELECT settled_micros=23 AND input_tokens=10 AND output_tokens=2 AND thinking_tokens=3 FROM ai_budget_ledger WHERE status='settled'")
	assert(ready)
	if err := l.Settle(ctx, reserve(), &budget.Usage{Input: 28493}, ""); err != nil {
		t.Fatal(err)
	}
	assert("SELECT ai_calls_paused FROM app_settings")
	assert("SELECT max(settled_micros)=28493 FROM ai_budget_ledger")
	execute(t, p, "UPDATE app_settings SET monthly_limit_micros=999999")
	if _, err := l.Reserve(ctx, call); !errors.Is(err, budget.ErrLimit) {
		t.Fatal(err)
	}
}

func TestLocalReservations(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at) VALUES(1,1,now(),now())`)
	l := store.Ledger{Pool: p}
	sentinel := errors.New("claim failed")
	worldCall := store.Call{World: true, Model: "qwen35-9b", Ref: 1, Persona: "a", Attempt: 1, Reason: "world_tick_regular"}
	if _, err := l.ReserveLocalWith(ctx, worldCall, func(pgx.Tx) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("expected claim error, got %v", err)
	}
	var count int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM ai_budget_ledger").Scan(&count); err != nil || count != 0 {
		t.Fatalf("expected 0 rows after claim failure, got %d (%v)", count, err)
	}

	idWithUsage, err := l.ReserveLocalWith(ctx, worldCall, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Settle(ctx, idWithUsage, &budget.Usage{Input: 100, Output: 25}, ""); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err := p.QueryRow(ctx, `SELECT tier='local' AND status='settled' AND reserved_micros=0 AND settled_micros=0
		AND input_tokens=100 AND output_tokens=25 AND thinking_tokens=0 AND error_code IS NULL
		FROM ai_budget_ledger WHERE call_id=$1`, idWithUsage).Scan(&ok); err != nil || !ok {
		t.Fatalf("unexpected local settled row with usage: %v %v", ok, err)
	}

	replyCall := store.Call{Model: "qwen35-9b", Ref: 1, Thread: 1, User: 1, Persona: "a", Reason: "user_letter_reply", Attempt: 1}
	idNoUsage, err := l.ReserveLocalWith(ctx, replyCall, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Settle(ctx, idNoUsage, nil, ""); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, `SELECT tier='local' AND status='settled' AND reserved_micros=0 AND settled_micros=0
		AND input_tokens IS NULL AND output_tokens IS NULL AND thinking_tokens IS NULL AND attempt_no=1
		FROM ai_budget_ledger WHERE call_id=$1`, idNoUsage).Scan(&ok); err != nil || !ok {
		t.Fatalf("unexpected local settled row without usage: %v %v", ok, err)
	}

	idFailed, err := l.ReserveLocalWith(ctx, replyCall, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Settle(ctx, idFailed, nil, string(budget.ErrCodeTimeout)); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, `SELECT tier='local' AND status='failed' AND reserved_micros=0 AND settled_micros IS NULL
		AND error_code='E_TIMEOUT' AND trigger_reason='user_letter_reply_retry' AND attempt_no=2
		FROM ai_budget_ledger WHERE call_id=$1`, idFailed).Scan(&ok); err != nil || !ok {
		t.Fatalf("unexpected local failed row: %v %v", ok, err)
	}
}

func TestNoteExplainReservations(t *testing.T) {
	ctx := t.Context()
	p := database(t)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	execute(t, p, `INSERT INTO users(id) VALUES(1); INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
UPDATE app_settings SET ai_calls_paused=true,monthly_limit_micros=1000,allowed_models='{main}'`)
	// lite is absent from allowed_models; max cost = (6196*100000+999999)/1000000 = 620.
	l := store.Ledger{Pool: p, Rates: budget.Rates{"main": {Input: 1000000, Output: 2000000, Thinking: 2000000, Cap: 200}, "lite": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}}
	standalone := store.Call{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, Attempt: 1}
	linked := store.Call{Reason: "note_explain", Model: "lite", User: 1, Thread: 1, Persona: "a", Ref: 11, Attempt: 1}
	assertLimit := func(label string, fn func() (string, error)) {
		t.Helper()
		if _, err := fn(); !errors.Is(err, budget.ErrLimit) {
			t.Fatalf("%s: want ErrLimit, got %v", label, err)
		}
	}
	assertLimit("paused", func() (string, error) { return l.Reserve(ctx, standalone) })
	execute(t, p, `UPDATE app_settings SET ai_calls_paused=false,monthly_limit_micros=0`)
	assertLimit("zero limit", func() (string, error) { return l.Reserve(ctx, standalone) })
	execute(t, p, `UPDATE app_settings SET monthly_limit_micros=619`)
	assertLimit("insufficient", func() (string, error) { return l.Reserve(ctx, standalone) })
	execute(t, p, `UPDATE app_settings SET monthly_limit_micros=1240`)
	assertLimit("missing rate", func() (string, error) {
		return l.Reserve(ctx, store.Call{Reason: "note_explain", Model: "x", User: 1, Ref: 10})
	})
	for _, bad := range []store.Call{
		{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, World: true},
		{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, Photos: 1},
		{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, ExtraInput: 1},
		{Reason: "note_explain", Model: "lite", User: 0, Ref: 10},
		{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, Persona: "a"},
		{Reason: "note_explain", Model: "lite", User: 1, Ref: 10, Thread: 1},
	} {
		assertLimit("reserve bad shape", func() (string, error) { return l.Reserve(ctx, bad) })
		assertLimit("local bad shape", func() (string, error) { return l.ReserveLocalWith(ctx, bad, nil) })
	}
	id, err := l.Reserve(ctx, standalone)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Settle(ctx, id, &budget.Usage{Input: 100, Output: 50}, ""); err != nil {
		t.Fatal(err)
	}
	linkedID, err := l.Reserve(ctx, linked)
	if err != nil {
		t.Fatal(err)
	}
	localID, err := l.ReserveLocalWith(ctx, standalone, nil)
	if err != nil {
		t.Fatal(err)
	}
	var ok bool
	for _, q := range []struct{ id, sql string }{
		{id, `SELECT purpose='note_explain' AND trigger_reason='note_explain' AND model='lite' AND thread_id IS NULL AND persona_id IS NULL AND reserved_micros=620 AND settled_micros=15 FROM ai_budget_ledger WHERE call_id=$1`},
		{linkedID, `SELECT purpose='note_explain' AND thread_id=1 AND persona_id='a' AND reserved_micros=620 FROM ai_budget_ledger WHERE call_id=$1`},
		{localID, `SELECT tier='local' AND purpose='note_explain' AND thread_id IS NULL AND persona_id IS NULL FROM ai_budget_ledger WHERE call_id=$1`},
	} {
		if err := p.QueryRow(ctx, q.sql, q.id).Scan(&ok); err != nil || !ok {
			t.Fatalf("unexpected row for %s: ok=%v err=%v", q.id, ok, err)
		}
	}
}
