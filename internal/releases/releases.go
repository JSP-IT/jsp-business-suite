// Package releases finds the downloads of the suite's desktop and mobile apps. It reads an app's latest release
// from the GitHub API (see Cache: at most once a day) and picks the right package for each operating system from
// the file names. The API's answer is untrusted: a release keeps only files whose download address is under the
// app's own repository, https://github.com/JSP-IT/<repo>/releases/download/.
package releases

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
	"strconv"
	"strings"
	"time"
)

// Owner is the GitHub account of the apps.
const Owner = "JSP-IT"

// DefaultAPI is GitHub's REST API.
const DefaultAPI = "https://api.github.com"

const (
	maxBody   = 1 << 20
	maxAssets = 100
)

var (
	repoPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)
	tagPattern  = regexp.MustCompile(`^v?[0-9]{1,6}(\.[0-9]{1,6}){1,3}([-+][0-9A-Za-z.-]{1,40})?$`)
	namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,199}$`)
	etagPattern = regexp.MustCompile(`^(W/)?"[\x21\x23-\x7e]{1,200}"$`)
)

// Errors the cache tells apart.
var (
	ErrNotModified = errors.New("the release has not changed")
	ErrNoRelease   = errors.New("the repository has no release")
	ErrInvalid     = errors.New("GitHub gave an invalid answer")
)

// RateLimitError tells that GitHub asks not to ask again before Until.
type RateLimitError struct{ Until time.Time }

func (e *RateLimitError) Error() string {
	return "GitHub rate limit until " + e.Until.UTC().Format(time.RFC3339)
}

// Asset is one file of a release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
}

// Release is an app's latest release.
type Release struct {
	Repo      string    `json:"repo"`
	Tag       string    `json:"tag"`
	Published time.Time `json:"published"`
	Assets    []Asset   `json:"assets"`
}

// RepoURL is an app's repository on GitHub.
func RepoURL(repo string) string { return "https://github.com/" + Owner + "/" + repo }

// downloadPrefix is the only allowed beginning of a release's file addresses.
func downloadPrefix(repo string) string { return RepoURL(repo) + "/releases/download/" }

// Version is the tag without its "v".
func (r *Release) Version() string { return strings.TrimPrefix(r.Tag, "v") }

// NotesURL is the release's own page on GitHub, with its release notes.
func (r *Release) NotesURL() string {
	return RepoURL(r.Repo) + "/releases/tag/" + url.PathEscape(r.Tag)
}

// Checksums is the release's SHA256SUMS file.
func (r *Release) Checksums() (Asset, bool) {
	for _, a := range r.Assets {
		if n := strings.ToUpper(a.Name); n == "SHA256SUMS" || n == "SHA256SUMS.TXT" {
			return a, true
		}
	}
	return Asset{}, false
}

// Client asks GitHub for an app's latest release. It needs no token: the apps' repositories are public.
type Client struct {
	HTTP      *http.Client
	API       string // DefaultAPI when empty; tests use a fake server
	UserAgent string
	Now       func() time.Time
}

// Latest returns the latest release of JSP-IT/<repo> and its ETag. With the ETag of an earlier answer, an unchanged
// release gives ErrNotModified, which does not use up GitHub's rate limit. The caller sets the timeout.
func (c *Client) Latest(ctx context.Context, repo, etag string) (*Release, string, error) {
	if !repoPattern.MatchString(repo) {
		return nil, "", fmt.Errorf("%w: repository %q", ErrInvalid, repo)
	}
	api := strings.TrimRight(c.API, "/")
	if api == "" {
		api = DefaultAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/repos/"+Owner+"/"+repo+"/releases/latest", nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	ua := c.UserAgent
	if ua == "" {
		ua = "JSP-IT-Business-Suite"
	}
	req.Header.Set("User-Agent", ua)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotModified && etag != "":
		return nil, etag, ErrNotModified
	case resp.StatusCode == http.StatusNotFound:
		return nil, "", ErrNoRelease
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		if until, ok := c.rateLimit(resp.Header); ok {
			return nil, "", &RateLimitError{Until: until}
		}
		return nil, "", fmt.Errorf("GitHub answered %d", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, "", fmt.Errorf("GitHub answered %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) > maxBody {
		return nil, "", fmt.Errorf("%w: the answer is too large", ErrInvalid)
	}
	rel, err := Parse(repo, body)
	if err != nil {
		return nil, "", err
	}
	newETag := resp.Header.Get("ETag")
	if !etagPattern.MatchString(newETag) {
		newETag = ""
	}
	return rel, newETag, nil
}

// rateLimit reads when GitHub allows the next request: Retry-After, or the reset time of a used-up rate limit. The
// wait is at most a day.
func (c *Client) rateLimit(h http.Header) (time.Time, bool) {
	now := time.Now()
	if c.Now != nil {
		now = c.Now()
	}
	var until time.Time
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s >= 0 {
		until = now.Add(time.Duration(s) * time.Second)
	} else if h.Get("X-RateLimit-Remaining") == "0" {
		reset, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-RateLimit-Reset")), 10, 64)
		if err != nil {
			return time.Time{}, false
		}
		until = time.Unix(reset, 0)
	} else {
		return time.Time{}, false
	}
	if limit := now.Add(24 * time.Hour); until.After(limit) {
		until = limit
	}
	return until, true
}

type apiRelease struct {
	TagName     string `json:"tag_name"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	PublishedAt string `json:"published_at"`
	Assets      []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		State              string `json:"state"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// Parse reads GitHub's answer for JSP-IT/<repo>. It refuses drafts, pre-releases and odd tags, and leaves out every
// file whose name is unusual or whose address is not the release's own download address on github.com.
func Parse(repo string, body []byte) (*Release, error) {
	var a apiRelease
	if err := json.Unmarshal(body, &a); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if a.Draft || a.Prerelease || !tagPattern.MatchString(a.TagName) {
		return nil, fmt.Errorf("%w: release %q", ErrInvalid, a.TagName)
	}
	rel := &Release{Repo: repo, Tag: a.TagName}
	if t, err := time.Parse(time.RFC3339, a.PublishedAt); err == nil {
		rel.Published = t.UTC()
	}
	for _, as := range a.Assets {
		if len(rel.Assets) == maxAssets {
			break
		}
		if (as.State != "" && as.State != "uploaded") || !namePattern.MatchString(as.Name) || as.Size < 0 {
			continue
		}
		u, err := url.Parse(as.BrowserDownloadURL)
		if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
			u.Path != "/"+Owner+"/"+repo+"/releases/download/"+a.TagName+"/"+as.Name {
			continue
		}
		rel.Assets = append(rel.Assets, Asset{Name: as.Name, Size: as.Size,
			URL: downloadPrefix(repo) + url.PathEscape(a.TagName) + "/" + url.PathEscape(as.Name)})
	}
	return rel, nil
}

// Platform is an operating system.
type Platform string

// The operating systems the apps are made for, and iOS, which the page recognises only to say that no app is for it.
const (
	Windows Platform = "windows"
	MacOS   Platform = "macos"
	Linux   Platform = "linux"
	Android Platform = "android"
	IOS     Platform = "ios"
)

// Package is a file that installs an app on one operating system.
type Package struct {
	Asset
	Platform   Platform
	Arch       string // "x64", "arm64", "universal", or "" when the name does not say
	Format     string // msi, msix, exe, zip, dmg, pkg, deb, rpm, appimage, tar.gz or apk
	TestSigned bool   // an Android package signed with a test key made for that build only
}

var formats = []struct {
	suffix, format string
	platform       Platform // "" when the format is used on several systems
}{
	{".tar.gz", "tar.gz", ""}, {".tgz", "tar.gz", ""}, {".zip", "zip", ""},
	{".dmg", "dmg", MacOS}, {".pkg", "pkg", MacOS},
	{".deb", "deb", Linux}, {".rpm", "rpm", Linux}, {".appimage", "appimage", Linux},
	{".msi", "msi", Windows}, {".msix", "msix", Windows}, {".exe", "exe", Windows},
	{".apk", "apk", Android},
}

// Classify tells which system a release file is for, from its name: the extension, and words such as windows, win,
// macos, osx, linux, x64 and arm64. Checksums, signatures, sources and unknown files are not packages.
func Classify(a Asset) (Package, bool) {
	name := strings.ToLower(a.Name)
	p := Package{Asset: a}
	for _, f := range formats {
		if strings.HasSuffix(name, f.suffix) {
			p.Format, p.Platform, name = f.format, f.platform, strings.TrimSuffix(name, f.suffix)
			break
		}
	}
	if p.Format == "" {
		return Package{}, false
	}
	p.TestSigned = strings.Contains(name, "test-signed") || strings.Contains(name, "testsigned")
	name = strings.ReplaceAll(name, "x86_64", "x64")
	var named Platform
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == '+' }) {
		switch w {
		case "windows", "win", "win64":
			named = Windows
		case "macos", "osx", "mac", "darwin", "macosx":
			named = MacOS
		case "linux":
			named = Linux
		case "android":
			named = Android
		case "x64", "amd64":
			p.Arch = "x64"
		case "arm64", "aarch64":
			p.Arch = "arm64"
		case "universal":
			p.Arch = "universal"
		case "source", "src", "sources", "symbols", "debug", "sbom":
			return Package{}, false
		}
	}
	switch {
	case p.Platform == "":
		p.Platform = named
	case named != "" && named != p.Platform:
		return Package{}, false // a name that contradicts its extension
	}
	if p.Platform == "" {
		return Package{}, false
	}
	return p, true
}

// formatRank puts an installer or a package of the system's own format before an archive.
var formatRank = map[string]int{
	"msi": 0, "msix": 1, "exe": 2,
	"dmg": 0, "pkg": 1,
	"deb": 0, "rpm": 1, "appimage": 2,
	"zip": 5, "tar.gz": 6, "apk": 0,
}

func archRank(p Platform, arch string) int {
	if p == MacOS {
		// Most Macs in use now have Apple silicon.
		switch arch {
		case "universal", "arm64":
			return 0
		case "x64":
			return 1
		}
		return 2
	}
	switch arch {
	case "x64":
		return 0
	case "", "universal":
		return 1
	}
	return 2
}

// Packages sorts a release's packages by system, the best first: the usual processor, then an installer before an
// archive.
func Packages(r *Release) map[Platform][]Package {
	out := map[Platform][]Package{}
	if r == nil {
		return out
	}
	for _, a := range r.Assets {
		if p, ok := Classify(a); ok {
			out[p.Platform] = append(out[p.Platform], p)
		}
	}
	for _, ps := range out {
		slices.SortStableFunc(ps, func(a, b Package) int {
			if d := archRank(a.Platform, a.Arch) - archRank(b.Platform, b.Arch); d != 0 {
				return d
			}
			if d := formatRank[a.Format] - formatRank[b.Format]; d != 0 {
				return d
			}
			return strings.Compare(a.Name, b.Name)
		})
	}
	return out
}

// Device guesses the person's operating system from the browser's User-Agent and, when the browser sends it, the
// Sec-CH-UA-Platform client hint. It returns "" when it cannot tell, as on ChromeOS.
func Device(userAgent, platformHint string) Platform {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(platformHint), `"`)) {
	case "windows":
		return Windows
	case "macos":
		return MacOS
	case "linux":
		return Linux
	case "android":
		return Android
	case "ios":
		return IOS
	}
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "android"):
		return Android
	case strings.Contains(ua, "iphone"), strings.Contains(ua, "ipad"), strings.Contains(ua, "ipod"):
		return IOS
	case strings.Contains(ua, "windows"):
		return Windows
	case strings.Contains(ua, "macintosh"), strings.Contains(ua, "mac os x"):
		return MacOS
	case strings.Contains(ua, "cros"):
		return ""
	case strings.Contains(ua, "linux"), strings.Contains(ua, "x11"):
		return Linux
	}
	return ""
}
