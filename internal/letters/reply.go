package letters

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/Felix-LeeSM/heyagent/internal/memory"
)

type Source struct {
	Thread, Sender string
	Seq            int
	Body           Paragraphs
}

type Scope struct {
	Thread, Language string
	Inputs           map[string]Source
	Works, Photos    map[string]bool
	State            memory.State
}

type Note struct {
	Target      string `json:"target_letter_id"`
	Paragraph   int    `json:"paragraph_index"`
	Sentence    int    `json:"sentence_index"`
	Suggestion  string `json:"suggestion"`
	Alternative string `json:"alt_suggestion"`
	Explanation string `json:"explanation"`
	Tone        string `json:"tone_label"`
	Original    string `json:"-"`
}

type WorkCandidate struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	City     string `json:"city,omitempty"`
}

type Reply struct {
	Body               Paragraphs
	Correction, Nuance *Note
	Works              []string
	Candidates         []WorkCandidate
	Photo              string
	Memory             memory.Change
	Index              LetterIndex
}

func field[T any](data json.RawMessage) T {
	var v T
	if json.Unmarshal(data, &v) != nil {
		var empty T
		return empty
	}
	return v
}

func list[T any](data json.RawMessage) []T {
	var out []T
	for _, item := range field[[]json.RawMessage](data) {
		var value T
		if json.Unmarshal(item, &value) == nil {
			out = append(out, value)
		}
	}
	return out
}

func text(s string) bool { return strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) }

func validBody(p Paragraphs, lang string) bool {
	latin, japanese, korean := 0, 0, 0
	for _, para := range p {
		if len(para) == 0 {
			return false
		}
		for _, sentence := range para {
			if !text(sentence) {
				return false
			}
			for _, c := range sentence {
				switch {
				case unicode.In(c, unicode.Hiragana, unicode.Katakana, unicode.Han):
					japanese++
				case unicode.Is(unicode.Latin, c):
					latin++
				case unicode.Is(unicode.Hangul, c):
					korean++
				}
			}
		}
	}
	return lang == "ja" && japanese > max(latin, korean) || lang == "en" && latin > max(japanese, korean)
}

func (s Scope) source(id string) Source {
	v := s.Inputs[id]
	if id == "" || s.Thread == "" || v.Thread != s.Thread || v.Sender != "user" || v.Seq <= 0 {
		return Source{}
	}
	return v
}

func (s Scope) note(data json.RawMessage, body Paragraphs) *Note {
	n := field[Note](data)
	if body == nil {
		body = s.source(n.Target).Body
	} else {
		n.Target = ""
	}
	n.Original = body.At(n.Paragraph, n.Sentence)
	if !text(n.Original) || !text(n.Explanation) || !text(n.Suggestion) || strings.ContainsRune(n.Tone+n.Alternative, 0) {
		return nil
	}
	return &n
}

// ReplyResponseSchema returns the Gemini structured-output schema matching Scope.Parse.
func ReplyResponseSchema() map[string]any {
	noteProps := func(includeTarget bool) map[string]any {
		props := map[string]any{
			"paragraph_index": map[string]any{"type": "INTEGER"},
			"sentence_index":  map[string]any{"type": "INTEGER"},
			"suggestion":      map[string]any{"type": "STRING"},
			"alt_suggestion":  map[string]any{"type": "STRING"},
			"explanation":     map[string]any{"type": "STRING"},
			"tone_label":      map[string]any{"type": "STRING"},
		}
		req := []string{"paragraph_index", "sentence_index", "suggestion", "explanation"}
		if includeTarget {
			props["target_letter_id"] = map[string]any{"type": "STRING"}
			req = append(req, "target_letter_id")
		}
		return map[string]any{
			"type":       "OBJECT",
			"nullable":   true,
			"properties": props,
			"required":   req,
		}
	}
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"reply_paragraphs": map[string]any{
				"type":  "ARRAY",
				"items": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
			},
			"correction_note":      noteProps(true),
			"nuance_note":          noteProps(false),
			"attach_photo_id":      map[string]any{"type": "STRING", "nullable": true},
			"recommended_work_ids": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
			"recommended_work_candidates": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"title":    map[string]any{"type": "STRING"},
						"category": map[string]any{"type": "STRING", "enum": []string{"film", "book", "music", "event"}},
						"city":     map[string]any{"type": "STRING"},
					},
					"required": []string{"title", "category"},
				},
			},
			"memory_patch": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"upsert_facts": map[string]any{
						"type": "ARRAY",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"key":              map[string]any{"type": "STRING"},
								"value":            map[string]any{"type": "STRING"},
								"source_letter_id": map[string]any{"type": "STRING"},
							},
							"required": []string{"key", "value", "source_letter_id"},
						},
					},
					"add_open_loops": map[string]any{
						"type": "ARRAY",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"summary":          map[string]any{"type": "STRING"},
								"source_letter_id": map[string]any{"type": "STRING"},
								"due_hint":         map[string]any{"type": "STRING"},
								"related_work_id":  map[string]any{"type": "STRING"},
							},
							"required": []string{"summary", "source_letter_id"},
						},
					},
					"resolve_open_loop_ids": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
					"add_shared_moments": map[string]any{
						"type": "ARRAY",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"summary":          map[string]any{"type": "STRING"},
								"source_letter_id": map[string]any{"type": "STRING"},
							},
							"required": []string{"summary"},
						},
					},
					"used_shared_moment_ids": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
					"requested_tone_stage":   map[string]any{"type": "INTEGER", "nullable": true},
				},
			},
			"letter_index": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"reply_topic":    map[string]any{"type": "STRING"},
					"reply_keywords": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
					"user_letters": map[string]any{
						"type": "ARRAY",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"letter_id": map[string]any{"type": "STRING"},
								"topic":     map[string]any{"type": "STRING"},
								"keywords":  map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
							},
							"required": []string{"letter_id", "topic", "keywords"},
						},
					},
				},
			},
		},
		"required": []string{"reply_paragraphs", "recommended_work_ids", "memory_patch", "letter_index"},
	}
}

