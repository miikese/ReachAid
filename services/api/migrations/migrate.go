package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed *.sql
var Files embed.FS

func checksum(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func Check(ctx context.Context, db *pgxpool.Pool) error {
	entries, e := Files.ReadDir(".")
	if e != nil {
		return e
	}
	for _, f := range entries {
		b, e := Files.ReadFile(f.Name())
		if e != nil {
			return e
		}
		var actual string
		if e = db.QueryRow(ctx, "SELECT coalesce(checksum,'') FROM schema_migrations WHERE version=$1", f.Name()).Scan(&actual); e != nil || actual != checksum(b) {
			return fmt.Errorf("database schema is incomplete or migration checksum differs; run controlled migrations")
		}
	}
	return nil
}
func Apply(ctx context.Context, db *pgxpool.Pool) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290344)"); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version text PRIMARY KEY,applied_at timestamptz NOT NULL DEFAULT now(),checksum text);ALTER TABLE schema_migrations ADD COLUMN IF NOT EXISTS checksum text"); e != nil {
		return e
	}
	entries, e := Files.ReadDir(".")
	if e != nil {
		return e
	}
	for _, f := range entries {
		b, e := Files.ReadFile(f.Name())
		if e != nil {
			return e
		}
		hash := checksum(b)
		var exists bool
		var previous string
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1),coalesce((SELECT checksum FROM schema_migrations WHERE version=$1),'')", f.Name()).Scan(&exists, &previous); e != nil {
			return e
		}
		if exists {
			if previous != "" && previous != hash {
				return fmt.Errorf("migration %s was modified after application", f.Name())
			}
			// The pre-checksum Phase 1 migration is adopted without re-executing its DDL.
			if previous == "" {
				if _, e = tx.Exec(ctx, "UPDATE schema_migrations SET checksum=$2 WHERE version=$1", f.Name(), hash); e != nil {
					return e
				}
			}
			continue
		}
		if _, e = tx.Exec(ctx, string(b)); e != nil {
			return fmt.Errorf("migration %s: %w", f.Name(), e)
		}
		if _, e = tx.Exec(ctx, "INSERT INTO schema_migrations(version,checksum)VALUES($1,$2)", f.Name(), hash); e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}
