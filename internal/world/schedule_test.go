package world

import (
	"testing"
	"time"
)

func TestWake(t *testing.T) {
	t.Parallel()
	start := time.Unix(0, 0).UTC()
	now := start.Add(180 * time.Hour)
	s := Scheduler{}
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
	s.People[1] = Tick{Status: "paused"}
	s.People[2] = Tick{Status: "retrying", Attempts: 3, Lease: now.Add(500 * time.Hour), Generation: 7}
	wake := now.Add(336 * time.Hour)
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
}

func TestRetry(t *testing.T) {
	t.Parallel()
	now := time.Unix(0, 0).UTC()
	s := Scheduler{State: "active", Last: now}
	s.People[0] = Tick{Status: "ok", Next: now.Add(-84 * time.Hour)}
	for _, wait := range []time.Duration{10 * time.Minute, 30 * time.Minute, 2 * time.Hour} {
		p, ok := s.Claim(now, 0)
		if !ok || !p.Catchup {
			t.Fatal(p)
		}
		s.People[0] = p.Finish(now, 0, false)
		now = now.Add(wait)
		if _, ok := s.Claim(now.Add(-time.Second), 0); ok {
			t.Fatal("early")
		}
	}
	p, ok := s.Claim(now, 0)
	if !ok || !p.Catchup {
		t.Fatal(p)
	}
	p = p.Finish(now, 0, false)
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