func (s Scope) Parse(raw []byte) (Reply, error) {
	fields := field[map[string]json.RawMessage](raw)
	r := Reply{Body: field[Paragraphs](fields["reply_paragraphs"])}
	if !validBody(r.Body, s.Language) {
		return Reply{}, errors.New("invalid reply")
	}
	r.Correction = s.note(fields["correction_note"], nil)
	r.Nuance = s.note(fields["nuance_note"], r.Body)
	if photo := field[string](fields["attach_photo_id"]); s.Photos[photo] {
		r.Photo = photo
	}
	for _, work := range list[string](fields["recommended_work_ids"]) {
		if s.Works[work] && !slices.Contains(r.Works, work) {
			r.Works = append(r.Works, work)
		}
		if len(r.Works) == 2 {
			break
		}
	}
	seenCand := map[string]bool{}
	for _, cand := range list[WorkCandidate](fields["recommended_work_candidates"]) {
		cat := strings.ToLower(strings.TrimSpace(cand.Category))
		title := strings.TrimSpace(cand.Title)
		city := strings.TrimSpace(cand.City)
		if (cat != "film" && cat != "book" && cat != "music" && cat != "event") || !text(title) || strings.ContainsRune(city, 0) {
			continue
		}
		key := cat + "\x00" + strings.ToLower(title)
		if seenCand[key] {
			continue
		}
		seenCand[key] = true
		r.Candidates = append(r.Candidates, WorkCandidate{Title: title, Category: cat, City: city})
		if len(r.Candidates) == 2 {
			break
		}
	}
	s.State.Sources = map[string]int{}
	for id := range s.Inputs {
		s.State.Sources[id] = s.source(id).Seq
	}
	m := field[map[string]json.RawMessage](fields["memory_patch"])
	loops := list[memory.Entry](m["add_open_loops"])
	for i, v := range loops {
		if !s.Works[v.Work] {
			loops[i].Work = ""
		}
	}
	r.Memory = s.State.Filter(memory.Patch{
		Facts: list[memory.Fact](m["upsert_facts"]), Loops: loops,
		Resolve: list[string](m["resolve_open_loop_ids"]), Moments: list[memory.Entry](m["add_shared_moments"]),
		Used: list[string](m["used_shared_moment_ids"]), Stage: field[int](m["requested_tone_stage"]),
	})
	idx := field[map[string]json.RawMessage](fields["letter_index"])
	r.Index = LetterIndex{
		ReplyTopic:    cleanTopic(field[string](idx["reply_topic"])),
		ReplyKeywords: NormalizeKeywords(list[string](idx["reply_keywords"]), MaxLetterKw),
	}
	seenUser := map[string]bool{}
	for _, entry := range list[UserLetterIndex](idx["user_letters"]) {
		if s.source(entry.LetterID).Seq == 0 || seenUser[entry.LetterID] {
			continue
		}
		topic := cleanTopic(entry.Topic)
		kws := NormalizeKeywords(entry.Keywords, MaxLetterKw)
		if topic == "" && len(kws) == 0 {
			continue
		}
		seenUser[entry.LetterID] = true
		r.Index.UserLetters = append(r.Index.UserLetters, UserLetterIndex{
			LetterID: entry.LetterID,
			Topic:    topic,
			Keywords: kws,
		})
	}
	return r, nil
}
