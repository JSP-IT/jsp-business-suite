package ical

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestEscape(t *testing.T) {
	cases := map[string]string{
		`a\b`:               `a\\b`,
		"a;b,c":             `a\;b\,c`,
		"line 1\nline 2":    `line 1\nline 2`,
		"crlf\r\nnext\rcr":  `crlf\nnext\ncr`,
		"tab\there":         "tab\there",
		"bell\x07 and \x7f": "bell  and  ",
		"Päätös: €100":      "Päätös: €100",
		"bad \xff byte":     "bad � byte",
	}
	for in, want := range cases {
		if got := Escape(in); got != want {
			t.Errorf("Escape(%q) = %q, want %q", in, got, want)
		}
	}
}

// unfold joins folded lines as a client does, after checking the line endings and lengths.
func unfold(t *testing.T, b []byte) []string {
	t.Helper()
	s := string(b)
	if !strings.HasSuffix(s, "\r\n") {
		t.Fatal("the file does not end with CRLF")
	}
	raw := strings.Split(strings.TrimSuffix(s, "\r\n"), "\r\n")
	var out []string
	for _, l := range raw {
		if strings.ContainsAny(l, "\r\n") {
			t.Errorf("bare CR or LF in %q", l)
		}
		if len(l) > 75 {
			t.Errorf("line of %d octets: %q", len(l), l)
		}
		if !utf8.ValidString(l) {
			t.Errorf("a fold split a UTF-8 sequence: %q", l)
		}
		if strings.HasPrefix(l, " ") {
			out[len(out)-1] += l[1:]
			continue
		}
		out = append(out, l)
	}
	return out
}

func TestCalendar(t *testing.T) {
	hel, _ := time.LoadLocation("Europe/Helsinki")
	long := strings.Repeat("Säännöllinen tarkastus ", 12) // multibyte text across several folds
	c := Calendar{
		ProdID: "-//JSP-IT//JSP-IT Business Suite//EN", Name: "JSP-IT Business Suite", TimeZone: "Europe/Helsinki",
		Refresh: 30 * time.Minute, Stamp: time.Date(2026, 12, 8, 10, 0, 0, 0, hel),
		Events: []Event{
			{UID: "contract-reminder.deadline:42:notice@suite.example.test", Start: time.Date(2026, 12, 31, 0, 0, 0, 0, hel),
				AllDay: true, Summary: "Notice period ends: Cleaning, Inc.", Description: "Notify by email\nContract Reminder",
				URL: "https://contracts.example.test/contracts/42", Categories: []string{"Contract Reminder"}},
			{UID: "meeting-minutes.meeting:12@suite.example.test", Start: time.Date(2026, 12, 9, 10, 0, 0, 0, hel),
				End: time.Date(2026, 12, 9, 11, 30, 0, 0, hel), Summary: long, URL: "javascript:alert(1)",
				Categories: []string{"Meeting Minutes"}},
			{UID: "office-booking.booking:7@suite.example.test", Start: time.Date(2026, 12, 10, 8, 0, 0, 0, hel), Summary: "Desk 4"},
		},
	}
	lines := unfold(t, c.Bytes())
	text := "\n" + strings.Join(lines, "\n") + "\n"
	for _, want := range []string{
		"\nBEGIN:VCALENDAR\nVERSION:2.0\nPRODID:-//JSP-IT//JSP-IT Business Suite//EN\n",
		"\nX-WR-CALNAME:JSP-IT Business Suite\n", "\nX-WR-TIMEZONE:Europe/Helsinki\n",
		"\nREFRESH-INTERVAL;VALUE=DURATION:PT30M\n", "\nX-PUBLISHED-TTL:PT30M\n",
		// All-day: dates, the next day as the end, transparent.
		"\nUID:contract-reminder.deadline:42:notice@suite.example.test\nDTSTAMP:20261208T080000Z\nDTSTART;VALUE=DATE:20261231\nDTEND;VALUE=DATE:20270101\n",
		"\nSUMMARY:Notice period ends: Cleaning\\, Inc.\n", "\nDESCRIPTION:Notify by email\\nContract Reminder\n",
		"\nURL:https://contracts.example.test/contracts/42\nCATEGORIES:Contract Reminder\nSTATUS:CONFIRMED\nTRANSP:TRANSPARENT\nEND:VEVENT\n",
		// Timed: UTC.
		"\nDTSTART:20261209T080000Z\nDTEND:20261209T093000Z\n",
		"\nSUMMARY:" + strings.TrimSpace(long) + " \n",
		// No end: it ends when it starts.
		"\nDTSTART:20261210T060000Z\nDTEND:20261210T060000Z\nSUMMARY:Desk 4\nSTATUS:CONFIRMED\nEND:VEVENT\n",
		"\nEND:VCALENDAR\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("calendar lacks %q", want)
		}
	}
	if strings.Contains(text, "javascript") {
		t.Error("a URL that is not http or https was written")
	}
	if strings.Count(text, "BEGIN:VEVENT") != 3 || strings.Count(text, "TRANSP:TRANSPARENT") != 1 {
		t.Errorf("events: %s", text)
	}
}

func TestFolding(t *testing.T) {
	// Every position of a fold against two-, three- and four-octet characters.
	for _, ch := range []string{"ä", "€", "😀"} {
		for pad := 0; pad < 4; pad++ {
			value := strings.Repeat("x", pad) + strings.Repeat(ch, 60)
			c := Calendar{ProdID: "p", Stamp: time.Unix(0, 0), Events: []Event{{UID: "u", Start: time.Unix(0, 0), Summary: value}}}
			lines := unfold(t, c.Bytes())
			found := false
			for _, l := range lines {
				if l == "SUMMARY:"+value {
					found = true
				}
			}
			if !found {
				t.Errorf("%s with %d: the summary does not unfold to the value", ch, pad)
			}
		}
	}
	// A line of exactly 75 octets is not folded.
	var w writer
	w.line(strings.Repeat("a", 75))
	if w.b.String() != strings.Repeat("a", 75)+"\r\n" {
		t.Errorf("75 octets: %q", w.b.String())
	}
	w = writer{}
	w.line(strings.Repeat("a", 76))
	if w.b.String() != strings.Repeat("a", 75)+"\r\n a\r\n" {
		t.Errorf("76 octets: %q", w.b.String())
	}
}

func TestDuration(t *testing.T) {
	cases := map[time.Duration]string{30 * time.Minute: "PT30M", time.Hour: "PT1H", 25*time.Hour + 30*time.Second: "P1DT1H30S", 24 * time.Hour: "P1D"}
	for d, want := range cases {
		if got := duration(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}
