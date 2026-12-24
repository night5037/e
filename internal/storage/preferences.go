package storage

import (
	"context"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/night5037/e/internal/command"
)

// Resolve even the stored feature key so blocking an alias blocks its canonical command.
var preferenceName = regexp.MustCompile(`^[a-z0-9]{1,64}$`)

func canonicalFeature(name string) string {
	if !preferenceName.MatchString(name) {
		return ""
	}
	if name == "all" {
		return name
	}
	spec, ok := command.Lookup(name)
	if !ok {
		return ""
	}
	return spec.Name
}

// SetConsent updates one explicit choice without changing any blocks.
func (s Store) SetConsent(ctx context.Context, user, feature string, enabled bool) error {
	feature = canonicalFeature(feature)
	if !twitchID.MatchString(user) || feature == "" || feature == "all" {
		return ErrInvalid
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO users(twitch_id) VALUES ($1) ON CONFLICT DO NOTHING", user); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO consents(user_id,feature,enabled)
			SELECT id,$2,$3 FROM users WHERE twitch_id=$1
			ON CONFLICT (user_id,feature) DO UPDATE
			SET enabled=EXCLUDED.enabled, changed_at=clock_timestamp()
			WHERE consents.enabled <> EXCLUDED.enabled`, user, feature, enabled)
		return err
	})
}

// SetBlock changes only the exact rule requested. Removing an all-feature
// block leaves any separately requested feature blocks intact.
func (s Store) SetBlock(ctx context.Context, recipient, sender, feature string, blocked bool) error {
	feature = canonicalFeature(feature)
	if !twitchID.MatchString(recipient) || !twitchID.MatchString(sender) || recipient == sender || feature == "" {
		return ErrInvalid
	}
	if !blocked {
		_, err := s.DB.Exec(ctx, `DELETE FROM blocks b USING users r, users s
			WHERE r.twitch_id=$1 AND s.twitch_id=$2 AND b.recipient_id=r.id AND b.sender_id=s.id AND b.feature=$3`, recipient, sender, feature)
		return err
	}
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Acquire user rows in a consistent order for concurrent mutual blocks.
		if _, err := tx.Exec(ctx, `INSERT INTO users(twitch_id)
			SELECT id FROM (VALUES ($1::text), ($2::text)) AS ids(id)
			ORDER BY id ON CONFLICT DO NOTHING`, recipient, sender); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO blocks(recipient_id,sender_id,feature)
			SELECT r.id,s.id,$3 FROM users r CROSS JOIN users s
			WHERE r.twitch_id=$1 AND s.twitch_id=$2 ON CONFLICT DO NOTHING`, recipient, sender, feature)
		return err
	})
}

// Allowed uses one snapshot and never creates records. Recheck at delivery
// because either participant can revoke consent after a request was queued.
func (s Store) Allowed(ctx context.Context, sender, recipient, feature string, optIn bool) (bool, error) {
	feature = canonicalFeature(feature)
	if !twitchID.MatchString(sender) || !twitchID.MatchString(recipient) || feature == "" || feature == "all" {
		return false, ErrInvalid
	}
	var allowed bool
	err := s.DB.QueryRow(ctx, `SELECT
		COALESCE(sc.enabled, $4::boolean) AND COALESCE(rc.enabled, $4::boolean)
		AND NOT EXISTS (SELECT 1 FROM blocks b
			WHERE b.recipient_id=r.id AND b.sender_id=s.id AND b.feature IN ($3,'all'))
		FROM (SELECT 1) AS seed
		LEFT JOIN users s ON s.twitch_id=$1
		LEFT JOIN users r ON r.twitch_id=$2
		LEFT JOIN consents sc ON sc.user_id=s.id AND sc.feature=$3
		LEFT JOIN consents rc ON rc.user_id=r.id AND rc.feature=$3`, sender, recipient, feature, !optIn).Scan(&allowed)
	return allowed && err == nil, err
}
