package personas

import (
	"slices"
	"testing"
)

func TestLoadJapanesePersonas(t *testing.T) {
	t.Parallel()
	all, err := Load(Japanese)
	if err != nil || len(all) < 8 {
		t.Fatal(err, len(all))
	}
	women := 0
	for _, s := range all {
		if s.Profile.PrimaryLanguage != "ja" || len(s.WorldPrompt()) > 2800 {
			t.Fatal(s.PersonaID, len(s.WorldPrompt()))
		}
		if s.Profile.Gender == "female" {
			women++
		}
	}
	if diff := women - (len(all) - women); diff < -1 || diff > 1 {
		t.Fatal("gender imbalance", women, len(all))
	}
	for _, trait := range []string{"이모지 적음", "담백함", "장난기", "플러팅 가능", "답장 며칠", "반말"} {
		count := 0
		for _, s := range all {
			if slices.Contains(s.Profile.Traits, trait) {
				count++
			}
		}
		if count < 2 {
			t.Fatal(trait, count)
		}
	}
}
