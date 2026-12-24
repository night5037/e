// Package storage persists personal timers. No operation sends a chat message.
package storage

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/night5037/e/internal/diagnostics"
)

type Store struct{ DB *pgxpool.Pool }

type Timer struct {
	EventID, OwnerID, ChannelID, Note string
	Due                               time.Time
}

type Pending struct {
	ID  int64
	Due time.Time
}

var (
	ErrInvalid     = errors.New("invalid timer input")
	ErrUnavailable = errors.New("timer unavailable or already in progress")
	ErrConflict    = errors.New("event already belongs to another owner or channel")
	twitchID       = regexp.MustCompile("^[1-9][0-9]{0,24}$")
)

func valid(s string, limit int) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= limit
}

// Create returns the original public ID and false on a replay. The first
// committed event wins even if a relative deadline was recalculated.
func (s Store) Create(ctx context.Context, t Timer) (int64, bool, error) {
	if !valid(t.EventID, 256) || !valid(t.Note, 400) || !twitchID.MatchString(t.OwnerID) || !twitchID.MatchString(t.ChannelID) || t.Due.IsZero() {
		return 0, false, ErrInvalid
	}
	var id int64
	created := false
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var event int64
		err := tx.QueryRow(ctx, `INSERT INTO inbox(provider,message_id) VALUES ('twitch',$1)
 ON CONFLICT DO NOTHING RETURNING id`, t.EventID).Scan(&event)
		if errors.Is(err, pgx.ErrNoRows) {
			// A separate statement sees the winner of a concurrent insert at READ COMMITTED.
			err = tx.QueryRow(ctx, `SELECT r.id FROM reminders r JOIN users u ON u.id=r.owner_id
 JOIN inbox i ON i.id=r.event_id WHERE i.provider='twitch' AND i.message_id=$1
 AND u.twitch_id=$2 AND r.channel_id=$3`, t.EventID, t.OwnerID, t.ChannelID).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConflict
			}
			return err
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "INSERT INTO users(twitch_id) VALUES ($1) ON CONFLICT DO NOTHING", t.OwnerID); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO reminders(event_id,owner_id,channel_id,note)
 SELECT $1,id,$2,$3 FROM users WHERE twitch_id=$4 RETURNING id`, event, t.ChannelID, t.Note, t.OwnerID).Scan(&id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO deliveries(reminder_id,due_at) VALUES ($1,$2)", id, t.Due.UTC())
		created = true
		return err
	})
	if err != nil {
		return 0, false, err
	}
	return id, created, nil
}

// List exposes only IDs and deadlines for a verified owner in one channel.
func (s Store) List(ctx context.Context, owner, channel string, offset int) ([]Pending, error) {
	if offset < 0 {
		return nil, ErrInvalid
	}
	rows, err := s.DB.Query(ctx, `SELECT r.id,d.due_at FROM reminders r JOIN users u ON u.id=r.owner_id
 JOIN deliveries d ON d.reminder_id=r.id
 WHERE u.twitch_id=$1 AND r.channel_id=$2 AND d.state IN ('pending','leased')
 ORDER BY d.due_at,r.id LIMIT 20 OFFSET $3`, owner, channel, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Pending, error) {
		var p Pending
		err := row.Scan(&p.ID, &p.Due)
		p.Due = p.Due.UTC()
		return p, err
	})
}

// Cancel and BeginSend compete for the same row. Only one can succeed.
func (s Store) Cancel(ctx context.Context, id int64, owner, channel string) error {
	return s.change(ctx, `UPDATE deliveries d SET state='cancelled', lease_until=NULL
 FROM reminders r JOIN users u ON u.id=r.owner_id
 WHERE d.reminder_id=r.id AND r.id=$1 AND u.twitch_id=$2 AND r.channel_id=$3
 AND d.state IN ('pending','leased')`, id, owner, channel)
}

func (s Store) change(ctx context.Context, query string, args ...any) error {
	tag, err := s.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrUnavailable
	}
	return nil
}

// Claim is a fencing token for a single attempt. It never includes the note.
type Claim struct {
	ID, Attempt            int64
	Generation, Occurrence int32
	OwnerID, ChannelID     string
}

// ClaimDue atomically leases one due job. Only expired, unsent work is retried.
func (s Store) ClaimDue(ctx context.Context) (Claim, error) {
	var c Claim
	err := s.DB.QueryRow(ctx, `WITH candidate AS (
 SELECT reminder_id,generation,occurrence FROM deliveries
 WHERE due_at<=statement_timestamp() AND
 (state='pending' OR (state='leased' AND lease_until<=statement_timestamp()))
 ORDER BY due_at,reminder_id LIMIT 1 FOR UPDATE SKIP LOCKED
 )
 UPDATE deliveries d SET state='leased',attempt=d.attempt+1,lease_until=clock_timestamp()+interval '30 seconds'
 FROM candidate c JOIN reminders r ON r.id=c.reminder_id JOIN users u ON u.id=r.owner_id
 WHERE (d.reminder_id,d.generation,d.occurrence)=(c.reminder_id,c.generation,c.occurrence)
 RETURNING d.reminder_id,d.attempt,d.generation,d.occurrence,u.twitch_id,r.channel_id`).Scan(&c.ID, &c.Attempt, &c.Generation, &c.Occurrence, &c.OwnerID, &c.ChannelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Claim{}, ErrUnavailable
	}
	return c, err
}

const attemptKey = " WHERE reminder_id=$1 AND attempt=$2 AND generation=$3 AND occurrence=$4"

// BeginSend must succeed after eligibility checks and before any external send.
func (s Store) BeginSend(ctx context.Context, c Claim) error {
	return s.change(ctx, `UPDATE deliveries SET state='sending',lease_until=clock_timestamp()+interval '60 seconds'`+attemptKey+
		" AND state='leased' AND lease_until>clock_timestamp()", c.ID, c.Attempt, c.Generation, c.Occurrence)
}

func (s Store) Confirm(ctx context.Context, c Claim, messageID string) error {
	if !valid(messageID, 256) {
		return ErrInvalid
	}
	return s.change(ctx, "UPDATE deliveries SET state='sent',lease_until=NULL,provider_message_id=$5"+attemptKey+
		" AND state='sending'", c.ID, c.Attempt, c.Generation, c.Occurrence, messageID)
}

// Recover flags abandoned sends for review. Missing acknowledgments never
// imply that a send failed. Expired pre-send leases are handled by ClaimDue.
func (s Store) Recover(ctx context.Context) (int64, error) {
	tag, err := s.DB.Exec(ctx, `UPDATE deliveries SET state='uncertain',lease_until=NULL
 WHERE state='sending' AND lease_until<=statement_timestamp()`)
	if err == nil && tag.RowsAffected() > 0 {
		diagnostics.Record(diagnostics.Uncertain)
	}
	return tag.RowsAffected(), err
}
