package world

import (
	"strings"
	"testing"
)

func validScene() Scene {
	var s Scene
	s.Status = strings.Repeat("가", 25)
	s.Goal = strings.Repeat("나", 80)
	s.Episode = strings.Repeat("다", 180)
	s.Daily.Meal = strings.Repeat("라", 180)
	s.Daily.Commute = strings.Repeat("마", 180)
	s.Daily.Detail = strings.Repeat("바", 180)
	return s
}

func TestSceneValid(t *testing.T) {
	t.Parallel()
	ok := validScene()
	if !ok.Valid() {
		t.Fatal("expected valid boundary scene")
	}
	badStatus := ok
	badStatus.Status = strings.Repeat("가", 26)
	badGoal := ok
	badGoal.Goal = strings.Repeat("나", 81)
	badEpisode := ok
	badEpisode.Episode = strings.Repeat("다", 181)
	noHangul := ok
	noHangul.Daily.Meal = "rice"
	nul := ok
	nul.Daily.Detail = "노을\x00"
	for name, s := range map[string]Scene{
		"status overflow":  badStatus,
		"goal overflow":    badGoal,
		"episode overflow": badEpisode,
		"missing hangul":   noHangul,
		"nul byte":         nul,
	} {
		if s.Valid() {
			t.Errorf("%s: accepted invalid scene", name)
		}
	}
}

func TestDensityMix(t *testing.T) {
	t.Parallel()
	for seed := range 16 {
		seen := map[string]bool{}
		for slot := range 40 {
			seen[DensityForSlot(int64(slot), seed)] = true
		}
		if len(seen) != 3 {
			t.Errorf("seed %d missing density buckets: %v", seed, seen)
		}
	}
}

func TestAdminPauseTransition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		status   string
		hasRetry bool
		paused   bool
		want     string
		ok       bool
	}{
		{"ok", false, true, "paused", true},
		{"retrying", true, true, "paused", true},
		{"paused", false, false, "ok", true},
		{"paused", true, false, "retrying", true},
		{"paused", false, true, "", false},
		{"ok", false, false, "", false},
	}
	for _, tc := range cases {
		got, err := AdminPauseTransition(tc.status, tc.hasRetry, tc.paused)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("(%q,%v,%v): got (%q,%v)", tc.status, tc.hasRetry, tc.paused, got, err)
		}
	}
}

func TestChronicleValidationAndHelpers(t *testing.T) {
	t.Parallel()
	s := validScene()
	s.MilestoneNote = "필름 카메라 셔터 수리를 맡김"
	s.SeasonDigest = &SeasonDigest{Season: "2026년 가을", Summary: "전시 준비로 분주했고 야간 산책을 자주 했다."}
	if !s.Valid() {
		t.Fatal("expected valid chronicle scene")
	}

	badMilestone := s
	badMilestone.MilestoneNote = strings.Repeat("가", 81)
	englishMilestone := s
	englishMilestone.MilestoneNote = "camera repaired"
	nulMilestone := s
	nulMilestone.MilestoneNote = "수리\x00완료"
	emptySeason := s
	emptySeason.SeasonDigest = &SeasonDigest{Season: "   ", Summary: "가을 요약"}
	longSeason := s
	longSeason.SeasonDigest = &SeasonDigest{Season: strings.Repeat("가", 25), Summary: "가을 요약"}
	nulSeason := s
	nulSeason.SeasonDigest = &SeasonDigest{Season: "2026년\x00가을", Summary: "가을 요약"}
	englishDigest := s
	englishDigest.SeasonDigest = &SeasonDigest{Season: "2026년 가을", Summary: "busy autumn"}
	nulDigest := s
	nulDigest.SeasonDigest = &SeasonDigest{Season: "2026년 가을", Summary: "요약\x00끝"}
	longDigest := s
	longDigest.SeasonDigest = &SeasonDigest{Season: "2026년 가을", Summary: strings.Repeat("나", 161)}
	for name, bad := range map[string]Scene{
		"milestone overflow":  badMilestone,
		"milestone no hangul": englishMilestone,
		"milestone nul":       nulMilestone,
		"empty season":        emptySeason,
		"season overflow":     longSeason,
		"season nul":          nulSeason,
		"digest no hangul":    englishDigest,
		"digest nul":          nulDigest,
		"digest overflow":     longDigest,
	} {
		if bad.Valid() {
			t.Errorf("%s: accepted invalid chronicle fields", name)
		}
	}

	kw := NormalizeKeywords([]string{" Camera ", "camera", "", "필름\x00카메라", "필름 카메라", "수리", "a", "b", "c", "d", "e", "f"})
	if len(kw) != 8 || kw[0] != "camera" || kw[1] != "필름 카메라" {
		t.Fatalf("unexpected normalized keywords: %v", kw)
	}
	truncated := NormalizeKeywords([]string{strings.Repeat("가", 40)})
	if len(truncated) != 1 || len([]rune(truncated[0])) != 32 {
		t.Fatalf("expected 32-rune truncation, got %v", truncated)
	}
	if empty := NormalizeKeywords(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty slice, got %#v", empty)
	}

	existing := []SeasonDigest{
		{Season: "2025년 겨울", Summary: "겨울1"},
		{Season: "2026년 봄", Summary: "봄"},
		{Season: "2026년 여름", Summary: "여름"},
		{Season: "2026년 가을", Summary: "가을1"},
	}
	updated := MergeSeasonDigests(existing, &SeasonDigest{Season: "2026년 가을", Summary: "가을2"}, 4)
	if len(updated) != 4 || updated[3].Summary != "가을2" || existing[3].Summary != "가을1" {
		t.Fatalf("expected immutable update, got %v (orig=%v)", updated, existing)
	}
	if same := MergeSeasonDigests(existing, nil, 4); len(same) != 4 || same[0].Season != "2025년 겨울" {
		t.Fatalf("expected unchanged copy on nil incoming, got %v", same)
	}
	if added := MergeSeasonDigests(nil, &SeasonDigest{Season: "2026년 겨울", Summary: "첫 요약"}, 4); len(added) != 1 || added[0].Season != "2026년 겨울" {
		t.Fatalf("expected single entry on nil existing, got %v", added)
	}
	rolled := MergeSeasonDigests(updated, &SeasonDigest{Season: "2026년 겨울", Summary: "겨울2"}, 4)
	if len(rolled) != 4 || rolled[0].Season != "2026년 봄" || rolled[3].Season != "2026년 겨울" {
		t.Fatalf("expected maxSeasons=4 window, got %v", rolled)
	}
	if got := SeasonLabel("2026-12-28"); got != "2026년 겨울" {
		t.Fatalf("SeasonLabel winter = %q", got)
	}
	if got := SeasonLabel("2026-04-10"); got != "2026년 봄" {
		t.Fatalf("SeasonLabel spring = %q", got)
	}
	if got := SeasonLabel("2026-13-01"); got != "" {
		t.Fatalf("SeasonLabel invalid month = %q", got)
	}
	if got := SeasonLabel("bad"); got != "" {
		t.Fatalf("SeasonLabel invalid = %q", got)
	}
}
