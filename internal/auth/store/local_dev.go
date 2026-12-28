//go:build !release

package store

import (
	"context"
	"errors"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/jackc/pgx/v5"
)

func (s Store) EnsureLocalSession(ctx context.Context, token string) error {
	if !auth.Valid(token) {
		return ErrDenied
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(48290176451)"); err != nil {
			return err
		}
		var userID int64
		err := tx.QueryRow(ctx, "SELECT id FROM users WHERE is_admin ORDER BY id LIMIT 1").Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, "INSERT INTO users(is_admin) VALUES(true) RETURNING id").Scan(&userID)
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,authenticated_at,expires_at)
 VALUES($1,$2,now(),now()+make_interval(secs=>$3))`, auth.Digest(token), userID, auth.SessionLifetime.Seconds())
		return err
	})
}
