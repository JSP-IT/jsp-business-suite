// Package notify fetches each app's notifications for the dashboard's bell (integration contract 1, notifications
// endpoint) and keeps each person's choice of the apps and kinds that notify them.
package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Item is one notification of an app for the person.
type Item struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Severity string    `json:"severity"`
	Title    string    `json:"title"`
	Detail   string    `json:"detail"`
	Time     time.Time `json:"time"`
	URL      string    `json:"url"`
}

// Kind is a kind of notification that an app sends, with its translated name.
type Kind struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Answer is an app's answer.
type Answer struct {
	Contract int    `json:"contract"`
	App      string `json:"app"`
	Kinds    []Kind `json:"kinds"`
	Items    []Item `json:"items"`
}

// Severities of items.
const (
	Info    = "info"
	Warning = "warning"
	Danger  = "danger"
)

// Errors the dashboard tells apart.
var (
	ErrNotSupported = errors.New("app has no notifications")
	ErrUnavailable  = errors.New("app is not reachable")
	ErrForbidden    = errors.New("no access")
	ErrInvalid      = errors.New("app gave an invalid answer")
)

const (
	// MaxItems is the most items kept from one app.
	MaxItems = 100
	// MaxKinds is the most kinds kept from one app.
	MaxKinds     = 30
	maxBody      = 256 << 10
	maxTitleLen  = 160
	maxDetailLen = 200
	maxLabelLen  = 80
	// Window is how far back the dashboard asks for notifications.
	Window = 30 * 24 * time.Hour
)

var (
	idPattern     = regexp.MustCompile(`^[a-z0-9_.:-]{1,80}$`)
	kindPattern   = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)
	modulePattern = regexp.MustCompile(`^[a-z]{1,20}$`)
)

// ValidID tells whether id is a well-formed notification id.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// Client fetches notifications.
type Client struct {
	HTTP    *http.Client
	Timeout time.Duration
	Now     func() time.Time
}

// Fetch asks one app for the person's notifications since a moment. baseURL is where the dashboard reaches the app;
// publicURL is the app's public base URL, the only allowed prefix of item links. A 404 or 405 means that the app's
// version does not offer the endpoint (ErrNotSupported).
func (c *Client) Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string, since time.Time) (*Answer, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 4 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	q := url.Values{"since": {since.UTC().Format(time.RFC3339)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/suite/notifications?"+q.Encode(), nil)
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
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed:
		return nil, ErrNotSupported
	case resp.StatusCode == http.StatusForbidden:
		return nil, ErrForbidden
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var a Answer
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&a); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if a.Contract != 1 {
		return nil, fmt.Errorf("%w: contract %d", ErrInvalid, a.Contract)
	}
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	a.Items = clean(a.Items, publicURL, since, now())
	a.Kinds = cleanKinds(a.Kinds, a.Items)
	return &a, nil
}

// clean keeps well-formed items from since up to now: it drops bad ids, kinds and times, repeated ids and links
// outside the app, shortens long texts and sorts the newest first.
func clean(in []Item, publicURL string, since, now time.Time) []Item {
	out := make([]Item, 0, min(len(in), MaxItems))
	seen := map[string]bool{}
	// The newest are kept when an app sends too many.
	in = slices.Clone(in)
	sort.SliceStable(in, func(i, j int) bool { return in[i].Time.After(in[j].Time) })
	for _, it := range in {
		if len(out) == MaxItems {
			break
		}
		it.Title = shorten(oneLine(it.Title), maxTitleLen)
		it.Detail = shorten(oneLine(it.Detail), maxDetailLen)
		if !idPattern.MatchString(it.ID) || seen[it.ID] || !kindPattern.MatchString(it.Kind) || it.Title == "" || it.Time.IsZero() ||
			it.Time.Before(since) || it.Time.After(now.Add(5*time.Minute)) {
			continue
		}
		switch it.Severity {
		case Info, Warning, Danger:
		default:
			it.Severity = Info
		}
		if !(it.URL == publicURL || strings.HasPrefix(it.URL, publicURL+"/")) {
			it.URL = ""
		}
		// Whole seconds in UTC, as the marks keep them.
		it.Time = it.Time.UTC().Truncate(time.Second)
		seen[it.ID] = true
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out
}

// cleanKinds keeps well-formed kinds, and adds the kinds that items use but the list lacks, named by their ids.
func cleanKinds(in []Kind, items []Item) []Kind {
	out := []Kind{}
	seen := map[string]bool{}
	add := func(k Kind) {
		if len(out) == MaxKinds || !kindPattern.MatchString(k.ID) || seen[k.ID] {
			return
		}
		k.Label = shorten(oneLine(k.Label), maxLabelLen)
		if k.Label == "" {
			k.Label = k.ID
		}
		seen[k.ID] = true
		out = append(out, k)
	}
	for _, k := range in {
		add(k)
	}
	for _, it := range items {
		add(Kind{ID: it.Kind})
	}
	return out
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func shorten(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// Prefs is a person's choice of the apps and kinds that notify them. Everything notifies unless it is turned off.
type Prefs struct {
	// AppsOff are the module ids of the apps whose notifications the person turned off.
	AppsOff []string `json:"appsOff,omitempty"`
	// KindsOff are the kinds the person turned off, by module id.
	KindsOff map[string][]string `json:"kindsOff,omitempty"`
}

// ParsePrefs reads stored settings; anything unreadable gives the default, where everything notifies.
func ParsePrefs(b []byte) Prefs {
	var p Prefs
	if len(b) > 0 {
		_ = json.Unmarshal(b, &p)
	}
	return p.clean(nil)
}

// Known keeps only the modules in ids.
func (p Prefs) Known(ids []string) Prefs { return p.clean(ids) }

func (p Prefs) clean(known []string) Prefs {
	ok := func(id string) bool {
		return modulePattern.MatchString(id) && (known == nil || slices.Contains(known, id))
	}
	var out Prefs
	for _, id := range p.AppsOff {
		if ok(id) && !slices.Contains(out.AppsOff, id) {
			out.AppsOff = append(out.AppsOff, id)
		}
	}
	slices.Sort(out.AppsOff)
	for id, kinds := range p.KindsOff {
		if !ok(id) {
			continue
		}
		var ks []string
		for _, k := range kinds {
			if kindPattern.MatchString(k) && !slices.Contains(ks, k) && len(ks) < MaxKinds {
				ks = append(ks, k)
			}
		}
		if len(ks) == 0 {
			continue
		}
		slices.Sort(ks)
		if out.KindsOff == nil {
			out.KindsOff = map[string][]string{}
		}
		out.KindsOff[id] = ks
	}
	return out
}

// AppOn tells whether the app notifies the person.
func (p Prefs) AppOn(module string) bool { return !slices.Contains(p.AppsOff, module) }

// KindOn tells whether the kind of the app notifies the person, when the app does.
func (p Prefs) KindOn(module, kind string) bool { return !slices.Contains(p.KindsOff[module], kind) }

// Allows tells whether a notification of the kind from the app reaches the person.
func (p Prefs) Allows(module, kind string) bool { return p.AppOn(module) && p.KindOn(module, kind) }

// IsZero tells whether everything notifies.
func (p Prefs) IsZero() bool { return len(p.AppsOff) == 0 && len(p.KindsOff) == 0 }

// JSON is the settings as stored.
func (p Prefs) JSON() []byte {
	b, _ := json.Marshal(p.clean(nil))
	return b
}
