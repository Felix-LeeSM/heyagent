package photos

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func syntheticCatalogN(t *testing.T, count int) ([]CatalogSpec, map[string]Static) {
	t.Helper()
	hash := strings.Repeat("a", 64) + ".jpg"
	specs := make([]CatalogSpec, count)
	entries := make(map[string]Static, count*3)
	for i := range count {
		pid := fmt.Sprintf("p%02d", i)
		av := pid + "-av"
		s1 := pid + "-1"
		s2 := pid + "-2"
		specs[i] = CatalogSpec{PersonaID: pid, AvatarPhotoID: av, PhotoIDs: [2]string{s1, s2}}
		entries[av] = Static{Full: "personas/" + pid + "/" + av + "/" + hash, Thumb: "personas/" + pid + "/" + av + "/" + hash, Width: 400, Height: 400}
		entries[s1] = Static{Full: "personas/" + pid + "/" + s1 + "/" + hash, Thumb: "personas/" + pid + "/" + s1 + "/" + hash, Width: 800, Height: 600}
		entries[s2] = Static{Full: "personas/" + pid + "/" + s2 + "/" + hash, Thumb: "personas/" + pid + "/" + s2 + "/" + hash, Width: 600, Height: 800}
	}
	return specs, entries
}

func syntheticCatalog(t *testing.T) ([]CatalogSpec, map[string]Static) {
	t.Helper()
	return syntheticCatalogN(t, 16)
}

func TestValidateCatalog(t *testing.T) {
	t.Parallel()
	specs, entries := syntheticCatalog(t)
	raw, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ValidateCatalog(raw, specs)
	if err != nil {
		t.Fatalf("valid catalog rejected: %v", err)
	}
	if len(got.Avatars) != 16 || len(got.Attachments) != 16 || len(got.Attachments["p00"]) != 2 {
		t.Fatalf("unexpected catalog size: %d %d", len(got.Avatars), len(got.Attachments))
	}

	t.Run("accepts 50-persona catalog", func(t *testing.T) {
		t.Parallel()
		s50, m50 := syntheticCatalogN(t, 50)
		b, err := json.Marshal(m50)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ValidateCatalog(b, s50)
		if err != nil || len(got.Avatars) != 50 || len(got.Attachments) != 50 {
			t.Fatalf("expected 50-persona catalog valid, got %v (%d)", err, len(got.Avatars))
		}
	})
	t.Run("rejects wrong count", func(t *testing.T) {
		t.Parallel()
		_, m := syntheticCatalog(t)
		delete(m, "p00-1")
		b, _ := json.Marshal(m)
		if _, err := ValidateCatalog(b, specs); err == nil {
			t.Fatal("accepted 47-entry catalog")
		}
	})
	t.Run("rejects non-400 avatar", func(t *testing.T) {
		t.Parallel()
		_, m := syntheticCatalog(t)
		e := m["p00-av"]
		e.Width = 401
		m["p00-av"] = e
		b, _ := json.Marshal(m)
		if _, err := ValidateCatalog(b, specs); err == nil {
			t.Fatal("accepted non-400 avatar")
		}
	})
	t.Run("rejects oversize photo", func(t *testing.T) {
		t.Parallel()
		_, m := syntheticCatalog(t)
		e := m["p00-1"]
		e.Width = 801
		m["p00-1"] = e
		b, _ := json.Marshal(m)
		if _, err := ValidateCatalog(b, specs); err == nil {
			t.Fatal("accepted oversize photo")
		}
	})
	t.Run("rejects bad path hash", func(t *testing.T) {
		t.Parallel()
		_, m := syntheticCatalog(t)
		e := m["p00-1"]
		e.Full = "personas/p00/p00-1/notahash.jpg"
		m["p00-1"] = e
		b, _ := json.Marshal(m)
		if _, err := ValidateCatalog(b, specs); err == nil {
			t.Fatal("accepted bad sha256 path")
		}
	})
}
