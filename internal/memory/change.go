package memory

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Fact struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source_letter_id"`
	Seq    int    `json:"-"`
}
type Entry struct {
	Summary string `json:"summary"`
	Source  string `json:"source_letter_id"`
	Due     string `json:"due_hint"`
	Work    string `json:"related_work_id"`
}
type Patch struct {
	Facts          []Fact
	Loops, Moments []Entry
	Resolve, Used  []string
	Stage          int
}

type Change struct {
	Patch
	Archive       []string
	CooldownUntil int
}

// Facts are active entries ordered by oldest reference, then key.
type State struct {
	MomentCount      int
	Mentioned        map[string]bool
	Facts            []Fact
	Sources          map[string]int
	Loops            map[string]bool
	Moments          map[string]int
	Stage, Delivered int
	Elapsed          time.Duration
}

func Visible(next, until int, mentioned bool) bool { return mentioned || next > until }

func valid(s string, limit int) bool {
	return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= limit
}

func (s State) Filter(p Patch) Change {
	out := Change{Patch: Patch{Stage: max(1, s.Stage)}, CooldownUntil: s.Delivered + 4}
	if p.Stage > s.Stage && (p.Stage == 2 && s.Delivered >= 4 && s.Elapsed >= 7*24*time.Hour || p.Stage == 3 && s.Delivered >= 10 && s.Elapsed >= 21*24*time.Hour) {
		out.Stage = p.Stage
	}
	seq := map[string]int{}
	for _, f := range s.Facts {
		seq[f.Key] = f.Seq
	}
	updated := map[string]int{}
	for _, f := range p.Facts {
		f.Seq = s.Sources[f.Source]
		if !valid(f.Key, 64) || !valid(f.Value, 120) || f.Seq <= 0 || f.Seq < seq[f.Key] {
			continue
		}
		if i, ok := updated[f.Key]; ok {
			out.Facts[i] = f
		} else {
			if len(out.Facts) >= 30 {
				continue
			}
			updated[f.Key] = len(out.Facts)
			out.Facts = append(out.Facts, f)
		}
		seq[f.Key] = f.Seq
	}
	for _, f := range s.Facts {
		if len(seq)-len(out.Archive) <= 30 {
			break
		}
		if _, ok := updated[f.Key]; !ok {
			out.Archive = append(out.Archive, f.Key)
		}
	}
	seen := map[string]bool{}
	for _, id := range p.Resolve {
		if s.Loops[id] && !seen[id] {
			out.Resolve = append(out.Resolve, id)
			seen[id] = true
		}
	}
	clear(seen)
	for _, id := range p.Used {
		if until, ok := s.Moments[id]; ok && !seen[id] && Visible(s.Delivered+1, until, s.Mentioned[id]) {
			out.Used = append(out.Used, id)
			seen[id] = true
		}
	}
	for _, v := range p.Loops {
		if len(s.Loops)-len(out.Resolve)+len(out.Loops) >= 10 {
			break
		}
		if s.Sources[v.Source] > 0 && valid(v.Summary, 240) && (v.Due == "" || valid(v.Due, 120)) {
			out.Loops = append(out.Loops, v)
		}
	}
	for _, v := range p.Moments {
		if max(s.MomentCount, len(s.Moments))+len(out.Moments) >= 10 {
			break
		}
		if valid(v.Summary, 240) && (v.Source == "" || s.Sources[v.Source] > 0) {
			out.Moments = append(out.Moments, Entry{Summary: v.Summary, Source: v.Source})
		}
	}
	return out
}
