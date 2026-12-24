package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	raw := os.Getenv("RAGEGPT_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set RAGEGPT_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, raw)
	must(t, err)
	t.Cleanup(admin.Close)
	schema := "test_" + rand.Text()
	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schema)
	must(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	cfg := admin.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	must(t, err)
	t.Cleanup(db.Close)
	return db
}

func setup(t *testing.T) Store {
	db := testDB(t)
	must(t, Migrate(t.Context(), db))
	return Store{db}
}
func fixture() Timer {
	return Timer{EventID: "event1", OwnerID: "123", ChannelID: "36926489", Note: "stretch", Due: time.Now().Add(-time.Minute).UTC().Truncate(time.Microsecond)}
}

func TestValidation(t *testing.T) {
	for _, bad := range []string{"", "@chatter", "0", "1.2", "0123"} {
		x := fixture()
		x.OwnerID = bad
		if _, _, err := (Store{}).Create(t.Context(), x); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestRestartAndOwnership(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	x := fixture()
	x.Due = x.Due.Add(24 * time.Hour)
	id, newRow, err := s.Create(ctx, x)
	must(t, err)
	if !newRow || id <= 0 {
		t.Fatal("missing public ID")
	}
	cfg := s.DB.Config()
	s.DB.Close()
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	must(t, err)
	defer db.Close()
	s = Store{db}
	must(t, Migrate(ctx, db))
	rows, err := s.List(ctx, x.OwnerID, x.ChannelID, 0)
	must(t, err)
	if len(rows) != 1 || rows[0].ID != id || !rows[0].Due.Equal(x.Due) {
		t.Fatal(rows)
	}
	if _, err := s.ClaimDue(ctx); !errors.Is(err, ErrUnavailable) {
		t.Fatal("early claim", err)
	}
	for _, pair := range [][2]string{{"555", x.ChannelID}, {x.OwnerID, "999"}} {
		owner, channel := pair[0], pair[1]
		rows, err := s.List(ctx, owner, channel, 0)
		must(t, err)
		if len(rows) != 0 || !errors.Is(s.Cancel(ctx, id, owner, channel), ErrUnavailable) {
			t.Fatal("ownership bypass")
		}
		other := x
		other.OwnerID, other.ChannelID = owner, channel
		if _, _, err := s.Create(ctx, other); !errors.Is(err, ErrConflict) {
			t.Fatal("event takeover", err)
		}
	}
	must(t, s.Cancel(ctx, id, x.OwnerID, x.ChannelID))
	if again, created, err := s.Create(ctx, x); err != nil || created || again != id {
		t.Fatal("replay after cancel", err)
	}
	rows, err = s.List(ctx, x.OwnerID, x.ChannelID, 0)
	must(t, err)
	if len(rows) != 0 {
		t.Fatal("cancelled timer revived")
	}
}

func TestRollback(t *testing.T) {
	s := setup(t)
	ctx := t.Context()
	_, err := s.DB.Exec(ctx, "ALTER TABLE deliveries ADD CONSTRAINT reject_test CHECK (false)")
	must(t, err)
	if id, created, err := s.Create(ctx, fixture()); err == nil || created || id != 0 {
		t.Fatal("partial success")
	}
	var count int
	must(t, s.DB.QueryRow(ctx, "SELECT (SELECT count(*) FROM inbox)+(SELECT count(*) FROM users)+(SELECT count(*) FROM reminders)").Scan(&count))
	if count != 0 {
		t.Fatal("transaction leaked rows")
	}
	_, err = s.DB.Exec(ctx, "ALTER TABLE deliveries DROP CONSTRAINT reject_test")
	must(t, err)
	_, _, err = s.Create(ctx, fixture())
	must(t, err)
}

func TestConcurrentReplayAndClaims(t *testing.T) {
	s := setup(t)
	ctx := t.Context()
	x := fixture()
	type result struct {
		id      int64
		created bool
		err     error
	}
	results := make(chan result, 12)
	for range cap(results) {
		go func() { id, created, err := s.Create(ctx, x); results <- result{id, created, err} }()
	}
	var id int64
	created := 0
	for range cap(results) {
		r := <-results
		must(t, r.err)
		if id != 0 && id != r.id {
			t.Fatal("inconsistent replay ID")
		}
		id = r.id
		if r.created {
			created++
		}
	}
	if created != 1 {
		t.Fatal("creation count", created)
	}
	type lease struct {
		c   Claim
		err error
	}
	leases := make(chan lease, 12)
	for range cap(leases) {
		go func() { c, err := s.ClaimDue(ctx); leases <- lease{c, err} }()
	}
	var winner Claim
	for range cap(leases) {
		r := <-leases
		if errors.Is(r.err, ErrUnavailable) {
			continue
		}
		must(t, r.err)
		if winner.ID != 0 {
			t.Fatal("double claim")
		}
		winner = r.c
	}
	if winner.ID != id || winner.OwnerID != x.OwnerID {
		t.Fatal("wrong lease")
	}
	must(t, s.BeginSend(ctx, winner))
	must(t, s.Confirm(ctx, winner, "chat-receipt"))
	if !errors.Is(s.Confirm(ctx, winner, "duplicate"), ErrUnavailable) {
		t.Fatal("duplicate confirmation")
	}
	if _, err := s.ClaimDue(ctx); !errors.Is(err, ErrUnavailable) {
		t.Fatal("sent timer reclaimed")
	}
}

func TestLeaseRecovery(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	_, _, err := s.Create(ctx, fixture())
	must(t, err)
	expire := func() {
		_, err := s.DB.Exec(ctx, "UPDATE deliveries SET lease_until=clock_timestamp()-interval '1 second'")
		must(t, err)
	}
	stale, err := s.ClaimDue(ctx)
	must(t, err)
	expire()
	c, err := s.ClaimDue(ctx)
	must(t, err)
	if !errors.Is(s.BeginSend(ctx, stale), ErrUnavailable) {
		t.Fatal("stale lease accepted")
	}
	must(t, s.BeginSend(ctx, c))
	expire()
	n, err := s.Recover(ctx)
	must(t, err)
	if n != 1 {
		t.Fatal("lost acknowledgement not flagged")
	}
	if _, err := s.ClaimDue(ctx); !errors.Is(err, ErrUnavailable) {
		t.Fatal("uncertain send retried")
	}
}

func TestCancelVsSend(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	x := fixture()
	id, _, err := s.Create(ctx, x)
	must(t, err)
	c, err := s.ClaimDue(ctx)
	must(t, err)
	outcomes := make(chan error, 2)
	go func() { outcomes <- s.BeginSend(ctx, c) }()
	go func() { outcomes <- s.Cancel(ctx, id, x.OwnerID, x.ChannelID) }()
	a, b := <-outcomes, <-outcomes
	if a != nil {
		a, b = b, a
	}
	if a != nil || !errors.Is(b, ErrUnavailable) {
		t.Fatal("expected one winner", a, b)
	}
}
