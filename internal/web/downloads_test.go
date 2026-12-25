package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/JSP-IT/jsp-business-suite/internal/releases"
)

const (
	uaWindows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"
	uaMac     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15"
	uaAndroid = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Mobile Safari/537.36"
)

// ghRelease is GitHub's answer for a release of JSP-IT/<repo> with the named files, and one file elsewhere.
func ghRelease(repo, tag, published string, names ...string) []byte {
	type asset struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
		URL  string `json:"browser_download_url"`
	}
	assets := []asset{{Name: "evil.zip", Size: 1, URL: "https://evil.example/JSP-IT/" + repo + "/releases/download/" + tag + "/evil.zip"}}
	for _, n := range names {
		assets = append(assets, asset{Name: n, Size: 48_200_000, URL: "https://github.com/JSP-IT/" + repo + "/releases/download/" + tag + "/" + n})
	}
	b, _ := json.Marshal(map[string]any{"tag_name": tag, "published_at": published, "assets": assets})
	return b
}

// fakeReleases stands in for GitHub's API with the apps' releases as they are named today.
type fakeReleases struct {
	*httptest.Server
	mu    sync.Mutex
	calls map[string]int
	down  bool
}

func newFakeReleases(t *testing.T) *fakeReleases {
	answers := map[string][]byte{
		"/repos/JSP-IT/expense-calculator/releases/latest": ghRelease("expense-calculator", "v0.1.0", "2026-12-06T13:44:11Z",
			"expense-calculator_0.1.0_linux-x64.deb", "ExpenseCalculator-0.1.0-linux-x64.tar.gz", "ExpenseCalculator-0.1.0-macos-arm64.dmg",
			"ExpenseCalculator-0.1.0-macos-arm64.zip", "ExpenseCalculator-0.1.0-windows-x64.zip", "SHA256SUMS"),
		"/repos/JSP-IT/csv-excel-toolbox/releases/latest": ghRelease("csv-excel-toolbox", "v0.1.1", "2026-12-11T16:23:05Z",
			"csv-excel-toolbox-v0.1.1-linux-x64.tar.gz", "csv-excel-toolbox-v0.1.1-osx-arm64.zip", "csv-excel-toolbox-v0.1.1-osx-x64.zip",
			"csv-excel-toolbox-v0.1.1-win-x64.zip", "SHA256SUMS"),
		"/repos/JSP-IT/stock-counter/releases/latest": ghRelease("stock-counter", "v0.1.1", "2026-12-12T08:24:49Z",
			"SHA256SUMS", "stock-counter-0.1.1-test-signed.apk"),
		"/repos/JSP-IT/mileage-tracker/releases/latest": ghRelease("mileage-tracker", "v0.1.0", "2026-12-25T17:15:00Z",
			"JSP-MileageTracker-0.1.0-android.apk", "JSP-MileageTracker-0.1.0-linux-x64.tar.gz", "JSP-MileageTracker-0.1.0-macos-arm64.dmg",
			"JSP-MileageTracker-0.1.0-macos-arm64.zip", "JSP-MileageTracker-0.1.0-windows-x64.zip", "mileage-tracker_0.1.0_linux-x64.deb",
			"SHA256SUMS"),
	}
	f := &fakeReleases{calls: map[string]int{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.calls[r.URL.Path]++
		down := f.down
		f.mu.Unlock()
		body, ok := answers[r.URL.Path]
		switch {
		case down:
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		case !ok:
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeReleases) count(repo string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls["/repos/JSP-IT/"+repo+"/releases/latest"]
}

// useGitHub makes the dashboard read the releases from the fake GitHub.
func (e *testEnv) useGitHub(f *fakeReleases) {
	e.srv.releases.Fetcher = &releases.Client{HTTP: f.Client(), API: f.URL}
}

func before(t *testing.T, page, a, b string) {
	t.Helper()
	i, j := strings.Index(page, a), strings.Index(page, b)
	if i < 0 || j < 0 || i > j {
		t.Errorf("%q should come before %q (%d, %d)", a, b, i, j)
	}
}

func TestDownloadPage(t *testing.T) {
	e := newTestEnv(t)
	gh := newFakeReleases(t)
	e.useGitHub(gh)
	b := e.browser()
	b.signIn("/")

	// A Windows computer: Windows first, then macOS and Linux.
	resp, page := b.get("/downloads/expenses", "User-Agent", uaWindows, "Accept-Language", "en")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expenses: %d", resp.StatusCode)
	}
	for _, want := range []string{
		"<h1>Download Expense Calculator</h1>", "Version 0.1.0, published 6 December 2026.",
		`href="https://github.com/JSP-IT/expense-calculator/releases/tag/v0.1.0"`,
		`href="https://github.com/JSP-IT/expense-calculator/releases/download/v0.1.0/SHA256SUMS"`,
		`href="https://github.com/JSP-IT/expense-calculator/releases/download/v0.1.0/ExpenseCalculator-0.1.0-windows-x64.zip" aria-describedby="file-windows"`,
		`id="file-windows">64-bit (x64) · ZIP archive · <span class="filename">ExpenseCalculator-0.1.0-windows-x64.zip</span> · 48 MB`,
		"Download for Windows", "Windows SmartScreen", "More info and then Run anyway",
		`href="https://github.com/JSP-IT/expense-calculator/releases/download/v0.1.0/ExpenseCalculator-0.1.0-macos-arm64.dmg"`,
		"Apple silicon (M1 or newer) · Disk image (.dmg)", "This version has no package for Macs with an Intel processor.",
		"Privacy &amp; Security → Open Anyway",
		"<code>sudo apt install ./expense-calculator_0.1.0_linux-x64.deb</code>", "Other distributions (.tar.gz)",
		`href="https://github.com/JSP-IT/expense-calculator#installation"`, "The dashboard checked the latest version from GitHub on",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("expenses page lacks %q", want)
		}
	}
	before(t, page, `<h2 id="for-device">For this device</h2>`, `<h3 id="os-windows">Windows</h3>`)
	before(t, page, `<h3 id="os-windows">Windows</h3>`, `<h2 id="other-systems">Other systems</h2>`)
	before(t, page, `<h2 id="other-systems">Other systems</h2>`, `<h3 id="os-macos">macOS</h3>`)
	before(t, page, `<h3 id="os-macos">macOS</h3>`, `<h3 id="os-linux">Linux</h3>`)
	if strings.Contains(page, "evil.example") || strings.Contains(page, `class="qr"`) || strings.Contains(page, "Android") {
		t.Error("the page has a file from outside the release, or a QR code of a desktop app")
	}
	if m := regexp.MustCompile(`>\s*(download|desc)\.[a-z_.]+\s*<`).FindString(page); m != "" {
		t.Errorf("untranslated key %q", m)
	}

	// GitHub is asked once a day per app, and the answer is in the database for a restart.
	b.get("/downloads/expenses", "User-Agent", uaMac)
	if gh.count("expense-calculator") != 1 {
		t.Errorf("GitHub asked %d times", gh.count("expense-calculator"))
	}
	if v, err := e.store.Setting(t.Context(), "release_cache:expense-calculator"); err != nil || !strings.Contains(string(v), "windows-x64.zip") {
		t.Errorf("stored release: %s %v", v, err)
	}

	// A Mac: both processors, and how to tell them apart.
	_, page = b.get("/downloads/csvtoolbox", "User-Agent", uaMac, "Accept-Language", "en")
	before(t, page, `<h3 id="os-macos">macOS</h3>`, `<h3 id="os-windows">Windows</h3>`)
	for _, want := range []string{"Apple silicon (M1 or newer) · ZIP archive", "Intel · ZIP archive", "About This Mac",
		`href="https://github.com/JSP-IT/csv-excel-toolbox/releases/download/v0.1.1/csv-excel-toolbox-v0.1.1-osx-x64.zip"`,
		"Open the downloaded ZIP file and move the app"} {
		if !strings.Contains(page, want) {
			t.Errorf("toolbox page lacks %q", want)
		}
	}

	// Stock Counter at a computer, in Finnish: not for this device, with a QR code of the APK.
	_, page = b.get("/downloads/stock", "User-Agent", uaWindows)
	for _, want := range []string{"<h1>Lataa Stock Counter</h1>", "Stock Counter on saatavana näille järjestelmille: Android.",
		"Skannaa alla oleva QR-koodi", `class="qr"`, `role="img"`, "<title id=\"qr-title-android\">QR-koodi: sovelluksen Stock Counter latauslinkki</title>",
		`href="https://github.com/JSP-IT/stock-counter/releases/download/v0.1.1/stock-counter-0.1.1-test-signed.apk"`,
		"Lataa Android-versio", "tuntemattomia sovelluksia", "testiavaimella", "<h2 id=\"other-systems\">Valitse järjestelmäsi</h2>"} {
		if !strings.Contains(page, want) {
			t.Errorf("stock page lacks %q", want)
		}
	}
	if !regexp.MustCompile(`<path fill="#000" d="M4 4h7v1h-7z[0-9Mhvz -]+"/>`).MatchString(page) {
		t.Error("no QR code path")
	}

	// On the phone itself: Android first, no QR code.
	_, page = b.get("/downloads/stock", "User-Agent", uaAndroid, "Accept-Language", "en")
	if !strings.Contains(page, `<h2 id="for-device">For this device</h2>`) || strings.Contains(page, `class="qr"`) ||
		!strings.Contains(page, "install unknown apps") || strings.Contains(page, "There is no version for this device") {
		t.Error("stock page on the phone")
	}
	// An app for computers and phones: the computer's package first, and a QR code for the phone. It never had a
	// test-signed APK, so the page does not ask about one.
	_, page = b.get("/downloads/mileage", "User-Agent", uaWindows, "Accept-Language", "en")
	for _, want := range []string{"<h1>Download JSP-MileageTracker</h1>", `<h2 id="for-device">For this device</h2>`, `class="qr"`,
		`href="https://github.com/JSP-IT/mileage-tracker/releases/download/v0.1.0/JSP-MileageTracker-0.1.0-windows-x64.zip"`,
		`href="https://github.com/JSP-IT/mileage-tracker/releases/download/v0.1.0/JSP-MileageTracker-0.1.0-android.apk"`,
		"sudo apt install ./mileage-tracker_0.1.0_linux-x64.deb"} {
		if !strings.Contains(page, want) {
			t.Errorf("mileage page lacks %q", want)
		}
	}
	if strings.Contains(page, "test-signed") || strings.Contains(page, "There is no version for this device") {
		t.Error("mileage page at a computer")
	}
	// A desktop app on the phone.
	if _, page = b.get("/downloads/expenses", "User-Agent", uaAndroid, "Accept-Language", "en"); !strings.Contains(page,
		"Expense Calculator is available for Windows, macOS, Linux. There is no version for this device.") ||
		strings.Contains(page, "Scan the QR code below") || !strings.Contains(page, "Choose your system") {
		t.Error("expenses page on the phone")
	}
}

func TestDownloadPageWithoutGitHub(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	b.signIn("/")
	check := func(name string) {
		t.Helper()
		_, page := b.get("/downloads/stock", "User-Agent", uaWindows, "Accept-Language", "en")
		for _, want := range []string{"The latest version could not be checked right now.",
			`href="https://github.com/JSP-IT/stock-counter/releases/latest"`, `class="qr"`, "install unknown apps"} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: the page lacks %q", name, want)
			}
		}
		if strings.Contains(page, "Version ") || strings.Contains(page, "SHA256SUMS</a>") {
			t.Errorf("%s: a version without a release", name)
		}
	}
	// SUITE_RELEASE_CHECK=false: GitHub is never asked.
	check("turned off")

	// GitHub does not answer.
	gh := newFakeReleases(t)
	gh.mu.Lock()
	gh.down = true
	gh.mu.Unlock()
	e.useGitHub(gh)
	check("GitHub down")
	check("GitHub down, again")
	if gh.count("stock-counter") != 1 {
		t.Errorf("asked %d times within the hour", gh.count("stock-counter"))
	}
	// No network at all.
	gh.Close()
	e2 := newTestEnv(t)
	e2.useGitHub(gh)
	b = e2.browser()
	b.signIn("/")
	_, page := b.get("/downloads/expenses", "User-Agent", uaWindows, "Accept-Language", "en")
	if !strings.Contains(page, "The latest version could not be checked right now.") ||
		!strings.Contains(page, `href="https://github.com/JSP-IT/expense-calculator/releases/latest"`) {
		t.Error("no network")
	}
}

