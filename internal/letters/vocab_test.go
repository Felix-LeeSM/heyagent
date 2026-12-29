package letters

import (
	"strings"
	"testing"
)

func TestVocabValidators(t *testing.T) {
	t.Parallel()
	maxText := strings.Repeat("あ", MaxVocabRunes)
	for _, tc := range []struct {
		name, sentence, selected, want string
		ok                             bool
	}{
		{"manual trim", "", "  木漏れ日  ", "木漏れ日", true},
		{"sentence trim", "今日はいい天気ですね。", "  いい天気  ", "いい天気", true},
		{"english phrase", "I ran into an old friend.", "ran into", "ran into", true},
		{"empty", "hello", "   ", "", false},
		{"not in sentence", "hello world", "goodbye", "", false},
		{"newline", "hello\nworld", "hello\nworld", "", false},
		{"control", "hello\tworld", "hello\tworld", "", false},
		{"nul", "hello\x00world", "hello\x00world", "", false},
		{"invalid utf8", string([]byte{0xff}), string([]byte{0xff}), "", false},
		{"exact max", maxText, maxText, maxText, true},
		{"over max", maxText + "い", maxText + "い", "", false},
	} {
		var got string
		var ok bool
		if tc.sentence == "" {
			got, ok = NormalizeManualVocab(tc.selected)
		} else {
			got, ok = NormalizeVocabSelection(tc.sentence, tc.selected)
		}
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	got, err := ParseVocabExplain([]byte(`{"meaning":" 우연히 마주치다 ","example":" I ran into her. (그녀를 마주쳤다.) ","alternative":"bumped into","tone":" 일상적 ","explanation":" 회화에서 자주 써요. "}`))
	want := VocabExplain{Meaning: "우연히 마주치다", Example: "I ran into her. (그녀를 마주쳤다.)", Alternative: "bumped into", Tone: "일상적", Explanation: "회화에서 자주 써요."}
	if err != nil || got != want {
		t.Fatalf("got (%+v, %v), want %+v", got, err, want)
	}
	for _, raw := range []string{
		`{}`, `{"meaning":"뜻","example":"","explanation":"설명"}`, `{"meaning":"뜻","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":""}`, `{"meaning":"","example":"ex","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":"설명","extra":1}`, `{"meaning":"뜻","example":"ex","explanation":"설명"} x`,
		`{"meaning":"` + strings.Repeat("가", 161) + `","example":"ex","explanation":"설명"}`,
		`{"meaning":"뜻","example":"` + strings.Repeat("가", 301) + `","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","explanation":"` + strings.Repeat("가", 501) + `"}`,
		`{"meaning":"뜻","example":"ex","alternative":"` + strings.Repeat("가", 161) + `","explanation":"설명"}`,
		`{"meaning":"뜻","example":"ex","tone":"` + strings.Repeat("가", 41) + `","explanation":"설명"}`,
		`{"meaning":"뜻\u0000","example":"ex","explanation":"설명"}`,
	} {
		if _, err := ParseVocabExplain([]byte(raw)); err == nil {
			t.Errorf("expected error for %q", raw)
		}
	}
}
