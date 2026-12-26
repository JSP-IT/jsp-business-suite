package store

import (
	"context"
	"database/sql"
	"errors"
)

// Language returns the language the person has chosen, or ErrNotFound when they have not chosen yet.
func (s *Store) Language(ctx context.Context, subject string) (string, error) {
	var lang string
	err := s.db.QueryRowContext(ctx, "SELECT lang FROM person_language WHERE subject = ?", subject).Scan(&lang)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return lang, err
}

// SaveLanguage keeps the language the person chose.
func (s *Store) SaveLanguage(ctx context.Context, subject, lang string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO person_language (subject, lang, chosen_at) VALUES (?, ?, ?)
		ON CONFLICT (subject) DO UPDATE SET lang = excluded.lang, chosen_at = excluded.chosen_at`, subject, lang, s.now())
	return err
}
