package feed

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// AgendaAnswer is an app's answer to the agenda request: the feed's agenda items over a range of days.
type AgendaAnswer struct {
	Contract int    `json:"contract"`
	App      string `json:"app"`
	From     string `json:"from"`
	To       string `json:"to"`
	Items    []Item `json:"items"`
}

// ScopeAll asks for everything the app itself shows and counts for the person, not only what concerns them.
const ScopeAll = "all"

const (
	// MaxAgendaDays is the longest range, both days included, that an app answers.
	MaxAgendaDays  = 92
	maxAgendaItems = 500
	maxAgendaBody  = 1 << 20
)

// Agenda asks one app for its agenda items from the day of from to the day of to, both included, in from's
// location. baseURL is where the portal reaches the app; publicURL is the app's public base URL, the only allowed
// prefix of item links. scope is empty for what concerns the person, or ScopeAll for everything that the app's own
// lists and numbers count for them. The answer is checked strictly: an item that is not well formed is left out.
func (c *Client) Agenda(ctx context.Context, baseURL, publicURL, accessToken, lang, scope string, from, to time.Time) (*AgendaAnswer, error) {
	loc := from.Location()
	start := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = to.In(loc)
	last := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	end := last.AddDate(0, 0, 1)
	if last.Before(start) || start.AddDate(0, 0, MaxAgendaDays).Before(end) {
		return nil, fmt.Errorf("agenda: the range %s to %s is not 1 to %d days", start.Format(time.DateOnly),
			last.Format(time.DateOnly), MaxAgendaDays)
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	q := url.Values{"from": {start.Format(time.DateOnly)}, "to": {last.Format(time.DateOnly)}, "tz": {loc.String()}}
	if scope != "" {
		q.Set("scope", scope)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/suite/agenda?"+q.Encode(), nil)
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
	var a AgendaAnswer
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAgendaBody)).Decode(&a); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if a.Contract != 1 {
		return nil, fmt.Errorf("%w: contract %d", ErrInvalid, a.Contract)
	}
	a.Items = cleanAgenda(a.Items, publicURL, start, end)
	return &a, nil
}

// cleanAgenda keeps the well-formed agenda items in [start, end): it leaves out items with a bad id, another kind,
// no time, an empty or too long text, or an end before the start, and links outside the app.
func cleanAgenda(in []Item, publicURL string, start, end time.Time) []Item {
	loc := start.Location()
	out := make([]Item, 0, min(len(in), maxAgendaItems))
	seen := map[string]bool{}
	for _, it := range in {
		if len(out) == maxAgendaItems {
			break
		}
		it.Title, it.Detail = strings.TrimSpace(it.Title), strings.TrimSpace(it.Detail)
		if !idPattern.MatchString(it.ID) || seen[it.ID] || it.Kind != Agenda || it.Time.IsZero() || it.Title == "" ||
			utf8.RuneCountInString(it.Title) > maxTitleLen || utf8.RuneCountInString(it.Detail) > maxDetailLen {
			continue
		}
		it.Time = it.Time.In(loc)
		if it.AllDay {
			it.End = nil
			if it.Time.Before(start) || !it.Time.Before(end) {
				continue
			}
		} else {
			last := it.Time
			if it.End != nil {
				if it.End.Before(it.Time) {
					continue
				}
				e := it.End.In(loc)
				it.End, last = &e, e
			}
			// A timed item that started before the range but still goes on belongs to it.
			if !it.Time.Before(end) || last.Before(start) {
				continue
			}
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
