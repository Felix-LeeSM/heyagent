package world

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ErrorCode string

const (
	ErrCodeWorld           ErrorCode = "E_WORLD"
	ErrCodeWorldConflict   ErrorCode = "E_WORLD_CONFLICT"
	ErrCodeContextOverflow ErrorCode = "E_CONTEXT_OVERFLOW"
)

type SeasonDigest struct {
	Season  string `json:"season"`
	Summary string `json:"summary"`
}

type Scene struct {
	WorkReview    string        `json:"work_review,omitempty"`
	Status        string        `json:"current_status"`
	Goal          string        `json:"active_goal_note"`
	Episode       string        `json:"episode_summary"`
	Tag           string        `json:"photo_tag"`
	MilestoneNote string        `json:"milestone_note,omitempty"`
	SeasonDigest  *SeasonDigest `json:"season_digest,omitempty"`
	Keywords      []string      `json:"keywords,omitempty"`
	Daily         struct {
		Meal    string `json:"meal_note"`
		Commute string `json:"commute_note"`
		Detail  string `json:"small_detail"`
	} `json:"daily_anchors"`
}

func (s Scene) Valid() bool {
	limits := [...]int{25, 80, 180, 180, 180, 180}
	for i, v := range []string{s.Status, s.Goal, s.Episode, s.Daily.Meal, s.Daily.Commute, s.Daily.Detail} {
		if utf8.RuneCountInString(v) > limits[i] || strings.ContainsRune(v, 0) || strings.IndexFunc(v, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) < 0 {
			return false
		}
	}
	if note := strings.TrimSpace(s.MilestoneNote); note != "" {
		if utf8.RuneCountInString(note) > 80 || strings.ContainsRune(s.MilestoneNote, 0) || !hasHangul(note) {
			return false
		}
	} else if strings.ContainsRune(s.MilestoneNote, 0) {
		return false
	}
	if s.SeasonDigest != nil {
		season := strings.TrimSpace(s.SeasonDigest.Season)
		summary := strings.TrimSpace(s.SeasonDigest.Summary)
		if season == "" || utf8.RuneCountInString(season) > 24 || strings.ContainsRune(s.SeasonDigest.Season, 0) ||
			utf8.RuneCountInString(summary) > 160 || strings.ContainsRune(s.SeasonDigest.Summary, 0) || !hasHangul(summary) {
			return false
		}
	}
	return true
}

func hasHangul(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.Is(unicode.Hangul, r) }) >= 0
}

func NormalizeKeywords(raw []string) []string {
	out := make([]string, 0, min(len(raw), 8))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		if strings.ContainsRune(item, 0) {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(item))
		if k == "" {
			continue
		}
		if utf8.RuneCountInString(k) > 32 {
			k = string([]rune(k)[:32])
		}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
		if len(out) == 8 {
			break
		}
	}
	return out
}

func MergeSeasonDigests(existing []SeasonDigest, incoming *SeasonDigest, maxSeasons int) []SeasonDigest {
	out := make([]SeasonDigest, len(existing))
	copy(out, existing)
	if incoming != nil {
		entry := SeasonDigest{
			Season:  strings.TrimSpace(incoming.Season),
			Summary: strings.TrimSpace(incoming.Summary),
		}
		updated := false
		for i := range out {
			if out[i].Season == entry.Season {
				out[i] = entry
				updated = true
				break
			}
		}
		if !updated {
			out = append(out, entry)
		}
	}
	if maxSeasons > 0 && len(out) > maxSeasons {
		out = out[len(out)-maxSeasons:]
	}
	return out
}

func SeasonLabel(localDate string) string {
	if len(localDate) < 7 || localDate[4] != '-' {
		return ""
	}
	year := localDate[:4]
	month := localDate[5:7]
	switch month {
	case "03", "04", "05":
		return year + "년 봄"
	case "06", "07", "08":
		return year + "년 여름"
	case "09", "10", "11":
		return year + "년 가을"
	case "12", "01", "02":
		return year + "년 겨울"
	default:
		return ""
	}
}

func DensityForSlot(slot int64, seed int) string {
	return Density(uint64((slot*37+int64(seed)*17)%100 + 100))
}

var ErrPauseNoOp = errors.New("pause state unchanged")

func AdminPauseTransition(currentStatus string, hasRetry, paused bool) (string, error) {
	if (currentStatus == "paused") == paused {
		return "", ErrPauseNoOp
	}
	if paused {
		return "paused", nil
	}
	if hasRetry {
		return "retrying", nil
	}
	return "ok", nil
}
