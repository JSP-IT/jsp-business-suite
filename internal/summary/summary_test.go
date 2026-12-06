package summary

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	var gotAuth, gotLang string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotLang = r.Header.Get("Authorization"), r.Header.Get("Accept-Language")
		switch r.URL.Path {
		case "/api/suite/summary":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"contract":1,"app":"contract-reminder","items":[
				{"id":"due","label":" Due soon ","value":3,"tone":"warning","url":"https://contracts.example.com/contracts?f=due"},
				{"id":"zero","label":"None","value":0,"tone":"danger","url":"https://evil.example.com/"},
				{"id":"Bad-Id","label":"x","value":1,"tone":"neutral"},
				{"id":"odd","label":"Odd","value":1,"tone":"purple","url":"https://contracts.example.com"},
				{"id":"good","label":"` + strings.Repeat("é", 130) + `","value":5,"tone":"good"},
				{"id":"fifth","label":"Too many","value":1,"tone":"neutral"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &Client{}
	s, err := c.Fetch(context.Background(), srv.URL, "https://contracts.example.com", "tok", "fi")
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer tok" || gotLang != "fi" {
		t.Errorf("request headers: %q %q", gotAuth, gotLang)
	}
	if len(s.Items) != 4 {
		t.Fatalf("items: %+v", s.Items)
	}
	due, zero, odd, good := s.Items[0], s.Items[1], s.Items[2], s.Items[3]
	if due.Label != "Due soon" || due.URL == "" || due.Tone != "warning" {
		t.Errorf("due: %+v", due)
	}
	if zero.Tone != "neutral" || zero.URL != "" {
		t.Errorf("a zero value keeps an alarming tone or a foreign link: %+v", zero)
	}
	if odd.Tone != "neutral" || odd.URL != "https://contracts.example.com" {
		t.Errorf("odd: %+v", odd)
	}
	if n := len([]rune(good.Label)); n != maxLabelLen || !strings.HasSuffix(good.Label, "…") {
		t.Errorf("long label: %d runes", n)
	}
}

func TestFetchErrors(t *testing.T) {
	status := http.StatusForbidden
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != http.StatusOK {
			w.WriteHeader(status)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c := &Client{Timeout: time.Second}
	ctx := context.Background()
	if _, err := c.Fetch(ctx, srv.URL, "x", "t", "en"); !errors.Is(err, ErrForbidden) {
		t.Errorf("403: %v", err)
	}
	status = http.StatusUnauthorized
	if _, err := c.Fetch(ctx, srv.URL, "x", "t", "en"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("401: %v", err)
	}
	status, body = http.StatusOK, `{"contract":2,"items":[]}`
	if _, err := c.Fetch(ctx, srv.URL, "x", "t", "en"); !errors.Is(err, ErrInvalid) {
		t.Errorf("wrong contract: %v", err)
	}
	body = `not json`
	if _, err := c.Fetch(ctx, srv.URL, "x", "t", "en"); !errors.Is(err, ErrInvalid) {
		t.Errorf("not JSON: %v", err)
	}
	if _, err := c.Fetch(ctx, "http://127.0.0.1:1", "x", "t", "en"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("unreachable: %v", err)
	}
}

func TestCache(t *testing.T) {
	now := time.Unix(1000, 0)
	c := &Cache{TTL: 30 * time.Second, Now: func() time.Time { return now }}
	s := &Summary{App: "a"}
	c.Put("sess1|a|fi", s)
	c.Put("sess2|a|fi", s)
	if got, ok := c.Get("sess1|a|fi"); !ok || got != s {
		t.Error("fresh entry missing")
	}
	now = now.Add(31 * time.Second)
	if _, ok := c.Get("sess1|a|fi"); ok {
		t.Error("stale entry returned")
	}
	now = now.Add(-31 * time.Second)
	c.Forget("sess2|")
	if _, ok := c.Get("sess2|a|fi"); ok {
		t.Error("forgotten entry returned")
	}
	off := &Cache{}
	off.Put("k", s)
	if _, ok := off.Get("k"); ok {
		t.Error("cache with no TTL stored an entry")
	}
}
