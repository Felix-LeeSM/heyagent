package personas

import (
	"slices"
	"testing"
)

func TestWorkCatalogAndWorks(t *testing.T) {
	t.Parallel()
	catalog := WorkCatalog()
	if len(catalog) != 23 {
		t.Fatalf("expected 23 works, got %d", len(catalog))
	}
	validCategories := []string{"film", "book", "music", "event"}
	seenCategories := make(map[string]bool, len(validCategories))
	for id, w := range catalog {
		if id == "" || w.ID != id || w.Title == "" || !slices.Contains(validCategories, w.Category) {
			t.Fatalf("invalid catalog entry %q: %+v", id, w)
		}
		seenCategories[w.Category] = true
	}
	for _, cat := range validCategories {
		if !seenCategories[cat] {
			t.Fatalf("missing category %q in WorkCatalog", cat)
		}
	}
	flat := Works()
	if len(flat) != len(catalog) {
		t.Fatalf("expected %d Works entries, got %d", len(catalog), len(flat))
	}
	for id, w := range catalog {
		want := w.Title + " · " + w.Category
		if flat[id] != want {
			t.Fatalf("Works[%q]: got %q, want %q", id, flat[id], want)
		}
	}
}
