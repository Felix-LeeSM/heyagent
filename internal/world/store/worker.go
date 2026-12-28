package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct {
	Pool   *pgxpool.Pool
	Client genai.Client
	Model  string
	Roster []persona.Sheet
	Clock  func() time.Time
}

var ErrUnavailable = errors.New("world not due")

func koreanWeekday(d time.Weekday) string {
	switch d {
	case time.Sunday:
		return "일요일"
	case time.Monday:
		return "월요일"
	case time.Tuesday:
		return "화요일"
	case time.Wednesday:
		return "수요일"
	case time.Thursday:
		return "목요일"
	case time.Friday:
		return "금요일"
	case time.Saturday:
		return "토요일"
	default:
		return ""
	}
}

func densityHint(kind string) string {
	switch kind {
	case "goal_progress_or_hiccup":
		return "개인 목표의 작은 진전이나 변수"
	case "social_or_local_happening":
		return "지인과의 짧은 만남이나 동네의 작은 일"
	default:
		return "평범한 일상의 작은 변주"
	}
}

type run struct {
	world.Tick
	tags                              []string
	id, date, density, prompt, reason string
	version                           int64
}

func (w Worker) prepare(ctx context.Context, i int, mode string, now time.Time) (run, error) {
	var r run
	s := w.Roster[i]
	r.id = s.PersonaID
	loc, err := time.LoadLocation(s.Profile.TimeZone)
	if err != nil {
		return r, err
	}
	r.date = now.In(loc).Format(time.DateOnly)
	err = pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		var status, goal, anchors string
		var retry, lease, lastInteraction *time.Time
		if err := tx.QueryRow(ctx, `SELECT status,attempt_count,next_tick_at,next_attempt_at,lease_until,lease_generation,pending_catchup,version,current_status,coalesce(active_goal_note,''),daily_anchors::text,last_interaction_at
 FROM persona_world_state WHERE persona_id=$1 FOR UPDATE`, r.id).Scan(&r.Status, &r.Attempts, &r.Next, &retry, &lease, &r.Generation, &r.Catchup, &r.version, &status, &goal, &anchors, &lastInteraction); err != nil {
			return err
		}
		if retry != nil {
			r.Retry = *retry
		}
		if lease != nil {
			r.Lease = *lease
		}
		if lastInteraction != nil {
			r.LastInteraction = *lastInteraction
		}
		var scheduler world.Scheduler
		var last *time.Time
		if err := tx.QueryRow(ctx, "SELECT world_scheduler_state,last_user_active_at FROM app_settings").Scan(&scheduler.State, &last); err != nil {
			return err
		}
		if last != nil {
			scheduler.Last = *last
		}
		scheduler.People = make([]world.Tick, len(w.Roster))
		claimTick := r.Tick
		manualDormant := false
		if mode == "manual" {
			if claimTick.Next.After(now) {
				claimTick.Next = now
			}
			if world.DecayTier(now, claimTick.LastInteraction) == "dormant" {
				manualDormant = true
				claimTick.LastInteraction = now
			}
		} else if mode == "catchup" && claimTick.LastInteraction.IsZero() {
			claimTick.LastInteraction = now
		}
		scheduler.People[i] = claimTick
		t, ok := scheduler.Claim(now, i)
		if !ok || mode == "catchup" && (!t.Catchup || t.Status == "retrying") {
			return ErrUnavailable
		}
		// Never let a failed manual tick on a dormant persona arm background paid retries.
		if manualDormant {
			t.Catchup = false
		}
		t.LastInteraction = r.LastInteraction
		r.Tick = t
		r.reason = "world_tick_regular"
		if t.Catchup {
			r.reason = "world_tick_catchup"
		}
		if mode == "manual" {
			r.reason = "world_tick_manual"
		}
		events, err := Snapshot(ctx, tx, r.id, now)
		if err != nil {
			return err
		}
		if err = tx.QueryRow(ctx, "SELECT version FROM persona_world_state WHERE persona_id=$1", r.id).Scan(&r.version); err != nil {
			return err
		}
		r.density = world.DensityForSlot(now.Unix()/302400, s.DensitySeed)
		for _, photo := range s.PhotoCatalog {
			r.tags = append(r.tags, photo.EpisodeTags...)
		}
		rows, err := tx.Query(ctx, "SELECT occurred_on::text, summary FROM persona_episodes WHERE persona_id=$1 ORDER BY seq DESC LIMIT 4", r.id)
		if err != nil {
			return err
		}
		type recentEpisode struct{ date, summary string }
		recent, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (recentEpisode, error) {
			var e recentEpisode
			return e, row.Scan(&e.date, &e.summary)
		})
		if err != nil {
			return err
		}
		decayHint := ""
		if tier := world.DecayTier(now, r.LastInteraction); tier != "active" {
			decayHint = " 장기 근황 모드: 사소한 식사·출근길 반복은 줄이고 계절 변화·목표 진전·굵직한 사건 위주로 요약할 것."
		}
		base := fmt.Sprintf("모든 문장은 한국어로 작성. 모든 필드 비우지 말고 글자 수 엄수 JSON 반환: current_status(짧은 구 15자 이내), active_goal_note(한 문장 45자 이내), episode_summary(2문장 110자 이내), daily_anchors{meal_note, commute_note, small_detail}(각 20자 이내), photo_tag(%v 중 하나 또는 null). 추천인 추측 금지. 거주지·직업·성격은 유지하되 이전 상태·daily_anchors·최근 에피소드 문구를 복사하지 말고 현지 날짜·계절·요일·오늘 흐름에 맞춰 식사·동선·작은 관찰과 사건을 새롭게 바꿀 것.%s 현지 날짜 %s %s. 공백 요약 %t. 오늘 흐름: %s. 이전 상태 %s %s %s.\n%s", r.tags, decayHint, r.date, koreanWeekday(now.In(loc).Weekday()), t.Catchup, densityHint(r.density), status, goal, anchors, s.WorldPrompt())
		r.prompt = base
		remaining := 4000 - len(r.prompt)
		var kept []string
		for _, e := range recent {
			line := fmt.Sprintf("\n최근 에피소드 %s: %s", e.date, e.summary)
			if len(line) > remaining {
				break
			}
			remaining -= len(line)
			kept = append(kept, line)
		}
		for j := len(kept) - 1; j >= 0; j-- {
			r.prompt += kept[j]
		}
		for _, event := range events {
			line := fmt.Sprintf("\n%v", event)
			if len(r.prompt)+len(line) > 4000 {
				break
			}
			r.prompt += line
		}
		return nil
	})
	return r, err
}

