package personas

import "testing"

func TestLoadAllPersonas(t *testing.T) {
	t.Parallel()
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < 16 {
		t.Fatalf("expected at least 16 personas, got %d", len(all))
	}
	langCounts := map[string]int{}
	registerCounts := map[string]int{}
	for _, language := range []string{"ja", "en"} {
		counts := map[string]int{}
		for _, s := range all {
			if s.Profile.PrimaryLanguage != language {
				continue
			}
			langCounts[language]++
			if s.Profile.LanguageVariety == "" || s.Profile.VoiceRegister == "" {
				t.Fatalf("%s missing language_variety or voice_register", s.PersonaID)
			}
			registerCounts[s.Profile.VoiceRegister]++
			if len(s.WorldPrompt()) > 2800 {
				t.Fatal(s.PersonaID, len(s.WorldPrompt()))
			}
			counts[s.Profile.Gender]++
			for _, tag := range s.Profile.Traits {
				counts[tag]++
			}
		}
		if diff := counts["female"] - counts["male"]; diff < -1 || diff > 1 {
			t.Fatalf("%s gender imbalance: %v", language, counts)
		}
		for _, tag := range []string{"담백함", "장난기", "플러팅 가능", "반말", "답장 며칠", "이모지 적음"} {
			if counts[tag] < 2 {
				t.Fatal(tag, counts)
			}
		}
	}
	if registerCounts["posh_rp"] < 2 || registerCounts["refined_keigo"] < 2 {
		t.Fatalf("expected at least 2 posh_rp and 2 refined_keigo personas, got %v", registerCounts)
	}
	if diff := langCounts["ja"] - langCounts["en"]; diff < -1 || diff > 1 {
		t.Fatalf("language imbalance: %v", langCounts)
	}
}
