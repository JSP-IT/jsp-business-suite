package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
)

// NotificationMark is a person's mark of one notification of an app: read, dismissed or both.
type NotificationMark struct {
	Module      string    // the app's module id, such as handovers
	ItemID      string    // the app's id of the notification
	ItemTime    time.Time // the notification's time when it was marked: a later time makes it new again
	ReadAt      time.Time // zero while unread
	DismissedAt time.Time // zero while not dismissed
}

// Key names the notification among a person's marks.
func (m NotificationMark) Key() string { return m.Module + "|" + m.ItemID }

// MarkKeep is how long a mark is kept after its notification's time: longer than the dashboard asks the apps for.
const MarkKeep = 90 * 24 * time.Hour

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return stamp(t)
}

func (s *Store) marks(ctx context.Context, query string, args ...any) ([]NotificationMark, []string, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var out []NotificationMark
	var subjects []string
	for rows.Next() {
		var m NotificationMark
		var subject, itemTime string
		var read, dismissed sql.NullString
		if err := rows.Scan(&subject, &m.Module, &m.ItemID, &itemTime, &read, &dismissed); err != nil {
			return nil, nil, err
		}
		m.ItemTime, m.ReadAt, m.DismissedAt = parseTime(itemTime), parseTime(read.String), parseTime(dismissed.String)
		out = append(out, m)
		subjects = append(subjects, subject)
	}
	return out, subjects, rows.Err()
}

// NotificationMarks returns a person's marks by their Key.
func (s *Store) NotificationMarks(ctx context.Context, subject string) (map[string]NotificationMark, error) {
	list, _, err := s.marks(ctx, `SELECT subject, module, item_id, item_time, read_at, dismissed_at FROM notification_marks
		WHERE subject = ?`, subject)
	if err != nil {
		return nil, err
	}
	out := make(map[string]NotificationMark, len(list))
	for _, m := range list {
		out[m.Key()] = m
	}
	return out, nil
}

// SaveNotificationMarks stores a person's marks, replacing the earlier marks of the same notifications, and forgets
// the person's marks that are older than MarkKeep.
func (s *Store) SaveNotificationMarks(ctx context.Context, subject, email string, marks []NotificationMark) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := saveMarks(ctx, tx, subject, email, marks); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM notification_marks WHERE subject = ? AND item_time < ?", subject,
		stamp(s.Now().Add(-MarkKeep))); err != nil {
		return err
	}
	return tx.Commit()
}

func saveMarks(ctx context.Context, tx *sql.Tx, subject, email string, marks []NotificationMark) error {
	for _, m := range marks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO notification_marks (subject, email, module, item_id, item_time, read_at, dismissed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (subject, module, item_id) DO UPDATE SET email = excluded.email, item_time = excluded.item_time,
			read_at = excluded.read_at, dismissed_at = excluded.dismissed_at`,
			subject, email, m.Module, m.ItemID, stamp(m.ItemTime), nullTime(m.ReadAt), nullTime(m.DismissedAt)); err != nil {
			return err
		}
	}
	return nil
}

// NotificationPrefs returns a person's notification settings, as JSON.
func (s *Store) NotificationPrefs(ctx context.Context, subject string) ([]byte, error) {
	var v []byte
	err := s.db.QueryRowContext(ctx, "SELECT prefs FROM notification_prefs WHERE subject = ?", subject).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}

// SaveNotificationPrefs stores a person's notification settings. The email is kept so that an export can name the
// person.
func (s *Store) SaveNotificationPrefs(ctx context.Context, subject, email string, prefs []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO notification_prefs (subject, email, prefs, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (subject) DO UPDATE SET email = excluded.email, prefs = excluded.prefs, updated_at = excluded.updated_at`,
		subject, email, prefs, s.now())
	return err
}

// NotificationPerson is one person's notification settings and marks, for the export.
type NotificationPerson struct {
	Subject string
	Email   string // the address saved with the settings or the marks
	Prefs   []byte // nil without settings of their own
	Marks   []NotificationMark
}

// NotificationPeople lists everyone who has notification settings or marks, by subject, with their marks by app and
// id.
func (s *Store) NotificationPeople(ctx context.Context) ([]NotificationPerson, error) {
	byID := map[string]*NotificationPerson{}
	var order []string
	person := func(subject, email string) *NotificationPerson {
		p, ok := byID[subject]
		if !ok {
			p = &NotificationPerson{Subject: subject}
			byID[subject] = p
			order = append(order, subject)
		}
		if p.Email == "" {
			p.Email = email
		}
		return p
	}
	rows, err := s.db.QueryContext(ctx, "SELECT subject, email, prefs FROM notification_prefs ORDER BY subject")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var subject, email string
		var prefs []byte
		if err := rows.Scan(&subject, &email, &prefs); err != nil {
			rows.Close()
			return nil, err
		}
		person(subject, email).Prefs = prefs
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	emails := map[string]string{}
	erows, err := s.db.QueryContext(ctx, "SELECT subject, MAX(email) FROM notification_marks GROUP BY subject")
	if err != nil {
		return nil, err
	}
	for erows.Next() {
		var subject, email string
		if err := erows.Scan(&subject, &email); err != nil {
			erows.Close()
			return nil, err
		}
		emails[subject] = email
	}
	if err := erows.Close(); err != nil {
		return nil, err
	}
	if err := erows.Err(); err != nil {
		return nil, err
	}
	list, subjects, err := s.marks(ctx, `SELECT subject, module, item_id, item_time, read_at, dismissed_at FROM notification_marks
		ORDER BY subject, module, item_id`)
	if err != nil {
		return nil, err
	}
	for i, m := range list {
		p := person(subjects[i], emails[subjects[i]])
		p.Marks = append(p.Marks, m)
	}
	out := make([]NotificationPerson, 0, len(order))
	for _, subject := range order {
		out = append(out, *byID[subject])
	}
	slices.SortFunc(out, func(a, b NotificationPerson) int { return strings.Compare(a.Subject, b.Subject) })
	return out, nil
}

// ReplaceNotificationPerson replaces a person's notification settings and marks, as an import does. Without prefs
// the person has the default settings.
func (s *Store) ReplaceNotificationPerson(ctx context.Context, p NotificationPerson) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM notification_marks WHERE subject = ?", p.Subject); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM notification_prefs WHERE subject = ?", p.Subject); err != nil {
		return err
	}
	if len(p.Prefs) > 0 {
		if _, err := tx.ExecContext(ctx, "INSERT INTO notification_prefs (subject, email, prefs, updated_at) VALUES (?, ?, ?, ?)",
			p.Subject, p.Email, p.Prefs, s.now()); err != nil {
			return err
		}
	}
	if err := saveMarks(ctx, tx, p.Subject, p.Email, p.Marks); err != nil {
		return err
	}
	return tx.Commit()
}