func TestDownloadPageAccess(t *testing.T) {
	e := newTestEnv(t)
	if resp, _ := e.browser().get("/downloads/stock"); resp.StatusCode != http.StatusSeeOther ||
		resp.Header.Get("Location") != "/auth/login?next=%2Fdownloads%2Fstock" {
		t.Errorf("signed out: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	b := e.browser()
	b.signIn("/")
	for _, path := range []string{"/downloads/contracts", "/downloads/nope", "/downloads/"} {
		if resp, _ := b.get(path); resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: %d", path, resp.StatusCode)
		}
	}
	e.srv.cfg.Downloads = false
	if resp, _ := b.get("/downloads/stock"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("downloads turned off: %d", resp.StatusCode)
	}
}

func TestQRAndSizes(t *testing.T) {
	q := newQR("https://github.com/JSP-IT/stock-counter/releases/download/v0.1.1/stock-counter-0.1.1-test-signed.apk", "QR")
	// Version 5 or 6 at level M for this length: 37 or 41 modules, and 8 of quiet zone.
	if q == nil || (q.Size != 45 && q.Size != 49) || !strings.HasPrefix(q.Path, "M4 4h7v1h-7z") {
		t.Fatalf("QR %+v", q)
	}
	for _, c := range []struct {
		lang string
		n    int64
		want string
	}{{"fi", 9_123_456, "9,1 MB"}, {"en", 9_123_456, "9.1 MB"}, {"en", 48_200_000, "48 MB"}, {"en", 120, "1 kB"}, {"fi", 640_000, "640 kB"}, {"en", 0, ""}} {
		if got := fileSize(c.lang, c.n); got != c.want {
			t.Errorf("%s %d: %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}
