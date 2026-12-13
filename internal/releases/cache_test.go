package releases

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// memKV stands in for the dashboard's settings table.
type memKV struct {
	mu sync.Mutex
	m  map[string][]byte
}

var errNotFound = errors.New("not found")

func (k *memKV) Setting(_ context.Context, key string) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	v, ok := k.m[key]
	if !ok {
		return nil, errNotFound
	}
	return v, nil
}

func (k *memKV) SaveSetting(_ context.Context, key string, value []byte) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.m == nil {
		k.m = map[string][]byte{}
	}
	k.m[key] = value
	return nil
}

// fakeFetcher answers with err, or else with rel; it counts the questions.
type fakeFetcher struct {
	mu    sync.Mutex
	calls int
	etags []string
	rel   *Release
	err   error
}

func (f *fakeFetcher) Latest(_ context.Context, repo, etag string) (*Release, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.etags = append(f.etags, etag)
	if f.err != nil {
		return nil, "", f.err
	}
	return f.rel, `"e1"`, nil
}

func (f *fakeFetcher) set(rel *Release, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rel, f.err = rel, err
}

func (f *fakeFetcher) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func stockRelease(tag string) *Release {
	return &Release{Repo: "stock-counter", Tag: tag, Assets: []Asset{{Name: "stock-counter.apk", Size: 10,
		URL: "https://github.com/JSP-IT/stock-counter/releases/download/" + tag + "/stock-counter.apk"}}}
}

func TestCacheAsksOnceADay(t *testing.T) {
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	kv := &memKV{}
	f := &fakeFetcher{rel: stockRelease("v0.1.1")}
	c := &Cache{Fetcher: f, Store: kv, Now: clock}
	ctx := t.Context()

	v := c.Get(ctx, "stock-counter")
	if f.count() != 1 || v.Release == nil || v.Release.Tag != "v0.1.1" || !v.Checked.Equal(now) {
		t.Fatalf("first: %d %+v", f.count(), v)
	}
	now = now.Add(23 * time.Hour)
	if v := c.Get(ctx, "stock-counter"); f.count() != 1 || v.Release.Tag != "v0.1.1" {
		t.Errorf("within a day: %d", f.count())
	}

	// A restart reads the answer from the database and does not ask again.
	c2 := &Cache{Fetcher: f, Store: kv, Now: clock}
	if v := c2.Get(ctx, "stock-counter"); f.count() != 1 || v.Release == nil || len(v.Release.Assets) != 1 {
		t.Errorf("after a restart: %d %+v", f.count(), v)
	}

	// After a day it asks with the ETag; an unchanged release keeps the answer.
	now = now.Add(2 * time.Hour)
	f.set(nil, ErrNotModified)
	if v := c2.Get(ctx, "stock-counter"); f.count() != 2 || f.etags[1] != `"e1"` || v.Release.Tag != "v0.1.1" || !v.Checked.Equal(now) {
		t.Errorf("not modified: %d %v %+v", f.count(), f.etags, v)
	}

	// GitHub cannot be reached: the earlier answer stays, and it is asked again after an hour.
	now = now.Add(25 * time.Hour)
	f.set(nil, errors.New("dial tcp: no route to host"))
	checked := now.Add(-25 * time.Hour)
	if v := c2.Get(ctx, "stock-counter"); f.count() != 3 || v.Release.Tag != "v0.1.1" || !v.Checked.Equal(checked) {
		t.Errorf("failure: %d %+v", f.count(), v)
	}
	now = now.Add(30 * time.Minute)
	c2.Get(ctx, "stock-counter")
	if f.count() != 3 {
		t.Errorf("asked again within the hour: %d", f.count())
	}
	now = now.Add(31 * time.Minute)
	f.set(stockRelease("v0.2.0"), nil)
	if v := c2.Get(ctx, "stock-counter"); f.count() != 4 || v.Release.Tag != "v0.2.0" {
		t.Errorf("after the hour: %d %+v", f.count(), v)
	}

	// The rate limit: not before GitHub allows it.
	now = now.Add(25 * time.Hour)
	f.set(nil, &RateLimitError{Until: now.Add(3 * time.Hour)})
	c2.Get(ctx, "stock-counter")
	now = now.Add(2 * time.Hour)
	c2.Get(ctx, "stock-counter")
	if f.count() != 5 {
		t.Errorf("asked during the rate limit: %d", f.count())
	}
	now = now.Add(61 * time.Minute)
	f.set(nil, ErrNoRelease)
	if v := c2.Get(ctx, "stock-counter"); f.count() != 6 || v.Release != nil {
		t.Errorf("no release any more: %d %+v", f.count(), v)
	}

	// Each app has its own answer.
	f.set(&Release{Repo: "csv-excel-toolbox", Tag: "v0.1.1"}, nil)
	if v := c2.Get(ctx, "csv-excel-toolbox"); f.count() != 7 || v.Release.Tag != "v0.1.1" {
		t.Errorf("another app: %d %+v", f.count(), v)
	}
}

func TestCacheWithoutGitHub(t *testing.T) {
	kv := &memKV{}
	f := &fakeFetcher{rel: stockRelease("v0.1.1")}
	(&Cache{Fetcher: f, Store: kv}).Get(t.Context(), "stock-counter")
	// Turned off: no question, and not the stored answer either.
	if v := (&Cache{Store: kv}).Get(t.Context(), "stock-counter"); v.Release != nil || f.count() != 1 {
		t.Errorf("without a fetcher: %+v", v)
	}
	// A page that is left does not cancel the question.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	f.set(stockRelease("v0.2.0"), nil)
	if v := (&Cache{Fetcher: f, Store: &memKV{}}).Get(ctx, "stock-counter"); v.Release == nil || v.Release.Tag != "v0.2.0" {
		t.Errorf("cancelled request: %+v", v)
	}
}

func TestCacheChecksStoredAddresses(t *testing.T) {
	kv := &memKV{}
	kv.SaveSetting(t.Context(), keyPrefix+"stock-counter", []byte(`{"release": {"repo": "stock-counter", "tag": "v0.1.1", "assets": [
	  {"name": "a.apk", "url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.1.1/a.apk"},
	  {"name": "b.apk", "url": "https://evil.example/b.apk"},
	  {"name": "c.apk", "url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.1.1/c.apk?x"}]},
	  "checked": "2026-12-13T10:00:00Z", "next": "2026-12-14T10:00:00Z"}`))
	kv.SaveSetting(t.Context(), keyPrefix+"expense-calculator", []byte(`{"release": {"repo": "stock-counter", "tag": "v0.1.1"},
	  "next": "2026-12-14T10:00:00Z"}`))
	f := &fakeFetcher{err: errors.New("offline")}
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	c := &Cache{Fetcher: f, Store: kv, Now: func() time.Time { return now }}
	v := c.Get(t.Context(), "stock-counter")
	if f.count() != 0 || v.Release == nil || len(v.Release.Assets) != 1 || v.Release.Assets[0].Name != "a.apk" {
		t.Errorf("stored: %d %+v", f.count(), v)
	}
	if v := c.Get(t.Context(), "expense-calculator"); v.Release != nil {
		t.Errorf("another app's release: %+v", v)
	}
	// A next time far in the future comes from a wrong clock: ask now.
	kv.SaveSetting(t.Context(), keyPrefix+"csv-excel-toolbox", []byte(`{"next": "2030-01-01T00:00:00Z"}`))
	c.Get(t.Context(), "csv-excel-toolbox")
	if f.count() != 1 {
		t.Errorf("a wrong clock: %d", f.count())
	}
}
