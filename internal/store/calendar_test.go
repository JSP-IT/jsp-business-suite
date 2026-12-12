package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestSubscriptions(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }

	if _, err := s.Subscription(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	first := Subscription{Subject: "sub-1", TokenHash: []byte("hash-1"), TokenSealed: []byte("t1"), RefreshSealed: []byte("r1"), Lang: "fi"}
	if err := s.SaveSubscription(ctx, first); err != nil {
		t.Fatal(err)
	}
	got, err := s.SubscriptionByHash(ctx, []byte("hash-1"))
	if err != nil || got.Subject != "sub-1" || got.Lang != "fi" || !got.CreatedAt.Equal(now) || !got.LastUsedAt.IsZero() || got.Broken() ||
		string(got.TokenSealed) != "t1" || string(got.RefreshSealed) != "r1" {
		t.Fatalf("by hash: %+v %v", got, err)
	}
	if _, err := s.SubscriptionByHash(ctx, []byte("hash-2")); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown hash: %v", err)
	}

	now = now.Add(time.Hour)
	if err := s.TouchSubscription(ctx, "sub-1", []byte("hash-1")); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSubscriptionRefresh(ctx, "sub-1", []byte("hash-1"), []byte("r2")); err != nil {
		t.Fatal(err)
	}
	if err := s.BreakSubscription(ctx, "sub-1", []byte("hash-1")); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Subscription(ctx, "sub-1")
	if !got.LastUsedAt.Equal(now) || !got.BrokenAt.Equal(now) || !got.Broken() || string(got.RefreshSealed) != "r2" {
		t.Errorf("after updates: %+v", got)
	}

	// A new address replaces the old one: the old hash finds nothing, and updates for it change nothing.
	if err := s.SaveSubscription(ctx, Subscription{Subject: "sub-1", TokenHash: []byte("hash-2"), TokenSealed: []byte("t2"),
		RefreshSealed: []byte("r3"), Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SubscriptionByHash(ctx, []byte("hash-1")); !errors.Is(err, ErrNotFound) {
		t.Errorf("old hash after a new address: %v", err)
	}
	if err := s.SaveSubscriptionRefresh(ctx, "sub-1", []byte("hash-1"), []byte("stale")); !errors.Is(err, ErrNotFound) {
		t.Errorf("refresh for the old address: %v", err)
	}
	if err := s.BreakSubscription(ctx, "sub-1", []byte("hash-1")); !errors.Is(err, ErrNotFound) {
		t.Errorf("break for the old address: %v", err)
	}
	got, _ = s.Subscription(ctx, "sub-1")
	if got.Broken() || !got.LastUsedAt.IsZero() || got.Lang != "en" || !bytes.Equal(got.RefreshSealed, []byte("r3")) {
		t.Errorf("new address: %+v", got)
	}

	// Two people cannot have the same token.
	if err := s.SaveSubscription(ctx, Subscription{Subject: "sub-2", TokenHash: []byte("hash-2"), TokenSealed: []byte("x"),
		RefreshSealed: []byte("x"), Lang: "fi"}); err == nil {
		t.Error("a token hash was stored twice")
	}

	if err := s.DeleteSubscription(ctx, "sub-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Subscription(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete: %v", err)
	}
}

// A database of the first version gets the later tables (subscriptions, messages and notifications) and keeps its
// layouts.
func TestMigrateFromVersion1(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "portal.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := migrations.ReadFile("migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{string(first), "PRAGMA user_version = 1",
		`INSERT INTO layouts (subject, email, layout, updated_at) VALUES ('sub-1', '', '{}', '2026-12-01T00:00:00Z')`} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != 3 {
		t.Fatalf("version %d, %v", version, err)
	}
	if _, err := s.Layout(ctx, "sub-1"); err != nil {
		t.Errorf("layout lost: %v", err)
	}
	if err := s.SaveSubscription(ctx, Subscription{Subject: "sub-1", TokenHash: []byte("h"), TokenSealed: []byte("t"),
		RefreshSealed: []byte("r"), Lang: "fi"}); err != nil {
		t.Errorf("subscription after migration: %v", err)
	}
}
