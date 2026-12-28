package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxRecalledWorldBytes   = 2000
	maxRecalledLettersBytes = 2400
	maxRecalledExcerptRunes = 220
)

type RecalledEpisode struct {
	Date          string   `json:"date"`
	Summary       string   `json:"summary"`
	MilestoneNote string   `json:"milestone_note,omitempty"`
	PhotoTag      string   `json:"photo_tag,omitempty"`
	Keywords      []string `json:"keywords,omitempty"`
}

type RecalledLetter struct {
	LetterID string   `json:"letter_id"`
	Seq      int64    `json:"seq"`
	Sender   string   `json:"sender"`
	Date     string   `json:"date"`
	Topic    string   `json:"topic,omitempty"`
	Excerpt  string   `json:"excerpt"`
	Keywords []string `json:"keywords,omitempty"`
}

func recallParams(includeSender bool) map[string]any {
	props := map[string]any{
		"must_any_groups": map[string]any{
			"type":        "ARRAY",
			"description": "AND across groups, OR within each group of lowercase keywords (max 4 groups x 4 terms).",
			"items": map[string]any{
				"type":  "ARRAY",
				"items": map[string]any{"type": "STRING"},
			},
		},
		"exclude": map[string]any{
			"type":        "ARRAY",
			"description": "Exclude items containing any of these keywords (max 6).",
			"items":       map[string]any{"type": "STRING"},
		},
		"from_date": map[string]any{"type": "STRING", "description": "Inclusive YYYY-MM-DD lower bound."},
		"to_date":   map[string]any{"type": "STRING", "description": "Inclusive YYYY-MM-DD upper bound."},
		"limit":     map[string]any{"type": "INTEGER", "description": "Maximum results to return (1-8, default 5)."},
	}
	if includeSender {
		props["sender"] = map[string]any{"type": "STRING", "enum": []string{"user", "persona"}}
	}
	return map[string]any{"type": "OBJECT", "properties": props}
}

func RecallToolDefs() []genai.Tool {
	return []genai.Tool{
		{
			Name:        "recall_world_history",
			Description: "Search this persona's past public world episodes by CNF keywords and date range.",
			Parameters:  recallParams(false),
		},
		{
			Name:        "recall_our_letters",
			Description: "Search earlier delivered letters in this private thread by CNF keywords, sender, and date range.",
			Parameters:  recallParams(true),
		},
	}
}

func truncateRunes(s string, limit int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit]) + "…"
}

func capItems[T any](items []T, maxBytes int) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		candidate := append(out[:len(out):len(out)], item)
		raw, err := json.Marshal(candidate)
		if err != nil || len(raw) > maxBytes {
			continue
		}
		out = candidate
	}
	return out
}

func (j Job) RecallWorldHistory(ctx context.Context, pool *pgxpool.Pool, zone string, q letters.RecallQuery) ([]RecalledEpisode, error) {
	if zone == "" {
		zone = "UTC"
	}
	limit := q.Limit
	if limit <= 0 || limit > letters.MaxRecallLimit {
		limit = letters.DefaultRecallLim
	}
	args := []any{j.Persona, j.Written, zone}
	var where strings.Builder
	where.WriteString("WHERE persona_id=$1 AND occurred_on<=($2::timestamptz AT TIME ZONE $3)::date")
	for _, group := range q.MustAnyGroups {
		if len(group) == 0 {
			continue
		}
		args = append(args, group)
		fmt.Fprintf(&where, " AND keywords && $%d::text[]", len(args))
	}
	if len(q.Exclude) > 0 {
		args = append(args, q.Exclude)
		fmt.Fprintf(&where, " AND NOT (keywords && $%d::text[])", len(args))
	}
	if q.FromDate != "" {
		args = append(args, q.FromDate)
		fmt.Fprintf(&where, " AND occurred_on>=$%d::date", len(args))
	}
	if q.ToDate != "" {
		args = append(args, q.ToDate)
		fmt.Fprintf(&where, " AND occurred_on<=$%d::date", len(args))
	}
	args = append(args, limit)
	query := fmt.Sprintf(`SELECT occurred_on::text,summary,coalesce(milestone_note,''),coalesce(photo_tag,''),keywords
FROM persona_episodes %s ORDER BY occurred_on DESC,seq DESC LIMIT $%d`, where.String(), len(args))

	var collected []RecalledEpisode
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		collected, err = pgx.CollectRows(rows, pgx.RowToStructByPos[RecalledEpisode])
		return err
	})
	if err != nil {
		return nil, err
	}
	return capItems(collected, maxRecalledWorldBytes), nil
}

