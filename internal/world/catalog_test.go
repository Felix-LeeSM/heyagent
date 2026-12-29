package world

import (
	"strings"
	"testing"
)

func TestWorkCatalogHelpers(t *testing.T) {
	t.Parallel()
	if !ValidWorkCategory("film") || !ValidWorkCategory("book") || !ValidWorkCategory("music") || !ValidWorkCategory("event") {
		t.Fatal("expected standard categories to be valid")
	}
	if ValidWorkCategory("other") || ValidWorkCategory("") {
		t.Fatal("unexpected valid category")
	}
	gotQuery := SanitizeWorkQuery("  <b>Tokyo</b>\x00 Story\n\t 1953  ", 20)
	if gotQuery != "Tokyo Story 1953" {
		t.Fatalf("SanitizeWorkQuery = %q", gotQuery)
	}
	if got := TruncateRunes("가나다라마바사", 5); got != "가나다라…" {
		t.Fatalf("TruncateRunes = %q", got)
	}
	if id := NormalizeWorkID("film", "Perfect Days (2023)"); id != "film_perfect_days_2023" {
		t.Fatalf("ascii NormalizeWorkID = %q", id)
	}
	longA := NormalizeWorkID("film", "Mission: Impossible - Dead Reckoning Part One")
	longB := NormalizeWorkID("film", "Mission: Impossible - Dead Reckoning Part Two")
	if longA == longB {
		t.Fatalf("truncated titles collided: %q", longA)
	}
	if symA, symB := NormalizeWorkID("book", "C++"), NormalizeWorkID("book", "C#"); symA == symB {
		t.Fatalf("punctuation titles collided: %q", symA)
	}
	if !ValidWorkSource("tmdb") || !ValidWorkSource("seed") || ValidWorkSource("unknown") {
		t.Fatal("unexpected ValidWorkSource result")
	}
	ja1 := NormalizeWorkID("event", "京都の古本市")
	ja2 := NormalizeWorkID("event", "京都の古本市")
	ja3 := NormalizeWorkID("event", "東京の写真展")
	if ja1 != ja2 || !strings.HasPrefix(ja1, "event_") || ja1 == ja3 {
		t.Fatalf("non-ascii NormalizeWorkID mismatch: ja1=%q ja2=%q ja3=%q", ja1, ja2, ja3)
	}
}
