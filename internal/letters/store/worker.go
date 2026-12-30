package store

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/Felix-LeeSM/heyagent/internal/world/catalog"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/jackc/pgx/v5"
)

type Worker struct {
	Commentary     genai.Client
	CatchupTimeout time.Duration
	World          public.Worker
	Catalog        public.Catalog
	CatalogStore   *public.CatalogStore
	Get            func(context.Context, string) ([]byte, error)
}

func (w Worker) effectiveCatalogTx(ctx context.Context, tx pgx.Tx) (public.Catalog, error) {
	out := make(public.Catalog, len(w.Catalog))
	maps.Copy(out, w.Catalog)
	if w.CatalogStore != nil {
		dbCat, err := w.CatalogStore.LoadPromptCatalogTx(ctx, tx)
		if err != nil {
			return nil, err
		}
		maps.Copy(out, dbCat)
	}
	return out, nil
}

func (w Worker) index(id string) int {
	for i, s := range w.World.Roster {
		if id != "" && s.PersonaID == id {
			return i
		}
	}
	return -1
}

func (w Worker) SelectInput(ctx context.Context, tx pgx.Tx, id int64) (string, int, error) {
	j := Job{ID: id, Written: w.World.Clock()}
	err := tx.QueryRow(ctx, "SELECT t.id,t.user_id,t.persona_id FROM reply_jobs j JOIN threads t ON t.id=j.thread_id WHERE j.id=$1", id).Scan(&j.Thread, &j.User, &j.Persona)
	if err != nil {
		return "", 0, err
	}
	i := w.index(j.Persona)
	if i < 0 {
		return "", 0, letters.ErrOverflow
	}
	effCatalog, err := w.effectiveCatalogTx(ctx, tx)
	if err != nil {
		return "", 0, err
	}
	b, err := j.build(ctx, tx, w.World.Roster[i], effCatalog)
	return billing.ModelForTx(ctx, tx, "reply", w.World.Model), len(b.Keys), err
}

func (w Worker) Once(ctx context.Context) error {
	p := w.World.Pool
	if _, err := p.Exec(ctx, "UPDATE reply_jobs SET status='scheduled',lease_until=NULL,lease_generation=lease_generation+1 WHERE status='generating' AND lease_until<=now() AND draft_payload IS NOT NULL"); err != nil {
		return err
	}
	j, err := Claim(ctx, p, w.World.Clock())
	if err != nil {
		return err
	}
	i := w.index(j.Persona)
	if i < 0 {
		return j.Fail(ctx, p, letters.ErrOverflow)
	}
	timeout := w.CatchupTimeout
	if timeout <= 0 || timeout > 25*time.Second {
		timeout = 25 * time.Second
	}
	limited, cancel := context.WithTimeout(ctx, timeout)
	_ = w.World.Tick(limited, i, "catchup")
	cancel()
	bounded, stop := context.WithTimeout(ctx, 130*time.Second)
	defer stop()
	err = w.generate(bounded, j, i)
	if err != nil && !errors.Is(err, ErrLost) {
		if e := j.Fail(ctx, p, err); e != nil {
			return e
		}
	}
	return err
}

