package storage

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type migration struct {
	name, checksum, sql string
}

func readMigrations() ([]migration, error) {
	// ReadDir sorts by filename. Require contiguous, zero-padded versions.
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	var files []migration
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, fmt.Sprintf("%03d_", len(files)+1)) {
			return nil, fmt.Errorf("unexpected migration filename %q", name)
		}
		data, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		if len(strings.TrimSpace(string(data))) == 0 {
			return nil, fmt.Errorf("empty migration %q", name)
		}
		files = append(files, migration{name, fmt.Sprintf("%x", sha256.Sum256(data)), string(data)})
	}
	return files, nil
}

// Migrate applies the embedded migrations in one transaction. Each SQL file
// must contain transaction-safe statements without explicit transaction control.
func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	files, err := readMigrations()
	if err != nil {
		return err
	}
	return pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// Serialize even the initial table creation. The next statement gets a
		// fresh snapshot after any concurrent migrator has committed.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(72834101, 1)"); err != nil {
			return fmt.Errorf("lock migration history: %w", err)
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY CHECK (version > 0),
			name TEXT NOT NULL UNIQUE,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
			return fmt.Errorf("create migration history: %w", err)
		}
		applied, err := history(ctx, tx, files)
		if err != nil {
			return err
		}
		for i := applied; i < len(files); i++ {
			file := files[i]
			if _, err := tx.Exec(ctx, file.sql); err != nil {
				return fmt.Errorf("apply migration %s: %w", file.name, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)", i+1, file.name, file.checksum); err != nil {
				return fmt.Errorf("record migration %s: %w", file.name, err)
			}
		}
		return nil
	})
}

func history(ctx context.Context, tx pgx.Tx, files []migration) (int, error) {
	rows, err := tx.Query(ctx, "SELECT version, name, checksum FROM schema_migrations ORDER BY version")
	if err != nil {
		return 0, fmt.Errorf("read migration history: %w", err)
	}
	defer rows.Close()
	applied := 0
	for rows.Next() {
		var version int
		var name, checksum string
		if err := rows.Scan(&version, &name, &checksum); err != nil {
			return 0, fmt.Errorf("scan migration history: %w", err)
		}
		if version > len(files) {
			return 0, fmt.Errorf("database has newer migration version %d", version)
		}
		if version != applied+1 {
			return 0, fmt.Errorf("migration history gap before version %d", version)
		}
		if files[applied].name != name || files[applied].checksum != checksum {
			return 0, fmt.Errorf("migration drift at version %d", version)
		}
		applied++
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read migration history: %w", err)
	}

	return applied, nil
}

// CheckMigrations is a read-only release gate. Require an exact match even
// for rollback. A candidate must never silently migrate a target on check.
func CheckMigrations(ctx context.Context, db *pgxpool.Pool) error {
	files, err := readMigrations()
	if err != nil {
		return err
	}
	return pgx.BeginTxFunc(ctx, db, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(72834101, 1)"); err != nil {
			return err
		}
		applied, err := history(ctx, tx, files)
		if err != nil {
			return err
		}
		if applied != len(files) {
			return fmt.Errorf("pending migrations: %d", len(files)-applied)
		}
		return nil
	})
}
