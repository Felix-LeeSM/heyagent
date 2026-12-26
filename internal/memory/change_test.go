package memory

import (
	"strconv"
	"testing"
	"time"
)

func TestScope(t *testing.T) {
	t.Parallel()
	s := State{Sources: map[string]int{"mine": 8}, Stage: 1, Delivered: 4, Elapsed: 7 * 24 * time.Hour, Loops: map[string]bool{"ok": true}, Moments: map[string]int{"old": 0}}
	for i := range 30 {
		s.Facts = append(s.Facts, Fact{Key: strconv.Itoa(i), Seq: 9})
	}
	change := s.Filter(Patch{Facts: []Fact{{Key: "2", Value: "stale", Source: "mine"}, {Key: "bad", Value: "private", Source: "other"}, {Key: "new", Value: "x", Source: "mine"}}, Resolve: []string{"bad", "ok"}, Used: []string{"old", "other"}, Stage: 2})
	if len(change.Facts) != 1 || change.Facts[0].Key != "new" || len(change.Archive) != 1 || change.Archive[0] != "0" || len(change.Resolve) != 1 || len(change.Used) != 1 || change.Stage != 2 {
		t.Fatal(change)
	}
	if Visible(5, 5, false) || !Visible(6, 5, false) || !Visible(4, 5, true) {
		t.Error("cooldown")
	}
	if s.Filter(Patch{Stage: 3}).Stage != 1 {
		t.Fatal("early unlock")
	}
	s.Delivered = 10
	s.Elapsed = 21 * 24 * time.Hour
	if s.Filter(Patch{Stage: 3}).Stage != 3 {
		t.Fatal("unlock")
	}
}

func TestLimits(t *testing.T) {
	t.Parallel()
	s := State{Sources: map[string]int{"a": 1}, Stage: 1}
	p := Patch{}
	for i := range 12 {
		p.Loops = append(p.Loops, Entry{Source: "a", Summary: strconv.Itoa(i)})
		p.Moments = append(p.Moments, Entry{Summary: strconv.Itoa(i)})
	}
	got := s.Filter(p)
	if len(got.Loops) != 10 || len(got.Moments) != 10 || got.CooldownUntil != 4 {
		t.Fatal(got)
	}
}
