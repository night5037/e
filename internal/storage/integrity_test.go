package storage

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// An existing relation that conflicts with the second migration must leave
// neither a partially initialized schema nor a misleading history entry.
func TestMigrationConflictLeavesCleanRetry(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	_, err := db.Exec(ctx, "CREATE TABLE blocks (sentinel int); INSERT INTO blocks VALUES (17)")
	must(t, err)
	var pgErr *pgconn.PgError
	if err := Migrate(ctx, db); !errors.As(err, &pgErr) || pgErr.Code != "42P07" {
		t.Fatalf("expected a relation name conflict, got %v", err)
	}
	var clean bool
	must(t, db.QueryRow(ctx, `SELECT (SELECT sentinel FROM blocks) = 17 AND
  to_regclass('schema_migrations') IS NULL AND to_regclass('users') IS NULL AND
  to_regclass('inbox') IS NULL AND to_regclass('reminders') IS NULL AND
  to_regclass('deliveries') IS NULL AND to_regclass('consents') IS NULL`).Scan(&clean))
	if !clean {
		t.Fatal("failed migration left partial changes")
	}
	_, err = db.Exec(ctx, "DROP TABLE blocks")
	must(t, err)
	must(t, Migrate(ctx, db))
	must(t, CheckMigrations(ctx, db))
}

// Replayed input may have a different calculated deadline or edited text.
// A provider receipt also belongs to exactly one delivery, even across timers.
func TestReplayAfterMigrationAndReceiptCollision(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	first := fixture()
	id, created, err := s.Create(ctx, first)
	must(t, err)
	if !created {
		t.Fatal("initial event missing")
	}
	c, err := s.ClaimDue(ctx)
	must(t, err)
	must(t, s.BeginSend(ctx, c))
	must(t, s.Confirm(ctx, c, "receipt-one"))
	must(t, Migrate(ctx, s.DB))
	must(t, CheckMigrations(ctx, s.DB))
	replay := first
	replay.Due = first.Due.Add(time.Hour)
	replay.Note = "edited"
	again, created, err := s.Create(ctx, replay)
	must(t, err)
	if created || again != id {
		t.Fatal("duplicate event created a new timer")
	}
	var unchanged bool
	must(t, s.DB.QueryRow(ctx, `SELECT r.note=$2 AND d.due_at=$3 AND d.state='sent'
  AND d.provider_message_id='receipt-one' AND d.lease_until IS NULL
  FROM reminders r JOIN deliveries d ON d.reminder_id=r.id WHERE r.id=$1`, id, first.Note, first.Due).Scan(&unchanged))
	if !unchanged {
		t.Fatal("replay changed the original timer or receipt")
	}
	second := first
	second.EventID = "event2"
	other, created, err := s.Create(ctx, second)
	must(t, err)
	if !created || other == id {
		t.Fatal("distinct event merged with first timer")
	}
	c, err = s.ClaimDue(ctx)
	must(t, err)
	if c.ID != other {
		t.Fatal("sent timer reclaimed")
	}
	must(t, s.BeginSend(ctx, c))
	var pgErr *pgconn.PgError
	if err := s.Confirm(ctx, c, "receipt-one"); !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Fatalf("expected a unique receipt violation, got %v", err)
	}
	// Correct the acknowledgment without beginning another send.
	must(t, s.Confirm(ctx, c, "receipt-two"))
	var intact bool
	must(t, s.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM inbox)=2 AND
  (SELECT count(*) FROM reminders)=2 AND (SELECT count(*) FROM users)=1 AND
  count(*)=2 AND count(DISTINCT provider_message_id)=2 AND
  bool_and(state='sent' AND attempt=1 AND lease_until IS NULL) FROM deliveries`).Scan(&intact))
	if !intact {
		t.Fatal("delivery ledger inconsistent")
	}
}
