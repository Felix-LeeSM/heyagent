package world

import (
	"testing"
	"time"
)

func TestWake(t *testing.T) {
	t.Parallel()
	start := time.Unix(0, 0).UTC()
	now := start.Add(180 * time.Hour)
	people := make([]Tick, 16)
	for i := range people {
		people[i].LastInteraction = now.Add(-time.Hour)
	}
	s := Scheduler{People: people}
	if s.Sync(now, false).State != "awaiting_first_login" {
		t.Fatal("uninitialized")
	}
	s = s.Sync(now, true)
	for i, p := range s.People {
		want := start.Add(time.Duration(i)*315*time.Minute + 168*time.Hour)
		if i < 3 {
			want = want.Add(84 * time.Hour)
		}
		if p.Next != want || p.Catchup {
			t.Fatal(i, p)
		}
	}
	wake := now.Add(336 * time.Hour)
	s.People[0].LastInteraction = wake.Add(-time.Hour)
	s.People[1] = Tick{Status: "paused", LastInteraction: wake.Add(-time.Hour)}
	s.People[2] = Tick{Status: "retrying", Attempts: 3, Lease: now.Add(500 * time.Hour), Generation: 7, LastInteraction: wake.Add(-time.Hour)}
	s.People[3].LastInteraction = time.Time{} // dormant: never interacted
	if s.Sync(wake.Add(-time.Second), false).State != "active" || s.Sync(wake, false).State != "paused_idle" {
		t.Fatal("idle")
	}
	s = s.Sync(wake, true)
	if s.People[1].Status != "paused" || s.People[2].Attempts != 0 || s.People[2].Generation != 8 || !s.People[2].Lease.IsZero() {
		t.Fatal(s.People)
	}
	if _, ok := s.Claim(wake, 1); ok {
		t.Fatal("paused claimed")
	}
	if p, ok := s.Claim(wake, 2); !ok || !p.Catchup {
		t.Fatal("missing catchup")
	}
	if s.People[3].Catchup {
		t.Fatal("dormant persona should not schedule catchup on wake")
	}
	if _, ok := s.Claim(wake, 3); ok {
		t.Fatal("dormant persona should not be claimed")
	}
}

func TestDecayTiersAndDynamicPool(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		last time.Time
		tier string
		want time.Duration
		ok   bool
	}{
		{"never", time.Time{}, "dormant", 0, false},
		{"fresh", now.Add(-2 * 24 * time.Hour), "active", 84 * time.Hour, true},
		{"active_edge", now.Add(-14*24*time.Hour + time.Second), "active", 84 * time.Hour, true},
		{"relaxed", now.Add(-14 * 24 * time.Hour), "relaxed", 14 * 24 * time.Hour, true},
		{"relaxed_edge", now.Add(-45*24*time.Hour + time.Second), "relaxed", 14 * 24 * time.Hour, true},
		{"low", now.Add(-45 * 24 * time.Hour), "low", 30 * 24 * time.Hour, true},
		{"low_edge", now.Add(-90*24*time.Hour + time.Second), "low", 30 * 24 * time.Hour, true},
		{"dormant", now.Add(-90 * 24 * time.Hour), "dormant", 0, false},
	}
	for _, tc := range cases {
		if got := DecayTier(now, tc.last); got != tc.tier {
			t.Fatalf("%s: got tier %s, want %s", tc.name, got, tc.tier)
		}
		got, ok := DecayInterval(now, tc.last)
		if ok != tc.ok || got != tc.want {
			t.Fatalf("%s: got (%v, %v), want (%v, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	people := make([]Tick, 50)
	for i := range people {
		people[i] = Tick{Status: "ok", Next: now.Add(-time.Hour), LastInteraction: now.Add(-20 * 24 * time.Hour)}
	}
	people[25].LastInteraction = now.Add(-60 * 24 * time.Hour)
	people[49].LastInteraction = time.Time{}
	s := Scheduler{State: "active", Last: now, People: people}
	p, ok := s.Claim(now, 10)
	if !ok {
		t.Fatal("expected relaxed persona to be claimable")
	}
	done := p.FinishFor(now, 10, 50, true)
	if done.Next.Sub(now) > 14*24*time.Hour || !done.Next.After(now) {
		t.Fatalf("unexpected relaxed next slot: %v", done.Next.Sub(now))
	}
	lowP, ok := s.Claim(now, 25)
	if !ok {
		t.Fatal("expected low-tier persona to be claimable")
	}
	lowDone := lowP.FinishFor(now, 25, 50, true)
	if lowDone.Next.Sub(now) > 30*24*time.Hour || !lowDone.Next.After(now) {
		t.Fatalf("unexpected low next slot: %v", lowDone.Next.Sub(now))
	}
	if _, ok := s.Claim(now, 49); ok {
		t.Fatal("expected dormant persona in 50-pool to be skipped")
	}
}

func TestRetry(t *testing.T) {
	t.Parallel()
	now := time.Unix(0, 0).UTC()
	s := Scheduler{State: "active", Last: now, People: []Tick{{Status: "ok", Next: now.Add(-84 * time.Hour), LastInteraction: now}}}
	for _, wait := range []time.Duration{10 * time.Minute, 30 * time.Minute, 2 * time.Hour} {
		p, ok := s.Claim(now, 0)
		if !ok || !p.Catchup {
			t.Fatal(p)
		}
		s.People[0] = p.FinishFor(now, 0, len(s.People), false)
		now = now.Add(wait)
		if _, ok := s.Claim(now.Add(-time.Second), 0); ok {
			t.Fatal("early")
		}
	}
	p, ok := s.Claim(now, 0)
	if !ok || !p.Catchup {
		t.Fatal(p)
	}
	p = p.FinishFor(now, 0, len(s.People), false)
	if p.Status != "error" || p.Attempts != 0 || p.Catchup || !p.Next.After(now) {
		t.Fatal(p)
	}
}

func TestTiming(t *testing.T) {
	t.Parallel()
	local := time.FixedZone("test", 9*3600)
	sent := time.Date(2026, 1, 5, 5, 0, 0, 0, local)
	for _, tc := range []struct{ sent, want int }{{1, 450}, {6, 1080}, {17, 1200}} {
		got, err := Schedule(sent.Add(time.Duration(tc.sent-5)*time.Hour), "hours_to_day", "weekday_office", 0)
		if err != nil || got.Hour()*60+got.Minute() != tc.want {
			t.Fatal(got, err)
		}
	}
	for km, hours := range map[int]int{0: 1, 2999: 1, 3000: 2, 8800: 4, 19000: 6} {
		if !Delivery(sent, time.Time{}, km).Equal(sent.Add(time.Duration(hours) * time.Hour)) {
			t.Error(km)
		}
	}
	if Delivery(sent, sent.Add(9*time.Hour), 10) != sent.Add(9*time.Hour) || Visible(sent.Add(time.Second), sent) || !Visible(sent, sent) {
		t.Fatal("time boundary")
	}
}
