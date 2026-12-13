// Package store keeps the dashboard's own data in SQLite: each person's dashboard layout, the suite-wide default
// layout, each person's calendar subscription, the administrators' messages and who dismissed them, and each person's
// notification settings and read and dismissed marks. The settings table also keeps the latest public releases of the
// desktop and mobile apps that the download page read from GitHub. The apps keep their own data, notifications
// included; the dashboard stores nothing else.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

//go:embed migrations/*.sql
var migrations embed.FS

// ErrNotFound is returned when there is no stored value.
var ErrNotFound = errors.New("not found")

// Store gives access to the database. All methods are safe for concurrent use.
type Store struct {
	db  *sql.DB
	Now func() time.Time
}

// Open opens, and creates or migrates, the database at path. ":memory:" gives a private in-memory database.
func Open(path string) (*Store, error) {
	dsn := "file::memory:"
	if path != ":memory:" {
		dsn = "file:" + (&url.URL{Path: path}).EscapedPath()
	}
	dsn += "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	if path != ":memory:" {
		dsn += "&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// One connection: SQLite has one writer anyway, and it keeps an in-memory database shared.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, Now: time.Now}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Ping checks that the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) migrate(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	slices.Sort(names)
	if version > len(names) {
		return fmt.Errorf("the database (version %d) is newer than this program (version %d)", version, len(names))
	}
	for i, name := range names[version:] {
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version+i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) now() string { return s.Now().UTC().Format(time.RFC3339) }

// Layout returns the layout a person has saved, as JSON.
func (s *Store) Layout(ctx context.Context, subject string) ([]byte, error) {
	var v []byte
	err := s.db.QueryRowContext(ctx, "SELECT layout FROM layouts WHERE subject = ?", subject).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}

// SaveLayout stores a person's layout. The email is kept so that a later export can name the person.
func (s *Store) SaveLayout(ctx context.Context, subject, email string, layout []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO layouts (subject, email, layout, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (subject) DO UPDATE SET email = excluded.email, layout = excluded.layout, updated_at = excluded.updated_at`,
		subject, email, layout, s.now())
	return err
}

// StoredLayout is one person's saved layout.
type StoredLayout struct {
	Subject string
	Email   string
	Layout  []byte
}

// Layouts lists every saved layout, by subject.
func (s *Store) Layouts(ctx context.Context) ([]StoredLayout, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT subject, email, layout FROM layouts ORDER BY subject")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoredLayout
	for rows.Next() {
		var l StoredLayout
		if err := rows.Scan(&l.Subject, &l.Email, &l.Layout); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// DeleteLayout forgets a person's layout, so the default applies again.
func (s *Store) DeleteLayout(ctx context.Context, subject string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM layouts WHERE subject = ?", subject)
	return err
}

// Setting returns a suite-wide setting.
func (s *Store) Setting(ctx context.Context, key string) ([]byte, error) {
	var v []byte
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}

// SaveSetting stores a suite-wide setting.
func (s *Store) SaveSetting(ctx context.Context, key string, value []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, value, s.now())
	return err
}

// DeleteSetting removes a suite-wide setting.
func (s *Store) DeleteSetting(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", key)
	return err
}
