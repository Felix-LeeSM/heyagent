package personas

import "testing"

func TestLoadAllPersonas(t *testing.T) {
	t.Parallel()
	all, err := All()
	if err != nil {
		t.Fatal(err)
	}
	for _, language := range []string{"ja", "en"} {
		counts := map[string]int{}
		for _, s := range all {
			if s.Profile.PrimaryLanguage != language {
				continue
			}
			if len(s.WorldPrompt()) > 2800 {
				t.Fatal(s.PersonaID, len(s.WorldPrompt()))
			}
			counts[s.Profile.Gender]++
			for _, tag := range s.Profile.Traits {
				counts[tag]++
			}
		}
		if counts["female"] != 4 || counts["male"] != 4 {
			t.Fatal(counts)
		}
		for _, tag := range []string{"담백함", "장난기", "플러팅 가능", "반말", "답장 며칠", "이모지 적음"} {
			if counts[tag] < 2 {
				t.Fatal(tag, counts)
			}
		}
	}
}
