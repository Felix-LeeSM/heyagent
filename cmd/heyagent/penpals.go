package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/Felix-LeeSM/heyagent/personas"
)

var errSettings = errors.New("invalid pen pal configuration")

func penpals(ctx context.Context, mux *http.ServeMux, accounts store.Store) error {
	sheets, err := personas.All()
	if err != nil {
		return err
	}
	if err = db.SeedWorld(ctx, accounts.Pool, time.Now(), sheets); err != nil {
		return err
	}
	api := httpapi.API{Accounts: accounts}
	inbox := httpapi.Mail{API: api, Roster: sheets, Clock: time.Now}
	worker := mail.Worker{World: public.Worker{Roster: sheets, Pool: accounts.Pool, Clock: time.Now}, Catalog: personas.Works()}
	avatars := map[string]string{}
	assets := map[string]map[string]mail.Asset{}
	keyPattern := regexp.MustCompile(`^[a-f0-9]{64}\.jpg$`)
	if ns := os.Getenv("HEYAGENT_OCI_NAMESPACE"); ns != "" {
		b, e := objectstore.New(ns, os.Getenv("HEYAGENT_OCI_ACCESS_KEY"), os.Getenv("HEYAGENT_OCI_SECRET_KEY"))
		if e != nil {
			return errSettings
		}
		inbox.Bucket = &b
		worker.Get = b.Get
		go b.Maintain(ctx, accounts.Pool, time.Now)
	}
	if manifest := os.Getenv("HEYAGENT_CATALOG_JSON"); manifest != "" {
		var photos map[string]objectstore.Static
		if inbox.Bucket == nil || json.Unmarshal([]byte(manifest), &photos) != nil || len(photos) != 48 {
			return errSettings
		}
		for _, s := range sheets {
			assets[s.PersonaID] = map[string]mail.Asset{}
			for i, id := range []string{s.Profile.AvatarPhotoID, s.PhotoCatalog[0].PhotoID, s.PhotoCatalog[1].PhotoID} {
				a := photos[id]
				prefix := "personas/" + s.PersonaID + "/" + id + "/"
				if !validPath(prefix, a.Full, keyPattern) || !validPath(prefix, a.Thumb, keyPattern) || min(a.Width, a.Height) < 1 || max(a.Width, a.Height) > 800 {
					return errSettings
				}
				if i == 0 {
					avatars[s.PersonaID] = a.Full
					if a.Width != 400 || a.Height != 400 {
						return errSettings
					}

				} else {
					assets[s.PersonaID][id] = mail.Asset{Full: a.Full, Thumb: a.Thumb, Width: a.Width, Height: a.Height}
				}
			}
		}
	} else {
		for i := range worker.World.Roster {
			worker.World.Roster[i].PhotoCatalog = nil
		}
	}
	inbox.Register(mux)
	languages := map[string]string{}
	for _, s := range sheets {
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	api.RegisterAudit(mux, sheets, os.Getenv("HEYAGENT_PAID_FLEX") == "1")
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
	if os.Getenv("HEYAGENT_PAID_FLEX") != "1" {
		httpapi.Controls{API: api, Ledger: billing.Ledger{Pool: accounts.Pool}, Worker: worker}.Register(mux)
		return nil
	}
	model, key := os.Getenv("HEYAGENT_MODEL"), os.Getenv("GEMINI_API_KEY")
	var rates budget.Rates
	if key == "" || model == "" || json.Unmarshal([]byte(os.Getenv("HEYAGENT_RATES_JSON")), &rates) != nil {
		return errSettings
	}
	if _, err = rates[model].Maximum(false, 4); err != nil {
		return errSettings
	}
	worker.World.Model = model
	ledger := billing.Ledger{Pool: accounts.Pool, Rates: rates, SelectInput: worker.SelectInput}
	worker.World.Client = gemini.New(ledger, key)
	httpapi.Controls{API: api, Ledger: ledger, Worker: worker}.Register(mux)
	go ledger.Maintain(ctx)
	go worker.World.Run(ctx)
	for range 2 {
		go worker.Run(ctx)
	}
	return nil
}

func validPath(prefix, key string, pattern *regexp.Regexp) bool {
	return len(key) > len(prefix) && key[:len(prefix)] == prefix && pattern.MatchString(key[len(prefix):])
}
