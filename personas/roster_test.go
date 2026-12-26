package personas

import "testing"

func TestLoadJapanesePersonas(t *testing.T) {
	t.Parallel()
	all, err := Load(Japanese)
	if err != nil || len(all) != 8 {
		t.Fatal(err)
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
	if women != 4 {
		t.Fatal(women)
	}
}
