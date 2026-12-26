package demo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDo(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		switch r.Header.Get("Authorization") {
		case "Bearer viewer":
			w.WriteHeader(http.StatusForbidden)
		case "Bearer old":
			w.WriteHeader(http.StatusNotFound)
		case "Bearer broken":
			_, _ = w.Write([]byte(`{"contract":2,"demo":{"present":true,"items":1}}`))
		case "Bearer down":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			_, _ = w.Write([]byte(`{"contract":1,"app":"x","demo":{"present":true,"items":42}}`))
		}
	}))
	defer srv.Close()
	c := &Client{}
	ctx := context.Background()

	st, err := c.Do(ctx, Add, srv.URL, "admin", "fi", "Europe/Helsinki")
	if err != nil || !st.Present || st.Items != 42 {
		t.Fatalf("add: %+v %v", st, err)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/api/suite/demo" || got.URL.Query().Get("tz") != "Europe/Helsinki" ||
		got.Header.Get("Accept-Language") != "fi" || got.Header.Get("Content-Type") != "" {
		t.Errorf("request: %s %s %v", got.Method, got.URL, got.Header)
	}
	if _, err := c.Do(ctx, Remove, srv.URL, "admin", "en", "UTC"); err != nil || got.Method != http.MethodDelete || got.URL.RawQuery != "" {
		t.Errorf("remove: %v %s %s", err, got.Method, got.URL)
	}
	for token, want := range map[string]error{"viewer": ErrForbidden, "old": ErrNotSupported, "broken": ErrInvalid, "down": ErrUnavailable} {
		if _, err := c.Do(ctx, Get, srv.URL, token, "en", "UTC"); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", token, err, want)
		}
	}
	if _, err := c.Do(ctx, http.MethodPut, srv.URL, "admin", "en", "UTC"); err == nil {
		t.Error("an unknown request was sent")
	}
	if _, err := c.Do(ctx, Get, "http://127.0.0.1:1", "admin", "en", "UTC"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("unreachable: %v", err)
	}
}

func TestLink(t *testing.T) {
	var got *http.Request
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		if r.Header.Get("Authorization") == "Bearer old" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"contract":1,"app":"x","demo":{"present":true,"items":42}}`))
	}))
	defer srv.Close()
	c := &Client{}
	links := map[string]string{"quotation-clubroom": "https://quotes.example.test/quotes/4"}
	if err := c.Link(context.Background(), srv.URL, "admin", links); err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPut || got.URL.Path != "/api/suite/demo/links" || got.Header.Get("Content-Type") != "application/json" ||
		body != `{"links":{"quotation-clubroom":"https://quotes.example.test/quotes/4"}}` {
		t.Errorf("request: %s %s %v %s", got.Method, got.URL, got.Header, body)
	}
	if err := c.Link(context.Background(), srv.URL, "old", links); !errors.Is(err, ErrNotSupported) {
		t.Errorf("an app without links: %v", err)
	}
}
