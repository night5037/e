// Command ragedb runs explicitly requested database maintenance.
package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/night5037/e/internal/storage"
)

const migrationTimeout = 2 * time.Minute

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, migrate)
	stop()
	os.Exit(code)
}

type migration func(context.Context, string) error

func run(parent context.Context, args []string, getenv func(string) string, out, errOut io.Writer, apply migration) int {
	if len(args) != 1 || (args[0] != "migrate" && args[0] != "check") {
		fmt.Fprintln(errOut, "Usage: ragedb check | migrate")
		return 2
	}
	raw := strings.TrimSpace(getenv("RAGEGPT_DATABASE_URL"))
	if raw == "" {
		fmt.Fprintln(errOut, "Set RAGEGPT_DATABASE_URL before running migrations.")
		return 2
	}
	// Require an explicit destination. An empty DSN would inherit pgx defaults.
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || strings.Trim(u.Path, "/") == "" || u.Fragment != "" {
		fmt.Fprintln(errOut, "RAGEGPT_DATABASE_URL must be a PostgreSQL URL with an explicit host and database.")
		return 2
	}
	ctx, cancel := context.WithTimeout(parent, migrationTimeout)
	defer cancel()
	if ctx.Err() != nil {
		fmt.Fprintln(errOut, "Migration canceled before startup.")
		return 1
	}
	if args[0] == "check" {
		pool, err := pgxpool.New(ctx, raw)
		if err == nil {
			defer pool.Close()
			err = storage.CheckMigrations(ctx, pool)
		}
		if err != nil {
			fmt.Fprintln(errOut, "Migration check failed. Stop the release and verify connectivity and schema history.")
			return 1
		}
		fmt.Fprintln(out, "Migration history matches this build.")
		return 0
	}
	if err := apply(ctx, raw); err != nil {
		// Driver and server messages may contain credentials or statement text.
		switch ctx.Err() {
		case context.DeadlineExceeded:
			fmt.Fprintln(errOut, "Migration timed out. Check database availability and locks.")
		case context.Canceled:
			fmt.Fprintln(errOut, "Migration canceled.")
		default:
			fmt.Fprintln(errOut, "Migration failed. Check database configuration, permissions and migration state.")
		}
		return 1
	}
	fmt.Fprintln(out, "RageGPT database migrations complete.")
	return 0
}

func migrate(ctx context.Context, raw string) error {
	pool, err := pgxpool.New(ctx, raw)
	if err != nil {
		return err
	}
	defer pool.Close()
	return storage.Migrate(ctx, pool)
}
