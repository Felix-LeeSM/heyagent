package budget

import "testing"

func TestLimits(t *testing.T) {
	t.Parallel()
	rates := Rates{"a": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}
	if n, err := rates["a"].Maximum(false, 2); err != nil || n != 2625 {
		t.Fatal(n, err)
	}
	if n, err := rates["a"].Maximum(true, 0); err != nil || n != 490 {
		t.Fatal(n, err)
	}
	// note_explain: input=2000, output=4096, thinking=100 => (6196*100000 + 999999)/1000000 = 620.
	if got := rates["a"].Limits("note_explain", false, 2, 100); got != (Usage{Input: 2000, Output: 4096, Thinking: 100}) {
		t.Fatalf("note_explain limits: got %+v", got)
	}
	if n, err := rates["a"].Cost(rates["a"].Limits("note_explain", false, 0, 0)); err != nil || n != 620 {
		t.Fatalf("note_explain cost: got %d err=%v", n, err)
	}
	levelPrice := Price{Input: 100000, Output: 400000, Thinking: 400000, Cap: 512, Level: "low"}
	if got := levelPrice.Limits("note_explain", false, 0, 0); got != (Usage{Input: 2000, Output: 4096, Thinking: 0}) {
		t.Fatalf("note_explain level limits: got %+v", got)
	}
	if _, err := rates["a"].Maximum(false, 5); err == nil {
		t.Fatal("excess photos")
	}
	if _, err := rates["a"].Cost(Usage{Input: -1}); err == nil {
		t.Fatal("negative")
	}
	if _, err := rates["a"].Cost(Usage{Input: 10, Cached: 11}); err == nil {
		t.Fatal("cached exceeds input")
	}
	if _, err := (Price{Input: 100, CachedInput: 101, Output: 100}).Cost(Usage{Input: 10}); err == nil {
		t.Fatal("cached rate exceeds input rate")
	}
	// CachedInput=0 falls back to Input rate: (100000*1000 + 999999)/1000000 = 100.
	if n, err := rates["a"].Cost(Usage{Input: 1000, Cached: 600}); err != nil || n != 100 {
		t.Fatalf("fallback cached cost: got %d err=%v", n, err)
	}
	// With CachedInput=10000: (100000*400 + 10000*600 + 999999)/1000000 = 46.
	discounted := Price{Input: 100000, CachedInput: 10000, Output: 100000}
	if n, err := discounted.Cost(Usage{Input: 1000, Cached: 600}); err != nil || n != 46 {
		t.Fatalf("discounted cached cost: got %d err=%v", n, err)
	}
	// CachedSavings: ((100000 - 10000) * 600) / 1000000 = 54.
	if saved := discounted.CachedSavings(Usage{Input: 1000, Cached: 600}); saved != 54 {
		t.Fatalf("cached savings: got %d, want 54", saved)
	}
	if saved := rates["a"].CachedSavings(Usage{Input: 1000, Cached: 600}); saved != 0 {
		t.Fatalf("expected 0 savings without CachedInput, got %d", saved)
	}
	pending := []Waiting{{ID: 1, Status: "failed_hold"}, {ID: 2, Status: "budget_hold", Photos: 2}, {ID: 3, Status: "budget_hold", Photos: 4}}
	for i := range pending {
		pending[i].Model = "a"
	}
	chosen := rates.Resume(2625, pending)
	if len(chosen) != 1 || chosen[0] != 2 {
		t.Fatal(chosen)
	}
	if rates.Allows(3523, "a", true, 0) || !rates.Allows(3524, "a", true, 0) {
		t.Fatal("world reserve")
	}
	if rates.AllowsDryRun(5248, "a") || !rates.AllowsDryRun(5249, "a") {
		t.Fatal("dry-run reserve")
	}
	helium := Price{Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "low"}
	if n, err := helium.Maximum(false, 2); err != nil || n != 33432 {
		t.Fatal("helium reply max", n, err)
	}
	if n, err := helium.Maximum(true, 0); err != nil || n != 13680 {
		t.Fatal("helium world max", n, err)
	}
	if _, err := (Price{Input: 750000, Output: 3750000, Thinking: 3750000, Cap: 2048, Level: "ultra"}).Maximum(false, 0); err == nil {
		t.Fatal("invalid thinking level accepted")
	}
	if _, err := (Price{Input: 750000, Output: 3750000, Thinking: 1000000, Cap: 2048, Level: "low"}).Maximum(false, 0); err == nil {
		t.Fatal("mismatched thinking/output rate accepted for thinkingLevel")
	}
	if n, err := rates["a"].MaximumWithExtraInput(false, 0, 4000); err != nil || n != 2615 {
		t.Fatal("extra input reply max", n, err)
	}
	if rates.AllowsWithExtraInput(2614, "a", false, 0, 4000) || !rates.AllowsWithExtraInput(2615, "a", false, 0, 4000) {
		t.Fatal("extra input allows boundary")
	}
	for _, tc := range []struct {
		world bool
		extra int
	}{
		{false, -1},
		{false, MaxExtraInput + 1},
		{true, 1},
	} {
		if _, err := rates["a"].MaximumWithExtraInput(tc.world, 0, tc.extra); err == nil {
			t.Fatalf("expected error for world=%v extra=%d", tc.world, tc.extra)
		}
		if rates.AllowsWithExtraInput(100000, "a", tc.world, 0, tc.extra) {
			t.Fatalf("expected AllowsWithExtraInput false for world=%v extra=%d", tc.world, tc.extra)
		}
	}
}

