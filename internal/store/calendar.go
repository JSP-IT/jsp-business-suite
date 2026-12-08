package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Subscription is a person's calendar subscription. The token and the refresh token are sealed by the caller; the
// store never sees them in the clear.
type Subscription struct {
	Subject       string
	TokenHash     []byte // SHA-256 of the address's secret token
	TokenSealed   []byte
	RefreshSealed []byte
	Lang          string
	CreatedAt     time.Time
	LastUsedAt    time.Time // zero when the calendar has not fetched it yet
	BrokenAt      time.Time // zero while the sign-in service accepts the refresh token
}

// Broken tells whether the sign-in service has refused the subscription's refresh token.
func (s Subscription) Broken() bool { return !s.BrokenAt.IsZero() }

const subscriptionColumns = "subject, token_hash, token_sealed, refresh_sealed, lang, created_at, last_used_at, broken_at"

func scanSubscription(row *sql.Row) (Subscription, error) {
	var s Subscription
	var created string
	var used, broken sql.NullString
	err := row.Scan(&s.Subject, &s.TokenHash, &s.TokenSealed, &s.RefreshSealed, &s.Lang, &created, &used, &broken)
	if errors.Is(err, sql.ErrNoRows) {
		return Subscription{}, ErrNotFound
	}
	if err != nil {
		return Subscription{}, err
	}
	s.CreatedAt = parseTime(created)
	s.LastUsedAt = parseTime(used.String)
	s.BrokenAt = parseTime(broken.String)
	return s, nil
}

func parseTime(v string) time.Time {
	t, _ := time.Parse(time.RFC3339, v)
	return t
}

// Subscription returns a person's calendar subscription.
func (s *Store) Subscription(ctx context.Context, subject string) (Subscription, error) {
	return scanSubscription(s.db.QueryRowContext(ctx, "SELECT "+subscriptionColumns+
		" FROM calendar_subscriptions WHERE subject = ?", subject))
}

// SubscriptionByHash finds a subscription by the SHA-256 hash of its token.
func (s *Store) SubscriptionByHash(ctx context.Context, hash []byte) (Subscription, error) {
	return scanSubscription(s.db.QueryRowContext(ctx, "SELECT "+subscriptionColumns+
		" FROM calendar_subscriptions WHERE token_hash = ?", hash))
}

// SaveSubscription stores a new subscription, replacing the person's earlier one. It is created now, unused and
// not broken.
func (s *Store) SaveSubscription(ctx context.Context, sub Subscription) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO calendar_subscriptions
		(subject, token_hash, token_sealed, refresh_sealed, lang, created_at, last_used_at, broken_at)
		VALUES (?, ?, ?, ?, ?, ?, NULL, NULL)
		ON CONFLICT (subject) DO UPDATE SET token_hash = excluded.token_hash, token_sealed = excluded.token_sealed,
		refresh_sealed = excluded.refresh_sealed, lang = excluded.lang, created_at = excluded.created_at,
		last_used_at = NULL, broken_at = NULL`,
		sub.Subject, sub.TokenHash, sub.TokenSealed, sub.RefreshSealed, sub.Lang, s.now())
	return err
}

// The updates below name the subscription by its subject and token hash, so they never touch a subscription that
// replaced it in the meantime. They return ErrNotFound when it is gone.

// SaveSubscriptionRefresh stores the refresh token that the sign-in service gave in place of the old one.
func (s *Store) SaveSubscriptionRefresh(ctx context.Context, subject string, hash, refreshSealed []byte) error {
	return s.updateSubscription(ctx, "UPDATE calendar_subscriptions SET refresh_sealed = ? WHERE subject = ? AND token_hash = ?",
		refreshSealed, subject, hash)
}

// TouchSubscription records that the calendar fetched the subscription.
func (s *Store) TouchSubscription(ctx context.Context, subject string, hash []byte) error {
	return s.updateSubscription(ctx, "UPDATE calendar_subscriptions SET last_used_at = ? WHERE subject = ? AND token_hash = ?",
		s.now(), subject, hash)
}

// BreakSubscription records that the sign-in service refused the refresh token.
func (s *Store) BreakSubscription(ctx context.Context, subject string, hash []byte) error {
	return s.updateSubscription(ctx, "UPDATE calendar_subscriptions SET broken_at = ? WHERE subject = ? AND token_hash = ?",
		s.now(), subject, hash)
}

func (s *Store) updateSubscription(ctx context.Context, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteSubscription removes a person's subscription.
func (s *Store) DeleteSubscription(ctx context.Context, subject string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM calendar_subscriptions WHERE subject = ?", subject)
	return err
}
