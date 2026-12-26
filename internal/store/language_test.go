package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestLanguage(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "portal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Language(t.Context(), "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("before a choice: %v", err)
	}
	for _, lang := range []string{"fi", "en"} {
		if err := s.SaveLanguage(t.Context(), "sub-1", lang); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Language(t.Context(), "sub-1"); err != nil || got != lang {
			t.Errorf("got %q, %v, want %q", got, err, lang)
		}
	}
	if _, err := s.Language(t.Context(), "sub-2"); !errors.Is(err, ErrNotFound) {
		t.Errorf("another person: %v", err)
	}
	if err := s.SaveLanguage(t.Context(), "sub-1", "sv"); err == nil {
		t.Error("an unknown language was kept")
	}
}