func TestValidateSettings(t *testing.T) {
	t.Parallel()
	limit := int64(100)
	neg := int64(-1)
	paused := true
	active := false
	cases := []struct {
		name   string
		limit  *int64
		models []string
		paused *bool
		want   bool
	}{
		{"paused empty", &limit, []string{}, &paused, true},
		{"active matching model", &limit, []string{"gemini-test"}, &active, true},
		{"nil limit", nil, []string{}, &paused, false},
		{"nil paused", &limit, []string{}, nil, false},
		{"nil models", &limit, nil, &paused, false},
		{"negative limit", &neg, []string{}, &paused, false},
		{"active without model", &limit, []string{}, &active, false},
		{"unknown model", &limit, []string{"other"}, &active, false},
		{"empty model entry", &limit, []string{""}, &paused, false},
		{"multiple models", &limit, []string{"gemini-test", "other"}, &active, false},
	}
	for _, tc := range cases {
		got, err := ValidateSettings(tc.limit, tc.models, tc.paused, "gemini-test")
		if (err == nil) != tc.want {
			t.Errorf("%s: err=%v wantOK=%v", tc.name, err, tc.want)
		}
		if tc.want && len(tc.models) > 0 {
			tc.models[0] = "mutated"
			if got.Models[0] != "gemini-test" {
				t.Errorf("%s: returned slice aliased caller input", tc.name)
			}
		}
	}
	if got, err := ValidateSettings(&limit, []string{"gemini-neon"}, &active, "gemini-helium", "gemini-neon"); err != nil || got.Models[0] != "gemini-neon" {
		t.Fatalf("expected multi-model selection allowed, got %+v err=%v", got, err)
	}
}

func TestValidateSettingsWithRoutes(t *testing.T) {
	t.Parallel()
	limit := int64(500)
	paused := true
	active := false
	allowed := []string{"gemini-helium", "gemini-3.1-flash-lite", "gemini-4-neon"}

	got, err := ValidateSettingsWithRoutes(&limit, nil, &ModelRoutes{
		Reply:  "gemini-helium",
		World:  "gemini-4-neon",
		Note:   "gemini-3.1-flash-lite",
		Search: "gemini-helium",
	}, &active, allowed...)
	if err != nil {
		t.Fatalf("valid routes failed: %v", err)
	}
	if len(got.Models) != 3 || got.Models[0] != "gemini-helium" || got.Models[1] != "gemini-4-neon" || got.Models[2] != "gemini-3.1-flash-lite" {
		t.Fatalf("unexpected derived models: %+v", got.Models)
	}

	got, err = ValidateSettingsWithRoutes(&limit, nil, &ModelRoutes{Reply: " gemini-helium "}, &active, allowed...)
	if err != nil || got.Routes.Reply != "gemini-helium" || len(got.Models) != 1 {
		t.Fatalf("trim/optional routes failed: %+v err=%v", got, err)
	}

	got, err = ValidateSettingsWithRoutes(&limit, nil, &ModelRoutes{}, &paused, allowed...)
	if err != nil || len(got.Models) != 0 {
		t.Fatalf("paused empty routes failed: %+v err=%v", got, err)
	}

	for _, bad := range []ModelRoutes{
		{},
		{Reply: "gemini-helium", Note: "unknown"},
		{World: "gemini-4-neon"},
	} {
		if _, err := ValidateSettingsWithRoutes(&limit, nil, &bad, &active, allowed...); err == nil {
			t.Errorf("expected error for %+v", bad)
		}
	}
}
