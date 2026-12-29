package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
)

var ErrInvalid = errors.New("invalid world update")

func hasNul(vals ...string) bool {
	for _, v := range vals {
		if strings.ContainsRune(v, '\x00') {
			return true
		}
	}
	return false
}

func (s Store) UpdateScene(ctx context.Context, personaID, headline string, goal *string, anchors AdminAnchors) error {
	h := strings.TrimSpace(headline)
	if h == "" || utf8.RuneCountInString(h) > 25 || hasNul(h) {
		return ErrInvalid
	}
	var goalVal *string
	if goal != nil {
		trimmed := strings.TrimSpace(*goal)
		if utf8.RuneCountInString(trimmed) > 80 || hasNul(trimmed) {
			return ErrInvalid
		}
		if trimmed != "" {
			goalVal = &trimmed
		}
	}
	meal := strings.TrimSpace(anchors.Meal)
	commute := strings.TrimSpace(anchors.Commute)
	detail := strings.TrimSpace(anchors.Detail)
	if utf8.RuneCountInString(meal) > 40 || utf8.RuneCountInString(commute) > 40 || utf8.RuneCountInString(detail) > 40 || hasNul(meal, commute, detail) {
		return ErrInvalid
	}
	payload, err := json.Marshal(map[string]string{
		"meal_note":    meal,
		"commute_note": commute,
		"small_detail": detail,
	})
	if err != nil {
		return err
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE persona_world_state
SET current_status=$2, active_goal_note=$3, daily_anchors=$4::jsonb, version=version+1
WHERE persona_id=$1`, personaID, h, goalVal, string(payload))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s Store) UpdateSeasonDigests(ctx context.Context, personaID string, digests []world.SeasonDigest) error {
	if len(digests) > 4 {
		return ErrInvalid
	}
	clean := make([]world.SeasonDigest, 0, len(digests))
	for _, d := range digests {
		season := strings.TrimSpace(d.Season)
		summary := strings.TrimSpace(d.Summary)
		if season == "" || summary == "" || utf8.RuneCountInString(season) > 40 || utf8.RuneCountInString(summary) > 240 || hasNul(season, summary) {
			return ErrInvalid
		}
		clean = append(clean, world.SeasonDigest{Season: season, Summary: summary})
	}
	payload, err := json.Marshal(clean)
	if err != nil {
		return err
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE persona_world_state
SET season_digests=$2::jsonb, version=version+1
WHERE persona_id=$1`, personaID, string(payload))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s Store) UpdateEpisode(ctx context.Context, personaID string, seq int64, summary string, milestone *string, keywords []string) error {
	text := strings.TrimSpace(summary)
	if seq <= 0 || text == "" || utf8.RuneCountInString(text) > 300 || hasNul(text) {
		return ErrInvalid
	}
	var mVal *string
	if milestone != nil {
		trimmed := strings.TrimSpace(*milestone)
		if utf8.RuneCountInString(trimmed) > 100 || hasNul(trimmed) {
			return ErrInvalid
		}
		if trimmed != "" {
			mVal = &trimmed
		}
	}
	for _, kw := range keywords {
		if hasNul(kw) {
			return ErrInvalid
		}
	}
	normKW := world.NormalizeKeywords(keywords)
	if normKW == nil {
		normKW = []string{}
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE persona_episodes
SET summary=$3, milestone_note=$4, keywords=$5
WHERE persona_id=$1 AND seq=$2`, personaID, seq, text, mVal, normKW)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s Store) DeleteEpisode(ctx context.Context, personaID string, seq int64) error {
	if seq <= 0 {
		return ErrInvalid
	}
	tag, err := s.Pool.Exec(ctx, `DELETE FROM persona_episodes WHERE persona_id=$1 AND seq=$2`, personaID, seq)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s Store) GetOverride(ctx context.Context, personaID string) (persona.OverridePatch, bool, error) {
	return getOverride(ctx, s.Pool, personaID)
}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func getOverride(ctx context.Context, q queryRower, personaID string) (persona.OverridePatch, bool, error) {
	var raw string
	err := q.QueryRow(ctx, `SELECT patch::text FROM persona_overrides WHERE persona_id=$1`, personaID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return persona.OverridePatch{}, false, nil
	}
	if err != nil {
		return persona.OverridePatch{}, false, err
	}
	var patch persona.OverridePatch
	if err := json.Unmarshal([]byte(raw), &patch); err != nil {
		return persona.OverridePatch{}, false, err
	}
	return patch, true, nil
}

func (s Store) ListOverrides(ctx context.Context) (map[string]persona.OverridePatch, error) {
	rows, err := s.Pool.Query(ctx, `SELECT persona_id, patch::text FROM persona_overrides`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]persona.OverridePatch)
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var patch persona.OverridePatch
		if err := json.Unmarshal([]byte(raw), &patch); err != nil {
			return nil, err
		}
		out[id] = patch
	}
	return out, rows.Err()
}

func (s Store) UpsertOverride(ctx context.Context, base persona.Sheet, patch persona.OverridePatch) (persona.Sheet, error) {
	merged, err := base.ApplyOverride(patch)
	if err != nil {
		return persona.Sheet{}, ErrInvalid
	}
	raw, err := json.Marshal(patch)
	if err != nil {
		return persona.Sheet{}, err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO persona_overrides(persona_id, patch, updated_at)
VALUES($1, $2::jsonb, now())
ON CONFLICT (persona_id) DO UPDATE SET patch=EXCLUDED.patch, updated_at=now()`, base.PersonaID, string(raw))
	if err != nil {
		return persona.Sheet{}, err
	}
	return merged, nil
}

func (s Store) DeleteOverride(ctx context.Context, personaID string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM persona_overrides WHERE persona_id=$1`, personaID)
	return err
}

func (s Store) EffectiveSheet(ctx context.Context, base persona.Sheet) (persona.Sheet, bool, error) {
	return effectiveSheetWith(ctx, s.Pool, base)
}

func EffectiveSheetTx(ctx context.Context, tx pgx.Tx, base persona.Sheet) (persona.Sheet, bool, error) {
	return effectiveSheetWith(ctx, tx, base)
}

func effectiveSheetWith(ctx context.Context, q queryRower, base persona.Sheet) (persona.Sheet, bool, error) {
	patch, ok, err := getOverride(ctx, q, base.PersonaID)
	if err != nil || !ok {
		return base, false, err
	}
	merged, err := base.ApplyOverride(patch)
	if err != nil {
		return base, false, err
	}
	return merged, true, nil
}
