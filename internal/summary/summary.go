// Package summary fetches the numbers that each app reports for the dashboard (integration contract 1).
package summary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Item is one number on a module's tile.
type Item struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value int64  `json:"value"`
	Tone  string `json:"tone"`
	URL   string `json:"url"`
}

// Summary is an app's answer.
type Summary struct {
	Contract int    `json:"contract"`
	App      string `json:"app"`
	Items    []Item `json:"items"`
}

// Errors the dashboard tells apart.
var (
	ErrUnavailable = errors.New("app is not reachable")
	ErrForbidden   = errors.New("no access")
	ErrInvalid     = errors.New("app gave an invalid answer")
)

const (
	maxItems    = 4
	maxBody     = 64 << 10
	maxLabelLen = 120
)

var idPattern = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// Client fetches summaries.
type Client struct {
	HTTP    *http.Client
	Timeout time.Duration
}

// Fetch asks one app. baseURL is where the portal reaches the app; publicURL is the app's public base URL, the
// only allowed prefix of item links.
func (c *Client) Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string) (*Summary, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 4 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/suite/summary", nil)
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
	case resp.StatusCode == http.StatusForbidden:
		return nil, ErrForbidden
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var s Summary
	dec := json.NewDecoder(io.LimitReader(resp.Body, maxBody))
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if s.Contract != 1 {
		return nil, fmt.Errorf("%w: contract %d", ErrInvalid, s.Contract)
	}
	s.Items = clean(s.Items, publicURL)
	return &s, nil
}

// clean keeps at most four well-formed items, drops links outside the app and tones the contract does not know.
func clean(in []Item, publicURL string) []Item {
	out := make([]Item, 0, maxItems)
	for _, it := range in {
		if len(out) == maxItems {
			break
		}
		it.Label = strings.TrimSpace(it.Label)
		if !idPattern.MatchString(it.ID) || it.Label == "" {
			continue
		}
		if r := []rune(it.Label); len(r) > maxLabelLen {
			it.Label = string(r[:maxLabelLen-1]) + "…"
		}
		switch it.Tone {
		case "neutral", "good":
		case "warning", "danger":
			if it.Value == 0 {
				it.Tone = "neutral"
			}
		default:
			it.Tone = "neutral"
		}
		if !(it.URL == publicURL || strings.HasPrefix(it.URL, publicURL+"/")) {
			it.URL = ""
		}
		out = append(out, it)
	}
	return out
}

// Cache keeps answers for a short time per session, module and language.
type Cache struct {
	TTL time.Duration
	Now func() time.Time

	mu      sync.Mutex
	entries map[string]cacheEntry
}

type cacheEntry struct {
	s  *Summary
	at time.Time
}

// Get returns a fresh cached answer.
func (c *Cache) Get(key string) (*Summary, bool) {
	if c.TTL <= 0 {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || c.now().Sub(e.at) > c.TTL {
		return nil, false
	}
	return e.s, true
}

// Put stores an answer and drops stale ones.
func (c *Cache) Put(key string, s *Summary) {
	if c.TTL <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]cacheEntry{}
	}
	now := c.now()
	if len(c.entries) > 5000 {
		for k, e := range c.entries {
			if now.Sub(e.at) > c.TTL {
				delete(c.entries, k)
			}
		}
	}
	c.entries[key] = cacheEntry{s: s, at: now}
}

// Forget drops every answer whose key starts with prefix (a session's answers on sign-out).
func (c *Cache) Forget(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
}

func (c *Cache) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}
