package storage

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEmbeddedMigrationOrder(t *testing.T) {
	files, err := readMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 || files[0].name != "001_timers.sql" {
		t.Fatal("missing initial timers migration")
	}
}

func TestParallelMigrateAndRerun(t *testing.T) {
	db := testDB(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	files, err := readMigrations()
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 4)
	for range cap(results) {
		go func() {
			<-start
			results <- Migrate(ctx, db)
		}()
	}
	close(start)
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != len(files) {
		t.Fatalf("got %d migrations, want %d", n, len(files))
	}
}

func TestMigrationHistoryMismatch(t *testing.T) {
	for _, tt := range []struct{ name, change, want string }{
		{"drift", "UPDATE schema_migrations SET checksum = repeat('0',64) WHERE version = 1", "drift"},
		{"rename", "UPDATE schema_migrations SET name = 'changed.sql' WHERE version = 1", "drift"},
		{"gap", "DELETE FROM schema_migrations WHERE version = 1", "gap"},
		{"future", "INSERT INTO schema_migrations (version,name,checksum) VALUES (999999,'future.sql',repeat('0',64))", "newer"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := testDB(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			if err := Migrate(ctx, db); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(ctx, tt.change); err != nil {
				t.Fatal(err)
			}
			if err := CheckMigrations(ctx, db); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("check failed to reject %s: %v", tt.want, err)
			}
			if err := Migrate(ctx, db); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %s rejection, got %v", tt.want, err)
			}
		})
	}
}

func TestCheckOnly(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	if CheckMigrations(ctx, db) == nil {
		t.Fatal("empty database accepted")
	}
	var missing bool
	must(t, db.QueryRow(ctx, "SELECT to_regclass('schema_migrations') IS NULL").Scan(&missing))
	if !missing {
		t.Fatal("check initialized history")
	}
	must(t, Migrate(ctx, db))
	must(t, CheckMigrations(ctx, db))
	_, err := db.Exec(ctx, "DELETE FROM schema_migrations WHERE version=(SELECT max(version) FROM schema_migrations)")
	must(t, err)
	if err := CheckMigrations(ctx, db); err == nil || !strings.Contains(err.Error(), "pending") {
		t.Fatalf("pending version: %v", err)
	}
	var count int
	must(t, db.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count))
	files, err := readMigrations()
	must(t, err)
	if count != len(files)-1 {
		t.Fatal("check rewrote database")
	}
}
