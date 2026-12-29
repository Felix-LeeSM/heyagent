package store

import (
	"context"
	"errors"
	"strings"

	"github.com/Felix-LeeSM/heyagent/internal/world"
	"github.com/Felix-LeeSM/heyagent/personas"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WorkEntry struct {
	ID          string
	Title       string
	Category    string
	Summary     string
	EventPeriod string
	Source      string
}

// WorkLookup resolves sanitized {title, category, city} externally without giving store packages net/http access.
type WorkLookup interface {
	Lookup(ctx context.Context, title, category, city string) (WorkEntry, bool, error)
}

type CatalogStore struct {
	Pool   *pgxpool.Pool
	Lookup WorkLookup
}

func (c *CatalogStore) SyncSeed(ctx context.Context, seed map[string]personas.Work) error {
	if c == nil || c.Pool == nil || len(seed) == 0 {
		return nil
	}
	return pgx.BeginFunc(ctx, c.Pool, func(tx pgx.Tx) error {
		for _, w := range seed {
			if !world.ValidWorkCategory(w.Category) || strings.TrimSpace(w.ID) == "" || strings.TrimSpace(w.Title) == "" {
				continue
			}
			_, err := tx.Exec(ctx, `INSERT INTO works_catalog(work_id,title,category,summary,event_period,source,fetched_at)
VALUES($1,$2,$3,'','','seed',now())
ON CONFLICT (work_id) DO UPDATE SET title=EXCLUDED.title,category=EXCLUDED.category
WHERE works_catalog.source='seed'`, w.ID, w.Title, w.Category)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s Store) LoadWorksCatalog(ctx context.Context) (map[string]WorkEntry, error) {
	if s.Pool == nil {
		return map[string]WorkEntry{}, nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT work_id,title,category,summary,event_period,source FROM works_catalog`)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[WorkEntry])
	if err != nil {
		return nil, err
	}
	out := make(map[string]WorkEntry, len(items))
	for _, item := range items {
		out[item.ID] = item
	}
	return out, nil
}

const (
	// Cap prompt catalog so enriched summaries never push replies past the 12,000-byte context limit.
	maxPromptCatalogRows  = 32
	maxPromptCatalogBytes = 1800
	maxPromptSummaryRunes = 80
)

func (c *CatalogStore) LoadPromptCatalog(ctx context.Context) (Catalog, error) {
	if c == nil || c.Pool == nil {
		return nil, nil
	}
	return c.LoadPromptCatalogTx(ctx, c.Pool)
}

type rowQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// LoadPromptCatalogTx reads a bounded prompt catalog on the caller's transaction to avoid extra pool connections under lock.
func (c *CatalogStore) LoadPromptCatalogTx(ctx context.Context, q rowQuerier) (Catalog, error) {
	if c == nil || q == nil {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT work_id,title,category,summary,event_period,source
FROM works_catalog
ORDER BY CASE WHEN source='seed' THEN 0 ELSE 1 END, fetched_at DESC, work_id ASC
LIMIT $1`, maxPromptCatalogRows)
	if err != nil {
		return nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[WorkEntry])
	if err != nil {
		return nil, err
	}
	out := make(Catalog, len(items))
	used := 0
	for _, e := range items {
		line := e.Title + " · " + e.Category
		if summary := world.TruncateRunes(strings.TrimSpace(e.Summary), maxPromptSummaryRunes); summary != "" {
			line += " — " + summary
		}
		cost := len(e.ID) + len(line) + 8
		if len(out) > 0 && used+cost > maxPromptCatalogBytes {
			break
		}
		out[e.ID] = line
		used += cost
	}
	return out, nil
}

func (c *CatalogStore) findCached(ctx context.Context, workID, title, category string) (WorkEntry, bool, error) {
	var e WorkEntry
	err := c.Pool.QueryRow(ctx, `SELECT work_id,title,category,summary,event_period,source
FROM works_catalog
WHERE work_id=$1 OR (lower(title)=lower($2) AND category=$3)
ORDER BY CASE WHEN work_id=$1 THEN 0 ELSE 1 END
LIMIT 1`, workID, title, category).Scan(&e.ID, &e.Title, &e.Category, &e.Summary, &e.EventPeriod, &e.Source)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkEntry{}, false, nil
	}
	if err != nil {
		return WorkEntry{}, false, err
	}
	return e, true, nil
}

// ResolveCandidate returns a cached or newly looked-up catalog entry.
// Privacy invariant: only sanitized {title, city} are sent to external APIs, never letter text or user identity.
func (c *CatalogStore) ResolveCandidate(ctx context.Context, title, category, city string) (WorkEntry, bool, error) {
	if c == nil || c.Pool == nil {
		return WorkEntry{}, false, nil
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	cleanTitle := world.SanitizeWorkQuery(title, 100)
	cleanCity := world.SanitizeWorkQuery(city, 40)
	if !world.ValidWorkCategory(cat) || cleanTitle == "" {
		return WorkEntry{}, false, nil
	}
	workID := world.NormalizeWorkID(cat, cleanTitle)
	if cached, hit, err := c.findCached(ctx, workID, cleanTitle, cat); err != nil {
		return WorkEntry{}, false, err
	} else if hit {
		return cached, true, nil
	}
	if c.Lookup == nil {
		return WorkEntry{}, false, nil
	}
	entry, found, err := c.Lookup.Lookup(ctx, cleanTitle, cat, cleanCity)
	if err != nil || !found {
		return WorkEntry{}, false, err
	}
	if !world.ValidWorkSource(entry.Source) {
		return WorkEntry{}, false, errors.New("invalid work source")
	}
	entry.ID = workID
	entry.Category = cat
	entry.Title = world.SanitizeWorkQuery(entry.Title, 120)
	if entry.Title == "" {
		entry.Title = cleanTitle
	}
	entry.Summary = world.SanitizeWorkQuery(entry.Summary, 280)
	entry.EventPeriod = world.SanitizeWorkQuery(entry.EventPeriod, 60)

	_, err = c.Pool.Exec(ctx, `INSERT INTO works_catalog(work_id,title,category,summary,event_period,source,fetched_at)
VALUES($1,$2,$3,$4,$5,$6,now())
ON CONFLICT (work_id) DO UPDATE SET title=EXCLUDED.title,summary=EXCLUDED.summary,event_period=EXCLUDED.event_period,source=EXCLUDED.source,fetched_at=now()`,
		entry.ID, entry.Title, entry.Category, entry.Summary, entry.EventPeriod, entry.Source)
	if err != nil {
		return WorkEntry{}, false, err
	}
	return entry, true, nil
}
