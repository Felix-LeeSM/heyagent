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

const (
	MaxVocabRunes       = 120
	maxVocabMeaning     = 160
	maxVocabExample     = 300
	maxVocabAlternative = 160
	maxVocabTone        = 40
	maxVocabExplanation = 500
)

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
	if required && trimmed == "" {
		return "", false
	}
	if !utf8.ValidString(trimmed) || strings.ContainsRune(trimmed, 0) || utf8.RuneCountInString(trimmed) > maxRunes {
		return "", false
	}
	return trimmed, true
}

func ParseVocabExplain(raw []byte) (VocabExplain, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var parsed VocabExplain
	if err := dec.Decode(&parsed); err != nil {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	meaning, ok := validVocabField(parsed.Meaning, maxVocabMeaning, true)
	if !ok {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	example, ok := validVocabField(parsed.Example, maxVocabExample, true)
	if !ok {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	explanation, ok := validVocabField(parsed.Explanation, maxVocabExplanation, true)
	if !ok {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	alternative, ok := validVocabField(parsed.Alternative, maxVocabAlternative, false)
	if !ok {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	tone, ok := validVocabField(parsed.Tone, maxVocabTone, false)
	if !ok {
		return VocabExplain{}, ErrInvalidVocabExplain
	}
	return VocabExplain{
		Meaning:     meaning,
		Example:     example,
		Alternative: alternative,
		Tone:        tone,
		Explanation: explanation,
	}, nil
}
