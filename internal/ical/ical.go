// Package ical writes iCalendar (RFC 5545) files: the read-only calendar that a person subscribes to.
package ical

import (
	"bytes"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Event is one VEVENT.
type Event struct {
	UID string
	// Start is the start of a timed event, or any time on the day of an all-day event: the day is taken in Start's
	// location.
	Start time.Time
	// End is the end of a timed event; zero means it ends when it starts. All-day events last one day.
	End         time.Time
	AllDay      bool
	Summary     string
	Description string
	// URL is the event's page; anything but an absolute http or https URL is left out.
	URL        string
	Categories []string
}

// Calendar is a whole VCALENDAR.
type Calendar struct {
	ProdID   string
	Name     string
	TimeZone string // IANA name, for X-WR-TIMEZONE
	// Refresh is how often clients should fetch the calendar again (REFRESH-INTERVAL and X-PUBLISHED-TTL).
	Refresh time.Duration
	// Stamp is the DTSTAMP of every event: when the calendar was made.
	Stamp  time.Time
	Events []Event
}

const (
	utcLayout  = "20060102T150405Z"
	dateLayout = "20060102"
	maxOctets  = 75
)

// Bytes writes the calendar with CRLF line endings and lines folded at 75 octets.
func (c Calendar) Bytes() []byte {
	var w writer
	w.line("BEGIN:VCALENDAR")
	w.line("VERSION:2.0")
	w.line("PRODID:" + clean(c.ProdID))
	w.line("CALSCALE:GREGORIAN")
	w.line("METHOD:PUBLISH")
	if c.Name != "" {
		w.line("X-WR-CALNAME:" + Escape(c.Name))
	}
	if c.TimeZone != "" {
		w.line("X-WR-TIMEZONE:" + Escape(c.TimeZone))
	}
	if c.Refresh > 0 {
		d := duration(c.Refresh)
		w.line("REFRESH-INTERVAL;VALUE=DURATION:" + d)
		w.line("X-PUBLISHED-TTL:" + d)
	}
	stamp := c.Stamp.UTC().Format(utcLayout)
	for _, e := range c.Events {
		w.line("BEGIN:VEVENT")
		w.line("UID:" + Escape(e.UID))
		w.line("DTSTAMP:" + stamp)
		if e.AllDay {
			day := time.Date(e.Start.Year(), e.Start.Month(), e.Start.Day(), 0, 0, 0, 0, time.UTC)
			w.line("DTSTART;VALUE=DATE:" + day.Format(dateLayout))
			w.line("DTEND;VALUE=DATE:" + day.AddDate(0, 0, 1).Format(dateLayout))
		} else {
			end := e.End
			if end.IsZero() || end.Before(e.Start) {
				end = e.Start
			}
			w.line("DTSTART:" + e.Start.UTC().Format(utcLayout))
			w.line("DTEND:" + end.UTC().Format(utcLayout))
		}
		w.line("SUMMARY:" + Escape(e.Summary))
		if e.Description != "" {
			w.line("DESCRIPTION:" + Escape(e.Description))
		}
		if u, ok := webURL(e.URL); ok {
			w.line("URL:" + u)
		}
		if len(e.Categories) > 0 {
			cats := make([]string, len(e.Categories))
			for i, c := range e.Categories {
				cats[i] = Escape(c)
			}
			w.line("CATEGORIES:" + strings.Join(cats, ","))
		}
		w.line("STATUS:CONFIRMED")
		if e.AllDay {
			w.line("TRANSP:TRANSPARENT")
		}
		w.line("END:VEVENT")
	}
	w.line("END:VCALENDAR")
	return w.b.Bytes()
}

type writer struct{ b bytes.Buffer }

// line writes one content line, folded so that no line is longer than 75 octets without its CRLF. A fold never
// splits a UTF-8 sequence; the continuation lines start with a space.
func (w *writer) line(s string) {
	limit := maxOctets
	for len(s) > limit {
		cut := limit
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		w.b.WriteString(s[:cut])
		w.b.WriteString("\r\n ")
		s = s[cut:]
		limit = maxOctets - 1
	}
	w.b.WriteString(s)
	w.b.WriteString("\r\n")
}

// Escape makes text safe for a TEXT value: backslash, semicolon, comma and newline are escaped, a CRLF or CR
// becomes a newline, and other control characters become spaces.
func Escape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == ';':
			b.WriteString(`\;`)
		case r == ',':
			b.WriteString(`\,`)
		case r == '\r':
			if i < len(s) && s[i] == '\n' {
				i++
			}
			b.WriteString(`\n`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || r == 0x2028 || r == 0x2029:
			b.WriteByte(' ')
		default:
			b.WriteRune(r) // invalid UTF-8 becomes U+FFFD
		}
	}
	return b.String()
}

// clean drops control characters from a value that is not TEXT.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

// webURL accepts only an absolute http or https URL without control characters or spaces.
func webURL(raw string) (string, bool) {
	if raw == "" || strings.ContainsFunc(raw, func(r rune) bool { return r <= 0x20 || r == 0x7f || r > 0x7e }) {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	return raw, true
}

// duration writes a positive duration in the iCalendar form, such as PT30M or P1D.
func duration(d time.Duration) string {
	secs := int64(d / time.Second)
	if secs <= 0 {
		secs = 1
	}
	var b strings.Builder
	b.WriteByte('P')
	if days := secs / 86400; days > 0 {
		b.WriteString(strconv.FormatInt(days, 10) + "D")
		secs %= 86400
	}
	if secs > 0 {
		b.WriteByte('T')
		if h := secs / 3600; h > 0 {
			b.WriteString(strconv.FormatInt(h, 10) + "H")
		}
		if m := secs % 3600 / 60; m > 0 {
			b.WriteString(strconv.FormatInt(m, 10) + "M")
		}
		if s := secs % 60; s > 0 {
			b.WriteString(strconv.FormatInt(s, 10) + "S")
		}
	}
	return b.String()
}
