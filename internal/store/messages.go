package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Message is a message from the suite's administrators to everyone, shown as a banner during its time window.
type Message struct {
	ID        int64
	Severity  string // info or warning
	TextFI    string
	TextEN    string
	Link      string // an http or https address, or ""
	Starts    time.Time
	Ends      time.Time
	CreatedBy string // the administrator's email address
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Text is the message in lang, or in the other language when it has none in lang.
func (m Message) Text(lang string) string {
	first, other := m.TextFI, m.TextEN
	if lang == "en" {
		first, other = other, first
	}
	if first != "" {
		return first
	}
	return other
}

// ActiveAt tells whether the message is shown at t.
func (m Message) ActiveAt(t time.Time) bool { return !t.Before(m.Starts) && t.Before(m.Ends) }

// Dismissal is one person's dismissal of a message.
type Dismissal struct {
	MessageID int64
	Subject   string
	Email     string
	At        time.Time
}

const messageColumns = "id, severity, text_fi, text_en, link, starts_at, ends_at, created_by, created_at, updated_at"

type scanner interface{ Scan(dest ...any) error }

func scanMessage(sc scanner) (Message, error) {
	var m Message
	var starts, ends, created, updated string
	if err := sc.Scan(&m.ID, &m.Severity, &m.TextFI, &m.TextEN, &m.Link, &starts, &ends, &m.CreatedBy, &created, &updated); err != nil {
		return Message{}, err
	}
	m.Starts, m.Ends, m.CreatedAt, m.UpdatedAt = parseTime(starts), parseTime(ends), parseTime(created), parseTime(updated)
	return m, nil
}

// stamp writes a time as the database keeps it: RFC 3339 in UTC, in whole seconds.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func (s *Store) messages(ctx context.Context, query string, args ...any) ([]Message, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Messages lists every message, the latest start first.
func (s *Store) Messages(ctx context.Context) ([]Message, error) {
	return s.messages(ctx, "SELECT "+messageColumns+" FROM messages ORDER BY starts_at DESC, id DESC")
}

// ActiveMessages lists the messages shown at a moment that the person has not dismissed: warnings first, then the
// latest start first.
func (s *Store) ActiveMessages(ctx context.Context, subject string, at time.Time) ([]Message, error) {
	all, err := s.messages(ctx, "SELECT "+messageColumns+` FROM messages WHERE NOT EXISTS
		(SELECT 1 FROM message_dismissals d WHERE d.message_id = messages.id AND d.subject = ?)
		ORDER BY CASE severity WHEN 'warning' THEN 0 ELSE 1 END, starts_at DESC, id DESC`, subject)
	if err != nil {
		return nil, err
	}
	var out []Message
	for _, m := range all {
		if m.ActiveAt(at) {
			out = append(out, m)
		}
	}
	return out, nil
}

// Message returns one message.
func (s *Store) Message(ctx context.Context, id int64) (Message, error) {
	m, err := scanMessage(s.db.QueryRowContext(ctx, "SELECT "+messageColumns+" FROM messages WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	return m, err
}

// SaveMessage adds a message (ID 0) or changes one, and returns its id. A changed message is shown again to the
// people who dismissed it. It returns ErrNotFound when the message to change is gone.
func (s *Store) SaveMessage(ctx context.Context, m Message) (int64, error) {
	now := s.now()
	if m.ID == 0 {
		res, err := s.db.ExecContext(ctx, `INSERT INTO messages
			(severity, text_fi, text_en, link, starts_at, ends_at, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.Severity, m.TextFI, m.TextEN, m.Link, stamp(m.Starts), stamp(m.Ends), m.CreatedBy, now, now)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE messages SET severity = ?, text_fi = ?, text_en = ?, link = ?, starts_at = ?, ends_at = ?,
		updated_at = ? WHERE id = ?`, m.Severity, m.TextFI, m.TextEN, m.Link, stamp(m.Starts), stamp(m.Ends), now, m.ID)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return 0, ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM message_dismissals WHERE message_id = ?", m.ID); err != nil {
		return 0, err
	}
	return m.ID, tx.Commit()
}

// EndMessage stops showing a message now, keeping who dismissed it. It returns ErrNotFound when the message is gone.
func (s *Store) EndMessage(ctx context.Context, id int64) error {
	now := s.now()
	res, err := s.db.ExecContext(ctx, `UPDATE messages SET ends_at = ?, starts_at = MIN(starts_at, ?), updated_at = ? WHERE id = ?`,
		now, now, now, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteMessage removes a message and its dismissals. It returns ErrNotFound when there is no such message.
func (s *Store) DeleteMessage(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM messages WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// DismissMessage records that the person dismissed a message; dismissing again changes nothing. It returns
// ErrNotFound when there is no such message.
func (s *Store) DismissMessage(ctx context.Context, id int64, subject, email string) error {
	if _, err := s.Message(ctx, id); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO message_dismissals (message_id, subject, email, dismissed_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (message_id, subject) DO NOTHING`, id, subject, email, s.now())
	return err
}

// Dismissals lists every dismissal, by message and subject.
func (s *Store) Dismissals(ctx context.Context) ([]Dismissal, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT message_id, subject, email, dismissed_at FROM message_dismissals ORDER BY message_id, subject")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Dismissal
	for rows.Next() {
		var d Dismissal
		var at string
		if err := rows.Scan(&d.MessageID, &d.Subject, &d.Email, &at); err != nil {
			return nil, err
		}
		d.At = parseTime(at)
		out = append(out, d)
	}
	return out, rows.Err()
}

// ReplaceMessages replaces every message and dismissal, as an import does. dismissals[i] are the dismissals of
// msgs[i]; their MessageID is not used. The messages get new ids.
func (s *Store) ReplaceMessages(ctx context.Context, msgs []Message, dismissals [][]Dismissal) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM messages"); err != nil {
		return err
	}
	for i, m := range msgs {
		created, updated := m.CreatedAt, m.UpdatedAt
		if created.IsZero() {
			created = s.Now()
		}
		if updated.IsZero() {
			updated = created
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO messages
			(severity, text_fi, text_en, link, starts_at, ends_at, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.Severity, m.TextFI, m.TextEN, m.Link, stamp(m.Starts), stamp(m.Ends), m.CreatedBy, stamp(created), stamp(updated))
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if i >= len(dismissals) {
			continue
		}
		for _, d := range dismissals[i] {
			at := d.At
			if at.IsZero() {
				at = s.Now()
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO message_dismissals (message_id, subject, email, dismissed_at) VALUES (?, ?, ?, ?)
				ON CONFLICT (message_id, subject) DO NOTHING`, id, d.Subject, d.Email, stamp(at)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
