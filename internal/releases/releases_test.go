package releases

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// release is a GitHub answer for JSP-IT/stock-counter with good and bad files.
const release = `{
  "tag_name": "v0.2.0", "draft": false, "prerelease": false, "published_at": "2026-12-20T08:24:49Z",
  "html_url": "https://evil.example/notes",
  "assets": [
    {"name": "stock-counter-0.2.0.apk", "size": 9123456, "state": "uploaded",
     "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/stock-counter-0.2.0.apk"},
    {"name": "SHA256SUMS", "size": 120, "state": "uploaded",
     "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/SHA256SUMS"},
    {"name": "evil.apk", "size": 1, "browser_download_url": "https://evil.example/JSP-IT/stock-counter/releases/download/v0.2.0/evil.apk"},
    {"name": "other.apk", "size": 1, "browser_download_url": "https://github.com/JSP-IT/other-app/releases/download/v0.2.0/other.apk"},
    {"name": "query.apk", "size": 1, "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/query.apk?x=1"},
    {"name": "plain.apk", "size": 1, "browser_download_url": "http://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/plain.apk"},
    {"name": "user.apk", "size": 1, "browser_download_url": "https://x@github.com/JSP-IT/stock-counter/releases/download/v0.2.0/user.apk"},
    {"name": "renamed.apk", "size": 1, "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/other-name.apk"},
    {"name": "../up.apk", "size": 1, "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/../up.apk"},
    {"name": "<script>.apk", "size": 1, "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/<script>.apk"},
    {"name": "half.apk", "size": 1, "state": "starter",
     "browser_download_url": "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/half.apk"}
  ]
}`

// fakeGitHub answers like GitHub's latest-release endpoint and records the requests' headers.
type fakeGitHub struct {
	*httptest.Server
	mu      sync.Mutex
	headers []http.Header
	answer  func(w http.ResponseWriter, r *http.Request)
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	f := &fakeGitHub{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.headers = append(f.headers, r.Header.Clone())
		answer := f.answer
		f.mu.Unlock()
		answer(w, r)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeGitHub) setAnswer(answer func(w http.ResponseWriter, r *http.Request)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answer = answer
}

func (f *fakeGitHub) requests() []http.Header {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.headers)
}

func (f *fakeGitHub) client() *Client {
	return &Client{HTTP: f.Server.Client(), API: f.URL, UserAgent: "JSP-IT-Business-Suite/test"}
}

func TestLatest(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/JSP-IT/stock-counter/releases/latest" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("If-None-Match") == `W/"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `W/"v1"`)
		fmt.Fprint(w, release)
	})
	c := gh.client()
	rel, etag, err := c.Latest(t.Context(), "stock-counter", "")
	if err != nil {
		t.Fatal(err)
	}
	h := gh.requests()[0]
	if h.Get("User-Agent") != "JSP-IT-Business-Suite/test" || h.Get("Accept") != "application/vnd.github+json" ||
		h.Get("X-GitHub-Api-Version") == "" || h.Get("Authorization") != "" {
		t.Errorf("request headers: %v", h)
	}
	if etag != `W/"v1"` || rel.Tag != "v0.2.0" || rel.Version() != "0.2.0" || !rel.Published.Equal(time.Date(2026, 12, 20, 8, 24, 49, 0, time.UTC)) {
		t.Errorf("release %+v, etag %q", rel, etag)
	}
	if rel.NotesURL() != "https://github.com/JSP-IT/stock-counter/releases/tag/v0.2.0" {
		t.Errorf("notes: %s", rel.NotesURL())
	}
	// Only the files under the release's own download address remain.
	var names []string
	for _, a := range rel.Assets {
		names = append(names, a.Name)
		if !strings.HasPrefix(a.URL, "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/") {
			t.Errorf("address %s", a.URL)
		}
	}
	if strings.Join(names, " ") != "stock-counter-0.2.0.apk SHA256SUMS" {
		t.Errorf("assets %v", names)
	}
	if sums, ok := rel.Checksums(); !ok || sums.URL != "https://github.com/JSP-IT/stock-counter/releases/download/v0.2.0/SHA256SUMS" {
		t.Errorf("checksums %+v", sums)
	}

	if _, etag, err := c.Latest(t.Context(), "stock-counter", `W/"v1"`); !errors.Is(err, ErrNotModified) || etag != `W/"v1"` {
		t.Errorf("not modified: %v %q", err, etag)
	}
	if _, _, err := c.Latest(t.Context(), "expense-calculator", ""); !errors.Is(err, ErrNoRelease) {
		t.Errorf("no release: %v", err)
	}
	if _, _, err := c.Latest(t.Context(), "../x", ""); !errors.Is(err, ErrInvalid) || len(gh.requests()) != 3 {
		t.Errorf("a bad repository name: %v", err)
	}
}

