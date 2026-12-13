package releases

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// Defaults of the cache.
const (
	DefaultTTL     = 24 * time.Hour  // how long an answer is used before GitHub is asked again
	DefaultRetry   = time.Hour       // how long to wait after GitHub could not be reached
	DefaultTimeout = 4 * time.Second // the longest a page waits for GitHub
)

// KV keeps the cache over restarts: the dashboard's settings table.
type KV interface {
	Setting(ctx context.Context, key string) ([]byte, error)
	SaveSetting(ctx context.Context, key string, value []byte) error
}

// Fetcher reads an app's latest release; *Client is one.
type Fetcher interface {
	Latest(ctx context.Context, repo, etag string) (*Release, string, error)
}

// Cache answers with an app's latest release, asking GitHub at most once a day per app (and, after a failure, once
// an hour), and keeps the answer in memory and in the database, so a restart does not ask again.
type Cache struct {
	Fetcher Fetcher // nil: GitHub is never asked, and the page links to the releases page
	Store   KV      // nil: memory only
	Log     *slog.Logger
	TTL     time.Duration
	Retry   time.Duration
	Timeout time.Duration
	Now     func() time.Time

	mu      sync.Mutex
	entries map[string]*entry
	busy    map[string]*sync.Mutex
}

// entry is what the cache keeps of one app.
type entry struct {
	Release *Release  `json:"release,omitempty"`
	ETag    string    `json:"etag,omitempty"`
	Checked time.Time `json:"checked,omitzero"` // when GitHub last answered
	Next    time.Time `json:"next,omitzero"`    // when GitHub may be asked again
}

// View is what the download page shows.
type View struct {
	Release *Release  // nil when the latest release is not known
	Checked time.Time // when GitHub last answered
}

const keyPrefix = "release_cache:"

func (c *Cache) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func or(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

func (c *Cache) logger() *slog.Logger {
	if c.Log != nil {
		return c.Log
	}
	return slog.New(slog.DiscardHandler)
}

// lock returns the lock of one app, so that only one request asks GitHub about it at a time.
func (c *Cache) lock(repo string) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy == nil {
		c.busy = map[string]*sync.Mutex{}
	}
	l, ok := c.busy[repo]
	if !ok {
		l = &sync.Mutex{}
		c.busy[repo] = l
	}
	return l
}

// Get returns the latest release of JSP-IT/<repo>, asking GitHub when the cached answer is older than a day. When
// GitHub cannot be reached, it returns the earlier answer, if any.
func (c *Cache) Get(ctx context.Context, repo string) View {
	if c.Fetcher == nil {
		return View{}
	}
	l := c.lock(repo)
	l.Lock()
	defer l.Unlock()
	e := c.load(ctx, repo)
	now, ttl := c.now(), or(c.TTL, DefaultTTL)
	// A next time further away than a day comes from a clock that was wrong: ask now.
	if now.Before(e.Next) && e.Next.Before(now.Add(ttl+time.Minute)) {
		return e.view()
	}
	etag := ""
	if e.Release != nil {
		etag = e.ETag
	}
	// The person may leave the page; the answer is still worth keeping.
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), or(c.Timeout, DefaultTimeout))
	defer cancel()
	rel, newETag, err := c.Fetcher.Latest(fctx, repo, etag)
	var limited *RateLimitError
	switch {
	case err == nil:
		e.Release, e.ETag, e.Checked, e.Next = rel, newETag, now, now.Add(ttl)
	case errors.Is(err, ErrNotModified):
		e.Checked, e.Next = now, now.Add(ttl)
	case errors.Is(err, ErrNoRelease):
		e.Release, e.ETag, e.Checked, e.Next = nil, "", now, now.Add(ttl)
	default:
		e.Next = now.Add(or(c.Retry, DefaultRetry))
		if errors.As(err, &limited) && limited.Until.After(e.Next) {
			e.Next = limited.Until
			if limit := now.Add(ttl); e.Next.After(limit) {
				e.Next = limit
			}
		}
		c.logger().Warn("reading the latest release from GitHub failed", "repo", repo, "err", err, "next", e.Next)
	}
	c.save(ctx, repo, e)
	return e.view()
}

func (e *entry) view() View { return View{Release: e.Release, Checked: e.Checked} }

func (c *Cache) load(ctx context.Context, repo string) *entry {
	c.mu.Lock()
	e, ok := c.entries[repo]
	c.mu.Unlock()
	if ok {
		return e
	}
	e = &entry{}
	if c.Store != nil {
		if b, err := c.Store.Setting(ctx, keyPrefix+repo); err == nil {
			if err := json.Unmarshal(b, e); err != nil {
				e = &entry{}
			}
		}
	}
	// The stored copy was checked when it was saved; check the addresses again all the same.
	if e.Release != nil {
		if e.Release.Repo != repo {
			e.Release = nil
		} else {
			assets := e.Release.Assets[:0:0]
			for _, a := range e.Release.Assets {
				if strings.HasPrefix(a.URL, downloadPrefix(repo)) && !strings.ContainsAny(a.URL[len(downloadPrefix(repo)):], "?#\\") {
					assets = append(assets, a)
				}
			}
			e.Release.Assets = assets
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]*entry{}
	}
	c.entries[repo] = e
	return e
}

func (c *Cache) save(ctx context.Context, repo string, e *entry) {
	if c.Store == nil {
		return
	}
	b, err := json.Marshal(e)
	if err == nil {
		err = c.Store.SaveSetting(context.WithoutCancel(ctx), keyPrefix+repo, b)
	}
	if err != nil {
		c.logger().Warn("saving the latest release failed", "repo", repo, "err", err)
	}
}
