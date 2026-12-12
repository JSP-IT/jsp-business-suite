package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMessages(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }

	info, err := s.SaveMessage(ctx, Message{Severity: "info", TextFI: "Huoltokatko lauantaina", TextEN: "", Starts: now.Add(-time.Hour),
		Ends: now.Add(24 * time.Hour), CreatedBy: "admin@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	warning, _ := s.SaveMessage(ctx, Message{Severity: "warning", TextFI: "Varoitus", TextEN: "Warning", Link: "https://status.example.com",
		Starts: now.Add(-2 * time.Hour), Ends: now.Add(time.Hour)})
	s.SaveMessage(ctx, Message{Severity: "info", TextEN: "Later", Starts: now.Add(48 * time.Hour), Ends: now.Add(72 * time.Hour)})
	s.SaveMessage(ctx, Message{Severity: "info", TextEN: "Ended", Starts: now.Add(-72 * time.Hour), Ends: now.Add(-time.Hour)})

	active, err := s.ActiveMessages(ctx, "sub-1", now)
	if err != nil || len(active) != 2 || active[0].ID != warning || active[1].ID != info {
		t.Fatalf("active %+v %v", active, err)
	}
	if active[1].Text("en") != "Huoltokatko lauantaina" || active[0].Text("en") != "Warning" || active[0].Text("fi") != "Varoitus" {
		t.Error("texts")
	}
	if all, _ := s.Messages(ctx); len(all) != 4 || all[0].TextEN != "Later" {
		t.Errorf("all %+v", all)
	}

	// Dismissals are per person, and dismissing twice is fine.
	if err := s.DismissMessage(ctx, info, "sub-1", "maija@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := s.DismissMessage(ctx, info, "sub-1", "maija@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := s.DismissMessage(ctx, 999, "sub-1", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown message: %v", err)
	}
	if a, _ := s.ActiveMessages(ctx, "sub-1", now); len(a) != 1 || a[0].ID != warning {
		t.Errorf("after dismissing %+v", a)
	}
	if a, _ := s.ActiveMessages(ctx, "sub-2", now); len(a) != 2 {
		t.Errorf("another person %+v", a)
	}
	if d, _ := s.Dismissals(ctx); len(d) != 1 || d[0].Email != "maija@example.com" || !d[0].At.Equal(now) {
		t.Errorf("dismissals %+v", d)
	}

	// A changed message is shown again.
	m, _ := s.Message(ctx, info)
	m.TextEN = "Maintenance on Saturday"
	if _, err := s.SaveMessage(ctx, m); err != nil {
		t.Fatal(err)
	}
	if a, _ := s.ActiveMessages(ctx, "sub-1", now); len(a) != 2 {
		t.Errorf("after the change %+v", a)
	}
	if _, err := s.SaveMessage(ctx, Message{ID: 999, Severity: "info", Starts: now, Ends: now}); !errors.Is(err, ErrNotFound) {
		t.Errorf("changing an unknown message: %v", err)
	}

	// Ending keeps it, deleting removes it.
	if err := s.EndMessage(ctx, warning); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Message(ctx, warning); m.ActiveAt(now) || !m.Ends.Equal(now) {
		t.Errorf("ended %+v", m)
	}
	if err := s.DeleteMessage(ctx, info); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Message(ctx, info); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleted: %v", err)
	}
	if err := s.DeleteMessage(ctx, info); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting twice: %v", err)
	}

	// An import replaces everything.
	err = s.ReplaceMessages(ctx, []Message{{Severity: "warning", TextFI: "Tuotu", Starts: now, Ends: now.Add(time.Hour), CreatedAt: now.Add(-time.Hour)}},
		[][]Dismissal{{{Subject: "sub-9", Email: "pekka@example.com", At: now}}})
	if err != nil {
		t.Fatal(err)
	}
	all, _ := s.Messages(ctx)
	if len(all) != 1 || all[0].TextFI != "Tuotu" || !all[0].UpdatedAt.Equal(now.Add(-time.Hour)) {
		t.Errorf("replaced %+v", all)
	}
	if d, _ := s.Dismissals(ctx); len(d) != 1 || d[0].MessageID != all[0].ID || d[0].Subject != "sub-9" {
		t.Errorf("replaced dismissals %+v", d)
	}
}

func TestNotificationMarksAndPrefs(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }

	if _, err := s.NotificationPrefs(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no settings: %v", err)
	}
	if err := s.SaveNotificationPrefs(ctx, "sub-1", "maija@example.com", []byte(`{"appsOff":["quotes"]}`)); err != nil {
		t.Fatal(err)
	}
	if p, err := s.NotificationPrefs(ctx, "sub-1"); err != nil || string(p) != `{"appsOff":["quotes"]}` {
		t.Errorf("settings %s %v", p, err)
	}

	err = s.SaveNotificationMarks(ctx, "sub-1", "maija@example.com", []NotificationMark{
		{Module: "handovers", ItemID: "handover:7:ack", ItemTime: now.Add(-time.Hour), ReadAt: now},
		{Module: "equipment", ItemID: "loan:3:overdue", ItemTime: now.Add(-2 * time.Hour), ReadAt: now, DismissedAt: now},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A later mark of the same notification replaces the earlier one; marks long past are forgotten.
	err = s.SaveNotificationMarks(ctx, "sub-1", "maija@example.com", []NotificationMark{
		{Module: "handovers", ItemID: "handover:7:ack", ItemTime: now.Add(-time.Hour), ReadAt: now, DismissedAt: now},
		{Module: "handovers", ItemID: "old:1", ItemTime: now.Add(-MarkKeep - time.Hour), ReadAt: now},
	})
	if err != nil {
		t.Fatal(err)
	}
	marks, err := s.NotificationMarks(ctx, "sub-1")
	if err != nil || len(marks) != 2 {
		t.Fatalf("marks %+v %v", marks, err)
	}
	if m := marks["handovers|handover:7:ack"]; !m.DismissedAt.Equal(now) || !m.ItemTime.Equal(now.Add(-time.Hour)) {
		t.Errorf("mark %+v", m)
	}
	if m, _ := s.NotificationMarks(ctx, "sub-2"); len(m) != 0 {
		t.Error("another person's marks")
	}
	s.SaveNotificationMarks(ctx, "sub-0", "bea@example.com", []NotificationMark{{Module: "quotes", ItemID: "q:1", ItemTime: now}})

	people, err := s.NotificationPeople(ctx)
	if err != nil || len(people) != 2 || people[0].Subject != "sub-0" || people[0].Prefs != nil || people[0].Email != "bea@example.com" ||
		people[1].Email != "maija@example.com" || len(people[1].Marks) != 2 || people[1].Marks[0].Module != "equipment" ||
		string(people[1].Prefs) != `{"appsOff":["quotes"]}` {
		t.Fatalf("people %+v %v", people, err)
	}

	if err := s.ReplaceNotificationPerson(ctx, NotificationPerson{Subject: "sub-1", Email: "maija@example.com",
		Marks: []NotificationMark{{Module: "contracts", ItemID: "c:1", ItemTime: now, ReadAt: now}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NotificationPrefs(ctx, "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Error("settings kept after the replacement")
	}
	if m, _ := s.NotificationMarks(ctx, "sub-1"); len(m) != 1 || m["contracts|c:1"].ReadAt.IsZero() {
		t.Errorf("replaced marks %+v", m)
	}
}