func TestLatestRateLimitAndErrors(t *testing.T) {
	gh := newFakeGitHub(t)
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	reset := now.Add(40 * time.Minute)
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		w.WriteHeader(http.StatusForbidden)
	})
	c := gh.client()
	c.Now = func() time.Time { return now }
	var limited *RateLimitError
	if _, _, err := c.Latest(t.Context(), "stock-counter", ""); !errors.As(err, &limited) || !limited.Until.Equal(reset) {
		t.Errorf("rate limit: %v", err)
	}
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	if _, _, err := c.Latest(t.Context(), "stock-counter", ""); !errors.As(err, &limited) || !limited.Until.Equal(now.Add(2*time.Minute)) {
		t.Errorf("retry after: %v", err)
	}
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) })
	if _, _, err := c.Latest(t.Context(), "stock-counter", ""); err == nil || errors.As(err, &limited) {
		t.Errorf("forbidden: %v", err)
	}
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name": "v1.0.0", "assets": [`+strings.Repeat(`{"name": "x"},`, 100000)+`]}`)
	})
	if _, _, err := c.Latest(t.Context(), "stock-counter", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("too large: %v", err)
	}
	gh.setAnswer(func(w http.ResponseWriter, r *http.Request) { time.Sleep(200 * time.Millisecond) })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if _, _, err := c.Latest(ctx, "stock-counter", ""); err == nil {
		t.Error("no timeout")
	}
}

func TestParseRefuses(t *testing.T) {
	for _, body := range []string{
		`{"tag_name": "v1.0.0", "draft": true}`,
		`{"tag_name": "v1.0.0", "prerelease": true}`,
		`{"tag_name": "latest"}`,
		`{"tag_name": "v1.0.0/../../x"}`,
		`{"tag_name": "v1.0.0 <b>"}`,
		`not json`,
	} {
		if _, err := Parse("stock-counter", []byte(body)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", body, err)
		}
	}
	rel, err := Parse("csv-excel-toolbox", []byte(`{"tag_name": "v0.1.1", "published_at": "soon"}`))
	if err != nil || !rel.Published.IsZero() || len(rel.Assets) != 0 {
		t.Errorf("no date and no files: %+v %v", rel, err)
	}
}

func assets(tag string, names ...string) *Release {
	r := &Release{Repo: "x", Tag: tag}
	for _, n := range names {
		r.Assets = append(r.Assets, Asset{Name: n, URL: "https://github.com/JSP-IT/x/releases/download/" + tag + "/" + n})
	}
	return r
}

func names(ps []Package) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return strings.Join(out, " ")
}

