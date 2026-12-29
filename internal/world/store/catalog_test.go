package store

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/personas"
)

type fakeWorkLookup struct {
	calls atomic.Int32
	fn    func(ctx context.Context, title, category, city string) (WorkEntry, bool, error)
}

func (f *fakeWorkLookup) Lookup(ctx context.Context, title, category, city string) (WorkEntry, bool, error) {
	f.calls.Add(1)
	return f.fn(ctx, title, category, city)
}

func TestCatalogSyncAndCacheHit(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	lookup := &fakeWorkLookup{fn: func(_ context.Context, _, _, _ string) (WorkEntry, bool, error) {
		return WorkEntry{}, false, nil
	}}
	cs := &CatalogStore{Pool: p, Lookup: lookup}
	if err := cs.SyncSeed(ctx, personas.WorkCatalog()); err != nil {
		t.Fatal(err)
	}
	// Upserting seed must not overwrite a row already enriched from an external source.
	if _, err := p.Exec(ctx, `UPDATE works_catalog SET summary='enriched', source='tmdb' WHERE work_id='perfect_days'`); err != nil {
		t.Fatal(err)
	}
	if err := cs.SyncSeed(ctx, personas.WorkCatalog()); err != nil {
		t.Fatal(err)
	}
	entries, err := (Store{Pool: p}).LoadWorksCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if entries["perfect_days"].Source != "tmdb" || entries["perfect_days"].Summary != "enriched" {
		t.Fatalf("seed sync overwrote external entry: %+v", entries["perfect_days"])
	}
	promptCat, err := cs.LoadPromptCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(promptCat["perfect_days"], "enriched") {
		t.Fatalf("prompt catalog missing summary: %q", promptCat["perfect_days"])
	}

	got, found, err := cs.ResolveCandidate(ctx, "Perfect Days", "film", "Tokyo")
	if err != nil || !found || got.ID != "perfect_days" || lookup.calls.Load() != 0 {
		t.Fatalf("expected DB cache hit without lookup call: got=%+v found=%v calls=%d err=%v", got, found, lookup.calls.Load(), err)
	}
}

func TestCatalogResolvePersistsSanitizedEntry(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var seenTitle, seenCity string
	lookup := &fakeWorkLookup{fn: func(_ context.Context, title, category, city string) (WorkEntry, bool, error) {
		seenTitle = title
		seenCity = city
		return WorkEntry{Title: title, Category: category, Summary: "<b>Independent</b> presses gather.", Source: "web"}, true, nil
	}}
	cs := &CatalogStore{Pool: p, Lookup: lookup}
	entry, found, err := cs.ResolveCandidate(ctx, "  Autumn <i>Book</i> Fair  ", "event", "Kyoto\x00")
	if err != nil || !found {
		t.Fatalf("ResolveCandidate failed: found=%v err=%v", found, err)
	}
	if seenTitle != "Autumn Book Fair" || seenCity != "Kyoto" {
		t.Fatalf("unsanitized args sent to lookup: title=%q city=%q", seenTitle, seenCity)
	}
	if entry.Source != "web" || entry.Summary != "Independent presses gather." {
		t.Fatalf("unexpected persisted entry: %+v", entry)
	}
	// Second resolve must hit DB cache without calling Lookup again.
	again, found, err := cs.ResolveCandidate(ctx, "Autumn Book Fair", "event", "Kyoto")
	if err != nil || !found || again.ID != entry.ID || lookup.calls.Load() != 1 {
		t.Fatalf("expected cache hit on second resolve: calls=%d err=%v", lookup.calls.Load(), err)
	}
	// Reject invalid source returned by lookup before hitting DB.
	badLookup := &fakeWorkLookup{fn: func(_ context.Context, title, category, _ string) (WorkEntry, bool, error) {
		return WorkEntry{Title: title, Category: category, Source: "bogus"}, true, nil
	}}
	if _, _, err := (&CatalogStore{Pool: p, Lookup: badLookup}).ResolveCandidate(ctx, "Bad Source Film", "film", ""); err == nil {
		t.Fatal("expected error for invalid source")
	}
	// Enriching many rows must keep LoadPromptCatalog bounded well under the 12,000-byte reply limit.
	for i := range 45 {
		if _, err := p.Exec(ctx, `INSERT INTO works_catalog(work_id,title,category,summary,source) VALUES($1,$2,'film',repeat('가',200),'tmdb')`, "extra_"+string(rune('a'+i/26))+string(rune('a'+i%26)), "Extra Work"); err != nil {
			t.Fatal(err)
		}
	}
	promptCat, err := cs.LoadPromptCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	totalBytes := 0
	for k, v := range promptCat {
		totalBytes += len(k) + len(v) + 8
	}
	if len(promptCat) > maxPromptCatalogRows || totalBytes > maxPromptCatalogBytes {
		t.Fatalf("prompt catalog exceeded bounds: rows=%d bytes=%d", len(promptCat), totalBytes)
	}
}
