package letters

import (
	"strings"
	"testing"
)

func TestNormalizeManualVocab(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		selected string
		want     string
		ok       bool
	}{
		{"trim word", "  木漏れ日  ", "木漏れ日", true},
		{"english phrase", "ran into", "ran into", true},
		{"empty", "   ", "", false},
		{"newline", "hello\nworld", "", false},
		{"control char", "hello\tworld", "", false},
		{"exact max runes", strings.Repeat("あ", MaxVocabRunes), strings.Repeat("あ", MaxVocabRunes), true},
		{"over max runes", strings.Repeat("あ", MaxVocabRunes+1), "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeManualVocab(tc.selected)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNormalizeVocabSelection(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		sentence string
		selected string
		want     string
		ok       bool
	}{
		{"trim inside sentence", "今日はいい天気ですね。", "  いい天気  ", "いい天気", true},
		{"english phrase", "I ran into an old friend yesterday.", "ran into", "ran into", true},
		{"empty", "hello world", "   ", "", false},
		{"not in sentence", "hello world", "goodbye", "", false},
		{"contains newline", "hello\nworld", "hello\nworld", "", false},
		{"contains nul", "hello\x00world", "hello\x00world", "", false},
		{"control char", "hello\tworld", "hello\tworld", "", false},
		{"invalid utf8", string([]byte{0xff}), string([]byte{0xff}), "", false},
		{"exact max runes", strings.Repeat("あ", MaxVocabRunes), strings.Repeat("あ", MaxVocabRunes), strings.Repeat("あ", MaxVocabRunes), true},
		{"over max runes", strings.Repeat("あ", MaxVocabRunes+1), strings.Repeat("あ", MaxVocabRunes+1), "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeVocabSelection(tc.sentence, tc.selected)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseVocabExplain(t *testing.T) {
	t.Parallel()
	got, err := ParseVocabExplain([]byte(`{"meaning":" 우연히 마주치다 ","example":" I ran into my teacher at the cafe. (카페에서 선생님을 우연히 마주쳤다.) ","alternative":"bumped into","tone":" 일상적 ","explanation":" 친근한 회화에서 자주 써요. "}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := VocabExplain{
		Meaning:     "우연히 마주치다",
		Example:     "I ran into my teacher at the cafe. (카페에서 선생님을 우연히 마주쳤다.)",
		Alternative: "bumped into",
		Tone:        "일상적",
		Explanation: "친근한 회화에서 자주 써요.",
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	invalid := []string{
		`{}`,
		`{"meaning":"뜻","example":"","explanation":"설명"}`,
		`{"meaning":"뜻","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":""}`,
		`{"meaning":"","example":"ex","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":"설명","extra":1}`,
		`{"meaning":"뜻","example":"ex","explanation":"설명"} trailing`,
		`{"meaning":"` + strings.Repeat("가", 161) + `","example":"ex","explanation":"설명"}`,
		`{"meaning":"뜻","example":"` + strings.Repeat("가", 301) + `","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":"` + strings.Repeat("가", 501) + `"}`,
		`{"meaning":"뜻","example":"ex","alternative":"` + strings.Repeat("가", 161) + `","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","tone":"` + strings.Repeat("가", 41) + `","explanation":"설명"}`,
		`{"meaning":"뜻\u0000","example":"ex","explanation":"설명"}`,
	}
	for _, raw := range invalid {
		if _, err := ParseVocabExplain([]byte(raw)); err == nil {
			t.Errorf("expected error for %q", raw)
		}
	}
}
