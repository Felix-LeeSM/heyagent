package catalog

import "testing"

func TestCommentary(t *testing.T) {
	const known = `{"confident":true,"title":"Paper Moon","creator":"Artist","year":1985,"synopsis":"Story","perspective":"Light"}`
	entry, ok := commentary("Paper Moon", []byte(known))
	if !ok || entry.Source != "ai" || entry.Summary != "Artist (1985) · Story · AI 평가 · Light" {
		t.Fatal(entry)
	}
	for _, raw := range []string{`{}`, `{"confident":false,"title":"Paper Moon","creator":"A","year":1995,"synopsis":"s","perspective":"p"}`, `{"confident":true,"title":"Other","creator":"A","year":1995,"synopsis":"s","perspective":"p"}`, `{"confident":true,"title":"Paper Moon","synopsis":"s","perspective":"p"}`} {
		if _, ok := commentary("Paper Moon", []byte(raw)); ok {
			t.Fatal("accepted uncertain work")
		}
	}
}

func TestMatchBatch(t *testing.T) {
	items := []Work{{"Cloud", "book"}, {"Cloud", "film"}}
	got := match(items, []byte(`[{"confident":true,"category":"film","title":"Cloud","creator":"Artist","year":1985,"synopsis":"Story","perspective":"Light"},{"confident":true,"category":"music","title":"Cloud","creator":"Artist","year":1985,"synopsis":"Story","perspective":"Light"}]`))
	if len(got) != 1 || got[items[1]].Title != "Cloud" {
		t.Fatal(got)
	}
}
