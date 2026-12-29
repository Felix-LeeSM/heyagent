package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	workcatalog "github.com/Felix-LeeSM/heyagent/internal/world/catalog"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/Felix-LeeSM/heyagent/personas"
)

var errSettings = errors.New("invalid pen pal configuration")

func penpals(ctx context.Context, mux *http.ServeMux, accounts store.Store) error {
	sheets, err := personas.All()
	if err != nil {
		return err
	}
	if err = public.SeedWorld(ctx, accounts.Pool, time.Now(), sheets); err != nil {
		return err
	}
	catalogStore := &public.CatalogStore{
		Pool: accounts.Pool,
		Lookup: workcatalog.Client{
			TMDBKey:  os.Getenv("HEYAGENT_TMDB_API_KEY"),
			BraveKey: os.Getenv("HEYAGENT_BRAVE_API_KEY"),
		},
	}
	if err = catalogStore.SyncSeed(ctx, personas.WorkCatalog()); err != nil {
		return err
	}
	api := httpapi.API{
		Accounts: accounts,
		Mail:     mail.Store{Pool: accounts.Pool},
		World:    public.Store{Pool: accounts.Pool},
		Budget:   billing.Ledger{Pool: accounts.Pool},
	}
	inbox := httpapi.Mail{API: api, Roster: sheets, Clock: time.Now}
	workerRoster := slices.Clone(sheets)
	worker := mail.Worker{World: public.Worker{Roster: workerRoster, Pool: accounts.Pool, Clock: time.Now}, Catalog: personas.Works(), CatalogStore: catalogStore}
	avatars := map[string]string{}
	assets := map[string]map[string]mail.Asset{}
	if ns := os.Getenv("HEYAGENT_OCI_NAMESPACE"); ns != "" {
		b, e := objectstore.New(ns, os.Getenv("HEYAGENT_OCI_ACCESS_KEY"), os.Getenv("HEYAGENT_OCI_SECRET_KEY"))
		if e != nil {
			return errSettings
		}
		inbox.Storage = objectstore.Store{Bucket: &b, Pool: accounts.Pool}
		worker.Get = b.Get
		go b.Maintain(ctx, accounts.Pool, time.Now)
	}
	if manifest := os.Getenv("HEYAGENT_CATALOG_JSON"); manifest != "" {
		if inbox.Storage.Bucket == nil {
			return errSettings
		}
		specs := make([]photos.CatalogSpec, len(sheets))
		for i, s := range sheets {
			if len(s.PhotoCatalog) != 2 {
				return errSettings
			}
			specs[i] = photos.CatalogSpec{
				PersonaID:     s.PersonaID,
				AvatarPhotoID: s.Profile.AvatarPhotoID,
				PhotoIDs:      [2]string{s.PhotoCatalog[0].PhotoID, s.PhotoCatalog[1].PhotoID},
			}
		}
		validated, e := photos.ValidateCatalog([]byte(manifest), specs)
		if e != nil {
			return errSettings
		}
		avatars = validated.Avatars
		for pid, group := range validated.Attachments {
			assets[pid] = make(map[string]mail.Asset, len(group))
			for id, a := range group {
				assets[pid][id] = mail.Asset{Full: a.Full, Thumb: a.Thumb, Width: a.Width, Height: a.Height}
			}
		}
	} else {
		for i := range workerRoster {
			workerRoster[i].PhotoCatalog = nil
		}
		worker.World.Roster = workerRoster
	}
	inbox.Register(mux)
	languages := map[string]string{}
	for _, s := range sheets {
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	var availableModels []string
	var flexLedger billing.Ledger
	paidFlex := os.Getenv("HEYAGENT_PAID_FLEX") == "1"
	if paidFlex {
		if os.Getenv("HEYAGENT_LOCAL_QWEN_MODEL") != "" || os.Getenv("HEYAGENT_LOCAL_QWEN_URL") != "" {
			return errSettings
		}
		model, key := os.Getenv("HEYAGENT_MODEL"), os.Getenv("GEMINI_API_KEY")
		var rates budget.Rates
		if key == "" || model == "" || json.Unmarshal([]byte(os.Getenv("HEYAGENT_RATES_JSON")), &rates) != nil {
			return errSettings
		}
		if _, ok := rates[model]; !ok {
			return errSettings
		}
		type rankedModel struct {
			id       string
			replyMax int64
		}
		others := make([]rankedModel, 0, len(rates))
		for name, price := range rates {
			if name == "" {
				return errSettings
			}
			if _, err = price.Maximum(false, 4); err != nil {
				return errSettings
			}
			if name == model {
				continue
			}
			replyMax, err := price.Maximum(false, 0)
			if err != nil {
				return errSettings
			}
			others = append(others, rankedModel{id: name, replyMax: replyMax})
		}
		slices.SortFunc(others, func(a, b rankedModel) int {
			if c := cmp.Compare(a.replyMax, b.replyMax); c != 0 {
				return c
			}
			return cmp.Compare(a.id, b.id)
		})
		availableModels = append(availableModels, model)
		for _, item := range others {
			availableModels = append(availableModels, item.id)
		}
		api.Budget.Rates = rates
		worker.World.Model = model
		flexLedger = billing.Ledger{Pool: accounts.Pool, Rates: rates, Reevaluate: worker.ReevaluateBudgetHolds}
		worker.World.Client = gemini.New(flexLedger, key)
	} else if localQwenEnabled() {
		if m := os.Getenv("HEYAGENT_LOCAL_QWEN_MODEL"); m != "" {
			availableModels = append(availableModels, m)
		}
	}
	api.RegisterAudit(mux, sheets, paidFlex || localQwenEnabled(), availableModels...)
	api.RegisterAlerts(mux)
	api.RegisterNotes(mux, languages)
	httpapi.Media{API: api, Avatars: avatars, Get: worker.Get}.Register(mux)

	go func(worker mail.Worker) {
		ticks := time.NewTicker(5 * time.Second)
		defer ticks.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks.C:
				_ = worker.Deliver(ctx, assets)
			}
		}
	}(worker)
	if !paidFlex {
		started, err := startLocalQwen(ctx, mux, api, billing.Ledger{Pool: accounts.Pool}, worker)
		if err != nil {
			return err
		}
		if started {
			return nil
		}
		httpapi.Controls{API: api, Ledger: billing.Ledger{Pool: accounts.Pool}, Worker: worker}.Register(mux)
		return nil
	}
	httpapi.Controls{API: api, Ledger: flexLedger, Worker: worker}.Register(mux)
	go flexLedger.Maintain(ctx)
	go worker.World.Run(ctx)
	for range 2 {
		go worker.Run(ctx)
	}
	return nil
}
