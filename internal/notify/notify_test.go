package notify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contract":1,"app":"handover-log",
			"kinds":[{"id":"handover_to_acknowledge","label":"Handovers to acknowledge"},{"id":"Bad Kind","label":"x"},{"id":"follow_up_assigned","label":""}],
			"items":[
			{"id":"handover:7:ack","kind":"handover_to_acknowledge","severity":"warning","title":"  Evening shift\n handover ","time":"2026-12-12T08:00:00+02:00","url":"https://handovers.example.com/handovers/7"},
			{"id":"follow-up:3","kind":"follow_up_assigned","severity":"loud","title":"Order new filters","detail":"From the night shift","time":"2026-12-12T09:30:00+02:00","url":"https://evil.example.com/x"},
			{"id":"old:1","kind":"handover_to_acknowledge","title":"Too old","time":"2026-11-01T08:00:00+02:00"},
			{"id":"future:1","kind":"handover_to_acknowledge","title":"Not yet","time":"2026-12-12T18:00:00+02:00"},
			{"id":"Bad ID","kind":"x","title":"x","time":"2026-12-12T08:00:00+02:00"},
			{"id":"kind:1","kind":"Bad-Kind","title":"x","time":"2026-12-12T08:00:00+02:00"},
			{"id":"empty:1","kind":"x","title":"  ","time":"2026-12-12T08:00:00+02:00"},
			{"id":"handover:7:ack","kind":"handover_to_acknowledge","title":"Duplicate id","time":"2026-12-12T08:00:00+02:00"},
			{"id":"amendment:2","kind":"amendment_to_acknowledge","severity":"danger","title":"Correction","time":"2026-12-11T15:00:00Z"}
		]}`))
	}))
	defer srv.Close()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	since := now.Add(-Window)
	c := &Client{Now: func() time.Time { return now }}
	a, err := c.Fetch(context.Background(), srv.URL, "https://handovers.example.com", "tok", "fi", since)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL.Path != "/api/suite/notifications" || got.URL.Query().Get("since") != "2026-11-12T10:00:00Z" ||
		got.Header.Get("Authorization") != "Bearer tok" || got.Header.Get("Accept-Language") != "fi" {
		t.Fatalf("request: %s %v", got.URL, got.Header)
	}
	ids := []string{}
	for _, it := range a.Items {
		ids = append(ids, it.ID)
	}
	// The newest first.
	if strings.Join(ids, ",") != "follow-up:3,handover:7:ack,amendment:2" {
		t.Fatalf("items %v", ids)
	}
	if a.Items[0].URL != "" || a.Items[0].Severity != Info {
		t.Errorf("a link outside the app or an unknown severity was kept: %+v", a.Items[0])
	}
	if a.Items[1].Title != "Evening shift handover" || a.Items[1].Time.Location() != time.UTC || a.Items[1].Time.Hour() != 6 {
		t.Errorf("item not cleaned: %+v", a.Items[1])
	}
	kinds := []string{}
	for _, k := range a.Kinds {
		kinds = append(kinds, k.ID+"="+k.Label)
	}
	// A kind without a label is named by its id, and a kind that only an item names is added.
	want := []string{"handover_to_acknowledge=Handovers to acknowledge", "follow_up_assigned=follow_up_assigned", "amendment_to_acknowledge=amendment_to_acknowledge"}
	if !slices.Equal(kinds, want) {
		t.Errorf("kinds %v", kinds)
	}
}

func TestFetchErrors(t *testing.T) {
	for status, want := range map[int]error{404: ErrNotSupported, 405: ErrNotSupported, 403: ErrForbidden, 401: ErrUnavailable, 500: ErrUnavailable} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		_, err := (&Client{}).Fetch(context.Background(), srv.URL, "https://x.example.com", "t", "en", time.Now().Add(-time.Hour))
		srv.Close()
		if !errors.Is(err, want) {
			t.Errorf("status %d: got %v, want %v", status, err, want)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"contract":2,"items":[]}`))
	}))
	defer srv.Close()
	if _, err := (&Client{}).Fetch(context.Background(), srv.URL, "https://x.example.com", "t", "en", time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("contract 2: %v", err)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer slow.Close()
	if _, err := (&Client{Timeout: 50 * time.Millisecond}).Fetch(context.Background(), slow.URL, "https://x.example.com", "t", "en", time.Now()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("slow app: %v", err)
	}
}

func TestCleanLimits(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	var in []Item
	for i := range 120 {
		in = append(in, Item{ID: "i:" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Kind: "k", Time: now.Add(-time.Duration(i) * time.Minute),
			Title: strings.Repeat("x", 300), Detail: strings.Repeat("y", 300)})
	}
	out := clean(in, "https://x.example.com", now.Add(-Window), now)
	if len(out) != MaxItems {
		t.Fatalf("got %d items", len(out))
	}
	if n := len([]rune(out[0].Title)); n != maxTitleLen {
		t.Errorf("title has %d characters", n)
	}
	if n := len([]rune(out[0].Detail)); n != maxDetailLen {
		t.Errorf("detail has %d characters", n)
	}
}

func TestPrefs(t *testing.T) {
	p := ParsePrefs([]byte(`{"appsOff":["quotes","quotes","Bad"],"kindsOff":{"handovers":["follow_up_due","x y"],"nope!":["a"],"checklists":[]}}`))
	if !slices.Equal(p.AppsOff, []string{"quotes"}) || len(p.KindsOff) != 1 || !slices.Equal(p.KindsOff["handovers"], []string{"follow_up_due"}) {
		t.Fatalf("parsed %+v", p)
	}
	if p.AppOn("quotes") || !p.AppOn("handovers") || p.Allows("handovers", "follow_up_due") || !p.Allows("handovers", "handover_to_acknowledge") ||
		p.Allows("quotes", "anything") {
		t.Error("allows")
	}
	if string(p.JSON()) != `{"appsOff":["quotes"],"kindsOff":{"handovers":["follow_up_due"]}}` {
		t.Errorf("JSON %s", p.JSON())
	}
	if k := p.Known([]string{"handovers"}); len(k.AppsOff) != 0 || len(k.KindsOff) != 1 {
		t.Errorf("known %+v", k)
	}
	if !ParsePrefs([]byte(`not json`)).IsZero() || !ParsePrefs(nil).IsZero() || string(Prefs{}.JSON()) != `{}` {
		t.Error("default settings")
	}
	if !ValidID("handover:7:ack") || ValidID("Bad ID") {
		t.Error("ValidID")
	}
}
