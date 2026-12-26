package feed

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAgenda(t *testing.T) {
	var got *http.Request
	long := strings.Repeat("x", 161)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"contract":1,"app":"meeting-minutes","from":"2026-11-24","to":"2027-02-23","items":[
			{"id":"meeting:1","kind":"agenda","time":"2026-12-07T10:00:00+02:00","end":"2026-12-07T11:00:00+02:00","title":" Team meeting ","detail":"Room 2","tone":"neutral","url":"https://meetings.example.com/meetings/1"},
			{"id":"action:2","kind":"agenda","allDay":true,"time":"2027-02-23T00:00:00+02:00","end":"2027-03-01T00:00:00+02:00","title":"Send the offer","tone":"loud","url":"https://evil.example.com/x"},
			{"id":"action:3","kind":"agenda","allDay":true,"time":"2027-02-24T00:00:00+02:00","title":"After the range"},
			{"id":"booking:4","kind":"agenda","time":"2026-11-23T08:00:00+02:00","end":"2026-11-24T09:00:00+02:00","title":"Started before the range"},
			{"id":"booking:5","kind":"agenda","time":"2026-11-23T08:00:00+02:00","end":"2026-11-23T09:00:00+02:00","title":"Before the range"},
			{"id":"meeting:6","kind":"agenda","time":"2026-12-07T10:00:00+02:00","end":"2026-12-07T09:00:00+02:00","title":"Ends before it starts"},
			{"id":"meeting:1","kind":"agenda","time":"2026-12-08T10:00:00+02:00","title":"Duplicate id"},
			{"id":"Bad Id","kind":"agenda","time":"2026-12-08T10:00:00+02:00","title":"Bad id"},
			{"id":"done:7","kind":"activity","time":"2026-12-07T09:00:00+02:00","title":"Activity"},
			{"id":"meeting:8","kind":"agenda","time":"2026-12-07T10:00:00+02:00","title":"%s"},
			{"id":"meeting:9","kind":"agenda","time":"2026-12-07T10:00:00+02:00","title":"Long detail","detail":"%s"},
			{"id":"meeting:10","kind":"agenda","title":"No time"},
			{"id":"meeting:11","kind":"agenda","time":"2026-12-07T10:00:00+02:00","title":"   "}
		]}`, long, strings.Repeat("ä", 201))
	}))
	defer srv.Close()
	c := &Client{HTTP: srv.Client()}
	from := time.Date(2026, 11, 24, 15, 0, 0, 0, helsinki)
	a, err := c.Agenda(context.Background(), srv.URL, "https://meetings.example.com", "tok", "fi", "", from, from.AddDate(0, 0, 91))
	if err != nil {
		t.Fatal(err)
	}
	if q := got.URL.Query(); got.URL.Path != "/api/suite/agenda" || q.Get("from") != "2026-11-24" || q.Get("to") != "2027-02-23" ||
		q.Get("tz") != "Europe/Helsinki" || got.Header.Get("Authorization") != "Bearer tok" || got.Header.Get("Accept-Language") != "fi" || q.Has("scope") {
		t.Errorf("request: %s %v", got.URL, got.Header)
	}
	if _, err := c.Agenda(context.Background(), srv.URL, "https://meetings.example.com", "tok", "fi", ScopeAll, from, from); err != nil || got.URL.Query().Get("scope") != "all" {
		t.Errorf("request for everything: %s %v", got.URL, err)
	}
	var ids []string
	for _, it := range a.Items {
		ids = append(ids, it.ID)
	}
	if strings.Join(ids, ",") != "meeting:1,action:2,booking:4" {
		t.Fatalf("items: %v", ids)
	}
	if a.Items[0].Title != "Team meeting" || a.Items[0].URL != "https://meetings.example.com/meetings/1" || a.Items[0].End == nil {
		t.Errorf("first item: %+v", a.Items[0])
	}
	if a.Items[1].URL != "" || a.Items[1].Tone != "neutral" || a.Items[1].End != nil {
		t.Errorf("unsafe link, unknown tone or all-day end kept: %+v", a.Items[1])
	}
	if a.Items[0].Time.Location() != helsinki {
		t.Error("times are not in the suite's time zone")
	}

	// A range of more than 92 days, or a reversed one, is not asked.
	if _, err := c.Agenda(context.Background(), srv.URL, "", "tok", "fi", "", from, from.AddDate(0, 0, 92)); err == nil {
		t.Error("a range of 93 days was asked")
	}
	if _, err := c.Agenda(context.Background(), srv.URL, "", "tok", "fi", "", from, from.AddDate(0, 0, -1)); err == nil {
		t.Error("a reversed range was asked")
	}
}

func TestAgendaManyItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`{"contract":1,"items":[`)
		for i := range 600 {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, `{"id":"task:%d","kind":"agenda","allDay":true,"time":"2026-12-10T00:00:00+02:00","title":"Task %d"}`, i, i)
		}
		b.WriteString("]}")
		_, _ = w.Write([]byte(b.String()))
	}))
	defer srv.Close()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, helsinki)
	a, err := (&Client{}).Agenda(context.Background(), srv.URL, "", "tok", "en", "", from, from.AddDate(0, 0, 30))
	if err != nil || len(a.Items) != 500 {
		t.Fatalf("items: %v", err)
	}
}

func TestAgendaErrors(t *testing.T) {
	status := http.StatusOK
	body := `{"contract":2,"items":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c := &Client{}
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, helsinki)
	try := func() error {
		_, err := c.Agenda(context.Background(), srv.URL, "", "tok", "en", "", from, from)
		return err
	}
	if err := try(); !errors.Is(err, ErrInvalid) {
		t.Errorf("contract 2: %v", err)
	}
	body = `{"contract":1,"items":[` // cut short
	if err := try(); !errors.Is(err, ErrInvalid) {
		t.Errorf("broken JSON: %v", err)
	}
	for code, want := range map[int]error{http.StatusNotFound: ErrNotSupported, http.StatusForbidden: ErrForbidden,
		http.StatusInternalServerError: ErrUnavailable, http.StatusBadRequest: ErrUnavailable} {
		status = code
		if err := try(); !errors.Is(err, want) {
			t.Errorf("status %d: %v", code, err)
		}
	}
	srv.Close()
	if err := try(); !errors.Is(err, ErrUnavailable) {
		t.Errorf("app down: %v", err)
	}
}
