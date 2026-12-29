package persona

import "testing"

func ptr[T any](v T) *T { return &v }

func TestApplyOverrideValidAndImmutableFields(t *testing.T) {
	t.Parallel()
	base, err := Load([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	got, err := base.ApplyOverride(OverridePatch{
		Quote:           ptr("New quote"),
		LanguageVariety: ptr("en_uk"),
		VoiceRegister:   ptr("dry_understated"),
		Traits:          ptr([]string{"담백함", "장난기"}),
		Interests:       ptr([]string{"산책", "차"}),
		Boundaries:      ptr([]string{"서두르지 않기"}),
		Trusted: ptr([]OverrideTrusted{
			{Key: "dream", MinToneStage: 2, Detail: "SMALL_DREAM"},
			{Key: "past", MinToneStage: 3, Detail: "DEEP_PAST"},
		}),
		SampleLetters: &OverrideSampleLetters{
			OrdinaryDay: ptr("Walked by the canal today."),
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.PersonaID != base.PersonaID || got.Profile.PrimaryLanguage != base.Profile.PrimaryLanguage || got.Profile.AvatarPhotoID != base.Profile.AvatarPhotoID {
		t.Fatal("immutable identity fields changed")
	}
	if got.Profile.ShortQuote.Text != "New quote" || got.Profile.LanguageVariety != "en_uk" || got.Profile.VoiceRegister != "dry_understated" {
		t.Fatalf("override not applied: %+v", got.Profile)
	}
	if base.Profile.ShortQuote.Text == "New quote" {
		t.Fatal("base sheet mutated in place")
	}
	if len(got.TrustedFacts()) != 2 || got.TrustedFacts()[0].Key != "dream" {
		t.Fatalf("trusted override mismatch: %+v", got.TrustedFacts())
	}
}

func TestApplyOverrideRejectsInvalidValues(t *testing.T) {
	t.Parallel()
	base, err := Load([]byte(example))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]OverridePatch{
		"empty quote":          {Quote: ptr("   ")},
		"ja variety on en":     {LanguageVariety: ptr("ja_kansai")},
		"refined_keigo on en":  {VoiceRegister: ptr("refined_keigo")},
		"unknown trait":        {Traits: ptr([]string{"invalid"})},
		"empty interests":      {Interests: ptr([]string{" "})},
		"too few people":       {People: ptr([]OverridePerson{{ID: "p1", Relationship: "a", History: "b"}})},
		"trusted stage 1":      {Trusted: ptr([]OverrideTrusted{{Key: "k", MinToneStage: 1, Detail: "x"}})},
		"trusted stage 4":      {Trusted: ptr([]OverrideTrusted{{Key: "k", MinToneStage: 4, Detail: "x"}})},
		"duplicate person ids": {People: ptr([]OverridePerson{{ID: "p1", Relationship: "a", History: "b"}, {ID: "p1", Relationship: "c", History: "d"}, {ID: "p3", Relationship: "e", History: "f"}})},
		"trusted secret leak":  {Quote: ptr("SECRET_TWO leaked")},
		"trusted in public":    {Trusted: ptr([]OverrideTrusted{{Key: "k", MinToneStage: 2, Detail: "강가"}})},
	}
	for name, patch := range cases {
		if _, err := base.ApplyOverride(patch); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}
