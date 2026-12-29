package letters

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxVocabRunes = 120

var ErrInvalidVocabExplain = errors.New("invalid vocab explanation")

type VocabExplain struct {
	Meaning     string `json:"meaning"`
	Example     string `json:"example"`
	Alternative string `json:"alternative"`
	Tone        string `json:"tone"`
	Explanation string `json:"explanation"`
}

func NormalizeManualVocab(selected string) (string, bool) {
	trimmed := strings.TrimSpace(selected)
	if trimmed == "" || !utf8.ValidString(trimmed) || utf8.RuneCountInString(trimmed) > MaxVocabRunes {
		return "", false
	}
	for _, r := range trimmed {
		if r == 0 || r == '\r' || r == '\n' || unicode.IsControl(r) {
			return "", false
		}
	}
	return trimmed, true
}

func NormalizeVocabSelection(sentence, selected string) (string, bool) {
	trimmed, ok := NormalizeManualVocab(selected)
	if !ok || !strings.Contains(sentence, trimmed) {
		return "", false
	}
	return trimmed, true
}

func validVocabField(value string, maxRunes int, required bool) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if (required && trimmed == "") || !utf8.ValidString(trimmed) || strings.ContainsRune(trimmed, 0) || utf8.RuneCountInString(trimmed) > maxRunes {
		return "", false
	}
	return trimmed, true
}

func ParseVocabExplain(raw []byte) (VocabExplain, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p VocabExplain
	if err := dec.Decode(&p); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	meaning, ok1 := validVocabField(p.Meaning, 160, true)
	example, ok2 := validVocabField(p.Example, 300, true)
	explanation, ok3 := validVocabField(p.Explanation, 500, true)
	alternative, ok4 := validVocabField(p.Alternative, 160, false)
	tone, ok5 := validVocabField(p.Tone, 40, false)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	return VocabExplain{Meaning: meaning, Example: example, Alternative: alternative, Tone: tone, Explanation: explanation}, nil
}