func TestPackages(t *testing.T) {
	// The files of the apps' releases as they are named today.
	ec := Packages(assets("v0.1.0", "expense-calculator_0.1.0_linux-x64.deb", "ExpenseCalculator-0.1.0-linux-x64.tar.gz",
		"ExpenseCalculator-0.1.0-macos-arm64.dmg", "ExpenseCalculator-0.1.0-macos-arm64.zip", "ExpenseCalculator-0.1.0-windows-x64.zip",
		"SHA256SUMS"))
	want := map[Platform]string{
		Windows: "ExpenseCalculator-0.1.0-windows-x64.zip",
		MacOS:   "ExpenseCalculator-0.1.0-macos-arm64.dmg ExpenseCalculator-0.1.0-macos-arm64.zip",
		Linux:   "expense-calculator_0.1.0_linux-x64.deb ExpenseCalculator-0.1.0-linux-x64.tar.gz",
	}
	if len(ec) != len(want) {
		t.Errorf("expense calculator: %v", ec)
	}
	for p, w := range want {
		if got := names(ec[p]); got != w {
			t.Errorf("expense calculator %s: %s", p, got)
		}
	}
	if p := ec[MacOS][0]; p.Arch != "arm64" || p.Format != "dmg" {
		t.Errorf("dmg: %+v", p)
	}

	cx := Packages(assets("v0.1.1", "csv-excel-toolbox-v0.1.1-linux-x64.tar.gz", "csv-excel-toolbox-v0.1.1-osx-arm64.zip",
		"csv-excel-toolbox-v0.1.1-osx-x64.zip", "csv-excel-toolbox-v0.1.1-win-x64.zip", "SHA256SUMS"))
	if names(cx[Windows]) != "csv-excel-toolbox-v0.1.1-win-x64.zip" ||
		names(cx[MacOS]) != "csv-excel-toolbox-v0.1.1-osx-arm64.zip csv-excel-toolbox-v0.1.1-osx-x64.zip" ||
		names(cx[Linux]) != "csv-excel-toolbox-v0.1.1-linux-x64.tar.gz" || cx[MacOS][1].Arch != "x64" {
		t.Errorf("csv excel toolbox: %v", cx)
	}

	sc := Packages(assets("v0.1.1", "SHA256SUMS", "stock-counter-0.1.1-test-signed.apk"))
	if len(sc) != 1 || names(sc[Android]) != "stock-counter-0.1.1-test-signed.apk" || !sc[Android][0].TestSigned {
		t.Errorf("stock counter: %v", sc)
	}
	if p := Packages(assets("v0.2.0", "stock-counter-0.2.0.apk"))[Android]; len(p) != 1 || p[0].TestSigned {
		t.Errorf("stock counter with the project key: %v", p)
	}

	// Other names the apps may use later.
	other := Packages(assets("v2.0.0", "App-2.0.0-x86_64.AppImage", "app-2.0.0.x86_64.rpm", "App-Setup-2.0.0.exe", "App-2.0.0-win-arm64.zip",
		"App-2.0.0-win-x64.msi", "App-2.0.0-universal.dmg", "App-2.0.0-darwin-x64.zip", "app-2.0.0-source.zip", "App.zip",
		"App-2.0.0-linux.dmg", "notes.txt", "App-2.0.0-windows-x64.zip.sig", "App-2.0.0-linux-aarch64.tar.gz"))
	if names(other[Windows]) != "App-2.0.0-win-x64.msi App-Setup-2.0.0.exe App-2.0.0-win-arm64.zip" {
		t.Errorf("windows: %s", names(other[Windows]))
	}
	if names(other[MacOS]) != "App-2.0.0-universal.dmg App-2.0.0-darwin-x64.zip" {
		t.Errorf("macos: %s", names(other[MacOS]))
	}
	if names(other[Linux]) != "app-2.0.0.x86_64.rpm App-2.0.0-x86_64.AppImage App-2.0.0-linux-aarch64.tar.gz" {
		t.Errorf("linux: %s", names(other[Linux]))
	}
	if len(Packages(nil)) != 0 {
		t.Error("packages of no release")
	}
}

func TestDevice(t *testing.T) {
	cases := []struct {
		ua, hint string
		want     Platform
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36", "", Windows},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15", "", MacOS},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0", "", Linux},
		{"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0", "", Linux},
		{"Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36", "", Android},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1", "", IOS},
		{"Mozilla/5.0 (X11; CrOS x86_64 16000.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36", "", ""},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64)", `"Linux"`, Linux},
		{"Mozilla/5.0 (Linux; Android 10; K)", `"Android"`, Android},
		{"Mozilla/5.0 (Macintosh)", `"macOS"`, MacOS},
		{"curl/8.0", "", ""},
	}
	for _, c := range cases {
		if got := Device(c.ua, c.hint); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.ua, c.hint, got, c.want)
		}
	}
}