func (j Job) RecallOurLetters(ctx context.Context, pool *pgxpool.Pool, zone string, q letters.RecallQuery) ([]RecalledLetter, error) {
	if zone == "" {
		zone = "UTC"
	}
	limit := q.Limit
	if limit <= 0 || limit > letters.MaxRecallLimit {
		limit = letters.DefaultRecallLim
	}
	args := []any{j.Thread, j.User, j.Persona, j.Written, zone}
	var where strings.Builder
	where.WriteString("WHERE l.thread_id=$1 AND t.user_id=$2 AND t.persona_id=$3 AND l.delivered_at IS NOT NULL AND l.delivered_at<=$4")
	if q.Sender == "user" || q.Sender == "persona" {
		args = append(args, q.Sender)
		fmt.Fprintf(&where, " AND l.sender=$%d", len(args))
	}
	for _, group := range q.MustAnyGroups {
		if len(group) == 0 {
			continue
		}
		args = append(args, group)
		fmt.Fprintf(&where, " AND l.keywords && $%d::text[]", len(args))
	}
	if len(q.Exclude) > 0 {
		args = append(args, q.Exclude)
		fmt.Fprintf(&where, " AND NOT (l.keywords && $%d::text[])", len(args))
	}
	if q.FromDate != "" {
		args = append(args, q.FromDate)
		fmt.Fprintf(&where, " AND (l.delivered_at AT TIME ZONE $5)::date>=$%d::date", len(args))
	}
	if q.ToDate != "" {
		args = append(args, q.ToDate)
		fmt.Fprintf(&where, " AND (l.delivered_at AT TIME ZONE $5)::date<=$%d::date", len(args))
	}
	args = append(args, limit)
	query := fmt.Sprintf(`SELECT l.id::text,l.seq,l.sender,(l.delivered_at AT TIME ZONE $5)::date::text,coalesce(l.topic_summary,''),l.original_text,l.keywords
FROM letters l JOIN threads t ON t.id=l.thread_id %s ORDER BY l.seq DESC LIMIT $%d`, where.String(), len(args))

	var collected []RecalledLetter
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		collected, err = pgx.CollectRows(rows, pgx.RowToStructByPos[RecalledLetter])
		return err
	})
	if err != nil {
		return nil, err
	}
	for i := range collected {
		collected[i].Excerpt = truncateRunes(collected[i].Excerpt, maxRecalledExcerptRunes)
	}
	return capItems(collected, maxRecalledLettersBytes), nil
}

func (j Job) RecallHandler(pool *pgxpool.Pool, zone string) genai.ToolHandler {
	return func(ctx context.Context, name string, args json.RawMessage) (map[string]any, error) {
		switch name {
		case "recall_world_history":
			q, err := letters.ParseRecallQuery(args, false)
			if err != nil {
				return map[string]any{"error": "invalid_query"}, nil
			}
			items, err := j.RecallWorldHistory(ctx, pool, zone, q)
			if err != nil {
				return map[string]any{"error": "unavailable"}, nil
			}
			return map[string]any{"items": items}, nil
		case "recall_our_letters":
			q, err := letters.ParseRecallQuery(args, true)
			if err != nil {
				return map[string]any{"error": "invalid_query"}, nil
			}
			items, err := j.RecallOurLetters(ctx, pool, zone, q)
			if err != nil {
				return map[string]any{"error": "unavailable"}, nil
			}
			return map[string]any{"items": items}, nil
		default:
			return map[string]any{"error": "unknown_tool"}, nil
		}
	}
}
