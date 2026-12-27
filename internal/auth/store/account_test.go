package store

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/go-webauthn/webauthn/webauthn"
)

func TestFinishDeniedOnExpiredOrRacedInvite(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	s := Store{Pool: p}
	expiredHash := auth.Digest("expired-code-0123456789abcdef0123456789")
	if _, err := p.Exec(ctx, `INSERT INTO invite_codes(code_hash,expires_at,bootstrap) VALUES($1,now()-interval '1 minute',false)`, expiredHash); err != nil {
		t.Fatal(err)
	}
	u := User{Handle: []byte("0123456789abcdef0123456789abcdef")}
	cred := &webauthn.Credential{ID: []byte("cred-1"), PublicKey: []byte("pk-1")}
	token := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	err := s.Finish(ctx, u, cred, expiredHash, token)
	if !errors.Is(err, ErrDenied) {
		t.Fatalf("Finish(expired invite) error = %v, want ErrDenied", err)
	}

	validHash := auth.Digest("valid-code-0123456789abcdef0123456789ab")
	if _, err := p.Exec(ctx, `INSERT INTO invite_codes(code_hash,expires_at,bootstrap) VALUES($1,now()+interval '10 minutes',false)`, validHash); err != nil {
		t.Fatal(err)
	}
	if err := s.Finish(ctx, u, cred, validHash, token); err != nil {
		t.Fatalf("first Finish(valid invite) failed: %v", err)
	}
	secondUser := User{Handle: []byte("fedcba9876543210fedcba9876543210")}
	secondCred := &webauthn.Credential{ID: []byte("cred-2"), PublicKey: []byte("pk-2")}
	secondToken := "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	err = s.Finish(ctx, secondUser, secondCred, validHash, secondToken)
	if !errors.Is(err, ErrDenied) {
		t.Fatalf("second Finish(raced invite) error = %v, want ErrDenied", err)
	}
}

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
