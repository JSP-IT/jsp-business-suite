package feed

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var helsinki = mustZone("Europe/Helsinki")

func mustZone(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

func TestFetch(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contract":1,"app":"meeting-minutes","date":"2026-12-07","items":[
			{"id":"meeting:1","kind":"agenda","time":"2026-12-07T10:00:00+02:00","end":"2026-12-07T11:00:00+02:00","title":"Team meeting","tone":"neutral","url":"https://meetings.example.com/meetings/1"},
			{"id":"action:2","kind":"agenda","allDay":true,"time":"2026-12-07T00:00:00+02:00","title":"Send the offer","tone":"warning","url":"https://evil.example.com/x"},
			{"id":"done:3","kind":"activity","time":"2026-12-07T09:00:00+02:00","title":"Action item done","tone":"loud","url":"https://meetings.example.com/actions"},
			{"id":"future:4","kind":"activity","time":"2026-12-07T15:00:00+02:00","title":"Not yet"},
			{"id":"other-day:5","kind":"agenda","allDay":true,"time":"2026-12-08T00:00:00+02:00","title":"Tomorrow"},
			{"id":"Bad ID","kind":"agenda","time":"2026-12-07T10:00:00+02:00","title":"x"},
			{"id":"kind:6","kind":"note","time":"2026-12-07T10:00:00+02:00","title":"x"},
			{"id":"meeting:1","kind":"agenda","time":"2026-12-07T12:00:00+02:00","title":"Duplicate id"}
		]}`))
	}))
	defer srv.Close()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, helsinki)
	c := &Client{Now: func() time.Time { return now }}
	f, err := c.Fetch(context.Background(), srv.URL, "https://meetings.example.com", "tok", "fi", now)
	if err != nil {
		t.Fatal(err)
	}
	q := got.URL.Query()
	if q.Get("date") != "2026-12-07" || q.Get("tz") != "Europe/Helsinki" || got.Header.Get("Authorization") != "Bearer tok" ||
		got.Header.Get("Accept-Language") != "fi" || got.URL.Path != "/api/suite/feed" {
		t.Fatalf("request: %s %v", got.URL, got.Header)
	}
	ids := []string{}
	for _, it := range f.Items {
		ids = append(ids, it.ID)
	}
	if strings.Join(ids, ",") != "meeting:1,action:2,done:3" {
		t.Fatalf("items %v", ids)
	}
	if f.Items[1].URL != "" {
		t.Fatal("a link outside the app was kept")
	}
	if f.Items[2].Tone != "neutral" {
		t.Fatal("an unknown tone was kept")
	}
	if f.Items[0].End == nil || f.Items[0].End.Hour() != 11 {
		t.Fatal("end was lost")
	}
}

func TestFetchErrors(t *testing.T) {
	for status, want := range map[int]error{404: ErrNotSupported, 403: ErrForbidden, 500: ErrUnavailable} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		_, err := (&Client{}).Fetch(context.Background(), srv.URL, "https://x.example.com", "t", "en", time.Now())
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
}

func TestCleanKeepsLongBookingThatStartedYesterday(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, helsinki)
	start := day.Add(-2 * time.Hour)
	end := day.Add(3 * time.Hour)
	items := clean([]Item{{ID: "b:1", Kind: Agenda, Time: start, End: &end, Title: "Desk"}}, "https://b.example.com", day, day.Add(12*time.Hour))
	if len(items) != 1 {
		t.Fatal("a booking going on during the day was dropped")
	}
}

func TestCleanLimitsAndShortens(t *testing.T) {
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, helsinki)
	var in []Item
	for i := range 60 {
		in = append(in, Item{ID: "i:" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Kind: Agenda, AllDay: true, Time: day,
			Title: strings.Repeat("x", 300)})
	}
	out := clean(in, "https://x.example.com", day, day)
	if len(out) != MaxItems {
		t.Fatalf("got %d items", len(out))
	}
	if n := len([]rune(out[0].Title)); n != maxTitleLen {
		t.Fatalf("title has %d characters", n)
	}
}

func TestMerge(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 12, 7, h, 0, 0, 0, helsinki) }
	d := Merge([]Entry{
		{Module: "booking", Item: Item{ID: "b", Kind: Agenda, Time: at(14)}},
		{Module: "meetings", Item: Item{ID: "m", Kind: Agenda, Time: at(9)}},
		{Module: "contracts", Item: Item{ID: "c", Kind: Agenda, AllDay: true, Time: at(0)}},
		{Module: "checklists", Item: Item{ID: "x", Kind: Activity, Time: at(8)}},
		{Module: "quotes", Item: Item{ID: "q", Kind: Activity, Time: at(10)}},
	})
	if d.Len() != 5 || len(d.AllDay) != 1 || d.Timed[0].ID != "m" || d.Timed[1].ID != "b" || d.Activity[0].ID != "q" {
		t.Fatalf("merge: %+v", d)
	}
}
