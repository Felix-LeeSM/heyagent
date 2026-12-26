package auth

import (
	"strings"
	"testing"
)

func TestAdminGuard(t *testing.T) {
	t.Parallel()
	for _, a := range []Account{{}, {ID: 1}, {ID: 2, Admin: true}} {
		if a.Allows(false) != (a.ID != 0) || a.Allows(true) != (a.ID == 2) {
			t.Fatal(a)
		}
	}
	if Valid("") || Valid(strings.Repeat("A", 42)) || !Valid(strings.Repeat("A", 43)) {
		t.Fatal("invalid token boundary")
	}
}