func (w Worker) generate(ctx context.Context, j Job, i int) error {
	p := w.World.Pool
	s := w.World.Roster[i]
	eff, _, err := (public.Store{Pool: p}).EffectiveSheet(ctx, s)
	if err != nil {
		return err
	}
	s = eff
	var effCatalog public.Catalog
	var b bundle
	activeModel := w.World.Model
	err = pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		if err := public.Settle(ctx, tx, j.Persona, w.World.Clock()); err != nil {
			return err
		}
		if err := j.lock(ctx, tx); err != nil {
			return err
		}
		j.Written = w.World.Clock()
		if _, err := tx.Exec(ctx, "UPDATE reply_jobs SET actual_written_at=$3 WHERE id=$1 AND lease_generation=$2 AND status='generating'", j.ID, j.Generation, j.Written); err != nil {
			return err
		}
		activeModel = billing.ModelForTx(ctx, tx, "reply", w.World.Model)
		var e error
		effCatalog, e = w.effectiveCatalogTx(ctx, tx)
		if e != nil {
			return e
		}
		b, e = j.build(ctx, tx, s, effCatalog)
		return e
	})
	if err != nil {
		return err
	}
	zone := s.Profile.TimeZone
	if zone == "" {
		zone = "UTC"
	}
	req := genai.Request{
		Text:           b.Text,
		Tools:          RecallToolDefs(),
		HandleTool:     j.RecallHandler(p, zone),
		MaxToolRounds:  2,
		ResponseSchema: letters.ReplyResponseSchema(),
		Call:           billing.Call{Persona: j.Persona, Thread: j.Thread, User: j.User, Ref: j.ID, Model: activeModel, Attempt: j.Attempt + 1, Photos: len(b.Keys), Reason: "user_letter_reply"},
	}
	if j.Attempt > 0 {
		req.Call.Reason = "user_letter_reply_retry"
	}
	for _, key := range b.Keys {
		if w.Get == nil {
			return genai.ErrConfig
		}
		image, e := w.Get(ctx, key)
		if e != nil {
			return e
		}
		req.Images = append(req.Images, image)
	}
	raw, err := w.World.Client.GenerateWith(ctx, req, func(tx pgx.Tx) error { return j.Read(ctx, tx, b.IDs) })
	if err != nil {
		return err
	}
	reply, err := b.Scope.Parse(raw)
	if err != nil {
		return err
	}
	reply.Candidates = publicCandidates(reply.Candidates)
	if w.CatalogStore != nil && len(reply.Candidates) > 0 && len(reply.Works) < 2 {
		// Best-effort lookup: skip if <5s remain so final scheduled save keeps deadline headroom.
		lookupLimit := 45 * time.Second
		if dl, ok := ctx.Deadline(); ok {
			headroom := dl.Sub(w.World.Clock()) - 5*time.Second
			if headroom <= 0 {
				lookupLimit = 0
			} else if headroom < lookupLimit {
				lookupLimit = headroom
			}
		}
		if lookupLimit > 0 {
			lookupCtx, stopLookup := context.WithTimeout(ctx, lookupLimit)
			resolver := *w.CatalogStore
			if w.Commentary != nil {
				var missing []catalog.Work
				for _, cand := range reply.Candidates {
					if cand.Category == "event" {
						continue
					}
					if _, hit, e := resolver.ResolveCandidate(lookupCtx, cand.Title, cand.Category, ""); e == nil && !hit {
						missing = append(missing, catalog.Work{Title: cand.Title, Category: cand.Category})
					}
				}
				commentaryModel := billing.ModelForTx(lookupCtx, p, "search", activeModel)
				client := catalog.Client{Model: w.Commentary, Call: billing.Call{Reason: "work_commentary", Persona: j.Persona, Thread: j.Thread, User: j.User, Ref: j.ID, Model: commentaryModel, Attempt: 1}, Claim: func(tx pgx.Tx) error { return j.lock(lookupCtx, tx) }}
				resolver.Lookup = client.Describe(lookupCtx, missing)
			}
			for _, cand := range reply.Candidates {
				if len(reply.Works) >= 2 {
					break
				}
				entry, found, lookupErr := resolver.ResolveCandidate(lookupCtx, cand.Title, cand.Category, cand.City)
				if lookupErr != nil || !found {
					continue
				}
				effCatalog[entry.ID] = entry.Title + " · " + entry.Category
				if !slices.Contains(reply.Works, entry.ID) {
					reply.Works = append(reply.Works, entry.ID)
				}
			}
			stopLookup()
		}
	}
	return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		if err := effCatalog.Recommend(ctx, tx, j.Persona, reply.Works, j.Written); err != nil {
			return err
		}
		if err := j.lock(ctx, tx); err != nil {
			return err
		}
		draft, err := json.Marshal(reply)
		if err != nil {
			return err
		}
		due := world.Delivery(j.Written, time.Time{}, s.Profile.DistanceKm)
		_, err = tx.Exec(ctx, `UPDATE reply_jobs SET status='scheduled',draft_payload=$3,deliver_at=greatest(deliver_at,$4),lease_until=NULL,last_error_code=NULL WHERE id=$1 AND status='generating' AND lease_generation=$2`, j.ID, j.Generation, draft, due)
		return err
	})
}

func (w Worker) Run(ctx context.Context) {
	ticks := time.NewTicker(10 * time.Second)
	defer ticks.Stop()
	for {
		_ = w.Once(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}
