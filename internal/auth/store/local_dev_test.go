//go:build !release

package store

import (
	"bytes"
	"encoding/base64"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
)

func TestEnsureLocalSession(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	s := Store{Pool: p}
	firstToken := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
	if err := s.EnsureLocalSession(ctx, firstToken); err != nil {
		t.Fatalf("first EnsureLocalSession failed: %v", err)
	}
	first, err := s.Session(ctx, firstToken)
	if err != nil || !first.Admin {
		t.Fatalf("expected admin session, got %+v (%v)", first, err)
	}
	secondToken := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	if err := s.EnsureLocalSession(ctx, secondToken); err != nil {
		t.Fatalf("second EnsureLocalSession failed: %v", err)
	}
	second, err := s.Session(ctx, secondToken)
	if err != nil || second.ID != first.ID || !second.Admin {
		t.Fatalf("expected reused admin user %d, got %+v (%v)", first.ID, second, err)
	}
	var users int
	if err := p.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); err != nil || users != 1 {
		t.Fatalf("expected 1 user, got %d (%v)", users, err)
	}
}
