package letters

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxTopicRunes    = 80
	MaxKeywordRunes  = 32
	MaxLetterKw      = 6
	MaxRecallGroups  = 4
	MaxRecallPerGrp  = 4
	MaxRecallExclude = 6
	DefaultRecallLim = 5
	MaxRecallLimit   = 8
)

type UserLetterIndex struct {
	LetterID string   `json:"letter_id"`
	Topic    string   `json:"topic,omitempty"`
	Keywords []string `json:"keywords,omitempty"`
}

type LetterIndex struct {
	ReplyTopic    string            `json:"reply_topic,omitempty"`
	ReplyKeywords []string          `json:"reply_keywords,omitempty"`
	UserLetters   []UserLetterIndex `json:"user_letters,omitempty"`
}

type RecallQuery struct {
	MustAnyGroups [][]string `json:"must_any_groups,omitempty"`
	Exclude       []string   `json:"exclude,omitempty"`
	FromDate      string     `json:"from_date,omitempty"`
	ToDate        string     `json:"to_date,omitempty"`
	Sender        string     `json:"sender,omitempty"`
	Limit         int        `json:"limit,omitempty"`
}

func NormalizeKeywords(raw []string, maxCount int) []string {
	if maxCount <= 0 || len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, min(len(raw), maxCount))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		if strings.ContainsRune(item, 0) {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(item))
		if k == "" || utf8.RuneCountInString(k) > MaxKeywordRunes || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		if len(out) == maxCount {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanTopic(raw string) string {
	if strings.ContainsRune(raw, 0) {
		return ""
	}
	t := strings.TrimSpace(raw)
	if t == "" || utf8.RuneCountInString(t) > MaxTopicRunes {
		return ""
	}
	return t
}

func parseDateBound(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	parsed, err := time.Parse("2006-01-02", v)
	if err != nil || parsed.Format("2006-01-02") != v {
		return "", errors.New("invalid recall date")
	}
	return v, nil
}

func ParseRecallQuery(raw json.RawMessage, allowSender bool) (RecallQuery, error) {
	var in RecallQuery
	if trimmed := strings.TrimSpace(string(raw)); trimmed != "" && trimmed != "null" {
		if err := json.Unmarshal(raw, &in); err != nil {
			return RecallQuery{}, errors.New("invalid recall query")
		}
	}
	var out RecallQuery
	for _, group := range in.MustAnyGroups {
		if len(out.MustAnyGroups) == MaxRecallGroups {
			break
		}
		normalized := NormalizeKeywords(group, MaxRecallPerGrp)
		if len(normalized) > 0 {
			out.MustAnyGroups = append(out.MustAnyGroups, normalized)
		}
	}
	out.Exclude = NormalizeKeywords(in.Exclude, MaxRecallExclude)
	var err error
	if out.FromDate, err = parseDateBound(in.FromDate); err != nil {
		return RecallQuery{}, err
	}
	if out.ToDate, err = parseDateBound(in.ToDate); err != nil {
		return RecallQuery{}, err
	}
	if out.FromDate != "" && out.ToDate != "" && out.FromDate > out.ToDate {
		return RecallQuery{}, errors.New("invalid recall date range")
	}
	if allowSender {
		sender := strings.ToLower(strings.TrimSpace(in.Sender))
		if sender == "user" || sender == "persona" {
			out.Sender = sender
		}
	}
	switch {
	case in.Limit <= 0:
		out.Limit = DefaultRecallLim
	case in.Limit > MaxRecallLimit:
		out.Limit = MaxRecallLimit
	default:
		out.Limit = in.Limit
	}
	return out, nil
}
