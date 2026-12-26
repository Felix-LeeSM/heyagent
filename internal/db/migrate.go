package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var migrations embed.FS

func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if dsn == "" {
		return nil, errors.New("missing database URL")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("database unavailable")
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return apply(ctx, pool, migrations)
}

func apply(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	names, err := fs.Glob(files, "*.sql")
	if err != nil || len(names) == 0 {
		return errors.New("missing migrations")
	}
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Take the lock before reading history, with a fresh snapshot after waiting.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(48290176450)"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, checksum bytea NOT NULL)"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT name,checksum FROM schema_migrations ORDER BY name COLLATE "C"`)
		if err != nil {
			return err
		}
		type entry struct {
			Name     string
			Checksum []byte
		}
		history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[entry])
		if err != nil {
			return err
		}
		if len(history) > len(names) {
			return errors.New("unknown schema version")
		}
		for i, name := range names {
			sql, err := fs.ReadFile(files, name)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(sql)
			if i < len(history) {
				if history[i].Name != name || !bytes.Equal(history[i].Checksum, sum[:]) {
					return errors.New("migration history mismatch")
				}
				continue
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations(name,checksum) VALUES ($1,$2)", name, sum[:]); err != nil {
				return err
			}
		}
		return nil
	})
}
