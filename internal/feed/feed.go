// Package feed fetches each app's items for the dashboard's "Today" feed (integration contract 1, feed endpoint) and
// each app's agenda over a range of days for the calendar subscriptions (agenda endpoint).
package feed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Item is one entry of an app's feed.
type Item struct {
	ID     string     `json:"id"`
	Kind   string     `json:"kind"`
	Time   time.Time  `json:"time"`
	End    *time.Time `json:"end,omitempty"`
	AllDay bool       `json:"allDay"`
	Title  string     `json:"title"`
	Detail string     `json:"detail"`
	Tone   string     `json:"tone"`
	URL    string     `json:"url"`
	// Mine tells whether the item is the person's own; nil when the app does not tell.
	Mine *bool `json:"mine,omitempty"`
}

// Feed is an app's answer.
type Feed struct {
	Contract int    `json:"contract"`
	App      string `json:"app"`
	Date     string `json:"date"`
	Items    []Item `json:"items"`
}

// Kinds of items.
const (
	Agenda   = "agenda"
	Activity = "activity"
)

// Errors the dashboard tells apart.
var (
	ErrNotSupported = errors.New("app has no feed")
	ErrUnavailable  = errors.New("app is not reachable")
	ErrForbidden    = errors.New("no access")
	ErrInvalid      = errors.New("app gave an invalid answer")
)

const (
	MaxItems     = 50
	maxBody      = 256 << 10
	maxTitleLen  = 160
	maxDetailLen = 200
)

var idPattern = regexp.MustCompile(`^[a-z0-9_.:-]{1,80}$`)

// Client fetches feeds.
type Client struct {
	HTTP    *http.Client
	Timeout time.Duration
	Now     func() time.Time
}

// Fetch asks one app for the items of day (a date in loc). baseURL is where the portal reaches the app;
// publicURL is the app's public base URL, the only allowed prefix of item links.
func (c *Client) Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string, day time.Time) (*Feed, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 4 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	q := url.Values{"date": {day.Format(time.DateOnly)}, "tz": {day.Location().String()}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/suite/feed?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", lang)
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNotSupported
	case resp.StatusCode == http.StatusForbidden:
		return nil, ErrForbidden
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var f Feed
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&f); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if f.Contract != 1 {
		return nil, fmt.Errorf("%w: contract %d", ErrInvalid, f.Contract)
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	f.Items = clean(f.Items, publicURL, day, now())
	return &f, nil
}

// clean keeps well-formed items of the day: it drops unknown kinds, links outside the app, activity that has
// not happened yet and items of other days, and shortens long texts.
func clean(in []Item, publicURL string, day, now time.Time) []Item {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	end := start.AddDate(0, 0, 1)
	out := make([]Item, 0, min(len(in), MaxItems))
	seen := map[string]bool{}
	for _, it := range in {
		if len(out) == MaxItems {
			break
		}
		it.Title = shorten(strings.TrimSpace(it.Title), maxTitleLen)
		it.Detail = shorten(strings.TrimSpace(it.Detail), maxDetailLen)
		if !idPattern.MatchString(it.ID) || seen[it.ID] || it.Title == "" || it.Time.IsZero() {
			continue
		}
		it.Time = it.Time.In(day.Location())
		switch it.Kind {
		case Agenda:
			// A timed item that started before the day but is still going on (a long booking) belongs to it.
			if it.AllDay {
				it.End = nil
				if it.Time.Before(start) || !it.Time.Before(end) {
					continue
				}
			} else {
				last := it.Time
				if it.End != nil && it.End.After(it.Time) {
					e := it.End.In(day.Location())
					it.End, last = &e, e
				} else {
					it.End = nil
				}
				if !it.Time.Before(end) || last.Before(start) {
					continue
				}
			}
		case Activity:
			it.AllDay, it.End = false, nil
			if it.Time.Before(start) || !it.Time.Before(end) || it.Time.After(now.Add(5*time.Minute)) {
				continue
			}
		default:
			continue
		}
		switch it.Tone {
		case "neutral", "good", "warning", "danger":
		default:
			it.Tone = "neutral"
		}
		if !(it.URL == publicURL || strings.HasPrefix(it.URL, publicURL+"/")) {
			it.URL = ""
		}
		seen[it.ID] = true
		out = append(out, it)
	}
	return out
}

func shorten(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// Entry is an item with the app it came from.
type Entry struct {
	Module string
	Item
}

// Day is the merged feed of one person's day, in the groups the dashboard shows.
type Day struct {
	AllDay   []Entry // agenda items without a time, in app order
	Timed    []Entry // timed agenda items, by start
	Activity []Entry // what happened today, newest first
}

// Len is the number of entries.
func (d Day) Len() int { return len(d.AllDay) + len(d.Timed) + len(d.Activity) }

// Merge groups and sorts the entries of every app.
func Merge(entries []Entry) Day {
	var d Day
	for _, e := range entries {
		switch {
		case e.Kind == Activity:
			d.Activity = append(d.Activity, e)
		case e.AllDay:
			d.AllDay = append(d.AllDay, e)
		default:
			d.Timed = append(d.Timed, e)
		}
	}
	sort.SliceStable(d.Timed, func(i, j int) bool { return d.Timed[i].Time.Before(d.Timed[j].Time) })
	sort.SliceStable(d.Activity, func(i, j int) bool { return d.Activity[i].Time.After(d.Activity[j].Time) })
	return d
}