func (w Worker) Tick(ctx context.Context, i int, mode string) error {
	if i < 0 || i >= len(w.Roster) {
		return ErrUnavailable
	}
	now := w.Clock()
	r, err := w.prepare(ctx, i, mode, now)
	if err != nil {
		return err
	}
	claimed := false
	claim := func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE persona_world_state SET lease_until=$4::timestamptz+interval '3 minutes',lease_generation=$2,pending_catchup=$3
 WHERE persona_id=$1 AND lease_generation=$2::bigint-1 AND version=$5 AND status!='paused'
 AND EXISTS (SELECT FROM app_settings WHERE world_scheduler_state='active' AND last_user_active_at>$4::timestamptz-interval '14 days')`, r.id, r.Generation, r.Catchup, now, r.version)
		if err != nil || tag.RowsAffected() != 1 {
			return ErrUnavailable
		}
		claimed = true
		return nil
	}
	if len(r.prompt) > 4000 {
		r.Attempts = 3
		return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
			if err := claim(tx); err != nil {
				return err
			}
			return r.finish(ctx, tx, i, len(w.Roster), now, world.Scene{}, world.ErrCodeContextOverflow)
		})
	}
	bounded, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	data, err := w.Client.GenerateWith(bounded, genai.Request{Text: r.prompt, Call: store.Call{World: true, Catchup: r.Catchup, Persona: r.id, Model: w.Model, Reason: r.reason, Ref: r.Generation, Attempt: r.Attempts + 1}}, claim)
	if !claimed {
		return err
	}
	if err != nil && !errors.Is(err, genai.ErrTemporary) && !errors.Is(err, genai.ErrResponse) && !errors.Is(err, genai.ErrConfig) {
		return err
	}
	var out world.Scene
	var code world.ErrorCode
	if err != nil || json.Unmarshal(data, &out) != nil || !out.Valid() {
		code = world.ErrCodeWorld
	}
	if !slices.Contains(r.tags, out.Tag) {
		out.Tag = ""
	}
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	saveErr := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		var version int64
		if e := tx.QueryRow(ctx, "SELECT version FROM persona_world_state WHERE persona_id=$1 AND lease_generation=$2 FOR UPDATE", r.id, r.Generation).Scan(&version); e != nil {
			return ErrUnavailable
		}
		if version != r.version {
			code = world.ErrCodeWorldConflict
			r.version = version
		}
		return r.finish(ctx, tx, i, len(w.Roster), w.Clock(), out, code)
	})
	if saveErr != nil {
		return saveErr
	}
	if code != "" {
		return genai.ErrResponse
	}
	return nil
}

func (r run) finish(ctx context.Context, tx pgx.Tx, i, total int, at time.Time, out world.Scene, code world.ErrorCode) error {
	t := r.FinishFor(at, i, total, code == "")
	if code != "" && world.DecayTier(at, r.LastInteraction) == "dormant" && !t.Catchup {
		t.Status = "error"
		t.Attempts = 0
		t.Retry = time.Time{}
	}
	var retry *time.Time
	if !t.Retry.IsZero() {
		retry = &t.Retry
	}
	tag, err := tx.Exec(ctx, `UPDATE persona_world_state SET lease_until=NULL,status=$3,attempt_count=$4,next_tick_at=$5,next_attempt_at=$6,pending_catchup=$7,last_error_code=nullif($8,'')
WHERE persona_id=$1 AND lease_generation=$2 AND lease_until>$9 AND status!='paused' AND version=$10`, r.id, r.Generation, t.Status, t.Attempts, t.Next, retry, t.Catchup, string(code), at, r.version)
	if err != nil || tag.RowsAffected() != 1 {
		return ErrUnavailable
	}
	if code != "" {
		return nil
	}
	_, err = tx.Exec(ctx, `UPDATE persona_world_state SET version=version+1,local_date=$2,current_status=$3,active_goal_note=$4,daily_anchors=$5 WHERE persona_id=$1`, r.id, r.date, out.Status, out.Goal, map[string]string{"meal_note": out.Daily.Meal, "commute_note": out.Daily.Commute, "small_detail": out.Daily.Detail})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO persona_episodes(persona_id,seq,occurred_on,density_kind,summary,photo_tag) VALUES($1,$2,$3,$4,$5,nullif($6,''))`, r.id, r.version+1, r.date, r.density, out.Episode, out.Tag)
	if err != nil {
		return err
	}
	// Keep the latest 12 episodes plus all older major milestones; prune stale routine entries.
	_, err = tx.Exec(ctx, `DELETE FROM persona_episodes
WHERE persona_id=$1 AND density_kind='routine_variation'
AND seq NOT IN (SELECT seq FROM persona_episodes WHERE persona_id=$1 ORDER BY seq DESC LIMIT 12)`, r.id)
	return err
}

func (w Worker) Run(ctx context.Context) {
	ids := make(Population, len(w.Roster))
	for i, s := range w.Roster {
		ids[i] = s.PersonaID
	}
	ticks := time.NewTicker(time.Minute)
	defer ticks.Stop()
	for {
		if ids.Sync(ctx, w.Pool, w.Clock(), false) == nil {
			for i := range ids {
				if ctx.Err() != nil {
					return
				}
				if err := w.Tick(ctx, i, "regular"); !errors.Is(err, ErrUnavailable) {
					select {
					case <-time.After(time.Second):
					case <-ctx.Done():
						return
					}
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}
