package store

import (
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/jackc/pgx/v5"
)

func TestConcurrentEvents(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	c := Catalog{"1": "one", "2": "two", "3": "three", "4": "four"}
	done := make(chan error, 4)
	for _, works := range [][]string{{"1", "1", "2", "3"}, {"3", "4"}, {"1", "unknown"}, {"4"}} {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return c.Recommend(ctx, tx, "a", works, at) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	for range 4 {
		go func() {
			done <- pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return Settle(ctx, tx, "a", at.Add(96*time.Hour)) })
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		for days, want := range []int{3, 4, 5, 6, 6} {
			events, err := Snapshot(ctx, tx, "a", at.Add(time.Duration(days)*24*time.Hour))
			if err != nil {
				return err
			}
			if len(events) != want {
				t.Errorf("day %d got %d", days, len(events))
			}
			for _, e := range events {
				if c[e.Work] == "" {
					t.Error("noncatalog event")
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestActivityAndFence(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	at := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	if _, err := p.Exec(ctx, "INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now())"); err != nil {
		t.Fatal(err)
	}
	ids := Population{"a"}
	w := Worker{Pool: p, Clock: func() time.Time { return at }}
	w.Roster[0].PersonaID = "a"
	w.Roster[0].Profile.TimeZone = "Asia/Tokyo"
	if _, err := w.prepare(ctx, 0, "manual", at); err == nil {
		t.Fatal("before login")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	at = at.Add(336 * time.Hour)
	if _, err := w.prepare(ctx, 0, "manual", at); err == nil {
		t.Fatal("idle")
	}
	if err := ids.Sync(ctx, p, at, true); err != nil {
		t.Fatal(err)
	}
	r, err := w.prepare(ctx, 0, "catchup", at)
	if err != nil || !r.Catchup {
		t.Fatal(err)
	}
	if _, err = p.Exec(ctx, "UPDATE persona_world_state SET lease_generation=$1,lease_until=$2", r.Generation, at.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	save := func() error {
		return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return r.finish(ctx, tx, 0, at, scene{"a", "b", "c", "d", "e", "f"}, "") })
	}
	if err = save(); err != nil {
		t.Fatal(err)
	}
	if err = save(); err == nil {
		t.Fatal("duplicate finish")
	}
	if _, err = w.prepare(ctx, 0, "catchup", at); err == nil {
		t.Fatal("duplicate catchup")
	}
}
