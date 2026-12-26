package budget

import "testing"

func TestLimits(t *testing.T) {
	t.Parallel()
	rates := Rates{"a": {Input: 100000, Output: 100000, Thinking: 100000, Cap: 100}}
	if n, err := rates["a"].Maximum(false, 2); err != nil || n != 1615 {
		t.Fatal(n, err)
	}
	if n, err := rates["a"].Maximum(true, 0); err != nil || n != 490 {
		t.Fatal(n, err)
	}
	if _, err := rates["a"].Maximum(false, 5); err == nil {
		t.Fatal("excess photos")
	}
	if _, err := rates["a"].Cost(Usage{Input: -1}); err == nil {
		t.Fatal("negative")
	}
	pending := []Waiting{{ID: 1, Status: "failed_hold"}, {ID: 2, Status: "budget_hold", Photos: 2}, {ID: 3, Status: "budget_hold", Photos: 4}}
	for i := range pending {
		pending[i].Model = "a"
	}
	chosen := rates.Resume(1615, pending)
	if len(chosen) != 1 || chosen[0] != 2 {
		t.Fatal(chosen)
	}
	if rates.Allows(2304, "a", true, 0) || !rates.Allows(2305, "a", true, 0) {
		t.Fatal("world reserve")
	}
}
