package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestLayouts(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "portal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Layout(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := s.SaveLayout(ctx, "sub-1", "a@example.com", []byte(`{"hidden":["quotes"]}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveLayout(ctx, "sub-1", "a@example.com", []byte(`{"hidden":["booking"]}`)); err != nil {
		t.Fatal(err)
	}
	v, err := s.Layout(ctx, "sub-1")
	if err != nil || string(v) != `{"hidden":["booking"]}` {
		t.Fatalf("got %q, %v", v, err)
	}
	if err := s.SaveLayout(ctx, "sub-0", "b@example.com", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	all, err := s.Layouts(ctx)
	if err != nil || len(all) != 2 || all[0].Subject != "sub-0" || all[1].Email != "a@example.com" || string(all[1].Layout) != `{"hidden":["booking"]}` {
		t.Fatalf("all layouts: %+v, %v", all, err)
	}
	if err := s.DeleteLayout(ctx, "sub-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Layout(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound after delete, got %v", err)
	}
}

func TestSettings(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SaveSetting(ctx, "default_layout", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if v, err := s.Setting(ctx, "default_layout"); err != nil || string(v) != `{}` {
		t.Fatalf("got %q, %v", v, err)
	}
	if err := s.DeleteSetting(ctx, "default_layout"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Setting(ctx, "default_layout"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestReopenKeepsData(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "portal.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveLayout(ctx, "sub-1", "", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Layout(ctx, "sub-1"); err != nil {
		t.Fatal(err)
	}
}
