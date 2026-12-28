package store

import (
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

func TestCreateInviteAndRecoveryTTLs(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	s := Store{Pool: p}
	var userID int64
	if err := p.QueryRow(ctx, `INSERT INTO users(is_admin) VALUES(false) RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	inviteTok := "invite-ttl-0123456789abcdef0123456789abcdef"
	recoveryTok := "recovery-ttl-0123456789abcdef0123456789abcd"
	if err := s.CreateInvite(ctx, inviteTok); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateRecoveryCode(ctx, recoveryTok, userID); err != nil {
		t.Fatal(err)
	}
	var inviteHours, recoveryHours float64
	if err := p.QueryRow(ctx, `SELECT extract(epoch FROM (expires_at - now())) / 3600 FROM invite_codes WHERE code_hash = $1`, auth.Digest(inviteTok)).Scan(&inviteHours); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(ctx, `SELECT extract(epoch FROM (expires_at - now())) / 3600 FROM recovery_codes WHERE code_hash = $1`, auth.Digest(recoveryTok)).Scan(&recoveryHours); err != nil {
		t.Fatal(err)
	}
	if inviteHours < 167 || inviteHours > 169 {
		t.Fatalf("invite TTL = %.2fh, want ~168h (7 days)", inviteHours)
	}
	if recoveryHours < 23.5 || recoveryHours > 24.5 {
		t.Fatalf("recovery TTL = %.2fh, want ~24h", recoveryHours)
	}
}
