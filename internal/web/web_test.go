package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
	"github.com/JSP-IT/jsp-business-suite/internal/summary"
)

// fakeOIDC stands in for Keycloak.
type fakeOIDC struct {
	mu         sync.Mutex
	tokens     *auth.Tokens
	exchangeOK bool
	down       bool
	refreshed  int
	slow       time.Duration
	lastNonce  string
	lastScopes []string
	// The offline tokens of calendar subscriptions: an exchange that asked for offline_access gives the next
	// one, and a refresh of one rotates it. offline maps each live offline token to its subject.
	offline    map[string]string
	issued     int
	offlineFor string // when set, the subject of the next offline token (another person at the sign-in service)
	noOffline  bool   // the client lacks the optional client scope offline_access
	refreshErr error  // the answer to refreshing an offline token
	refreshes  []string
	revoked    []string
	// The admin API's tokens: a sign-in that asked for kc-admin-api gets admin-at and admin-rt, unless the client
	// lacks the optional client scope (noAdminAPI).
	noAdminAPI     bool
	adminRefreshes int
}

func (f *fakeOIDC) AuthCodeURL(_ context.Context, state, nonce, verifier string, extraScopes ...string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return "", auth.ErrNoProvider
	}
	f.lastNonce, f.lastScopes = nonce, extraScopes
	return "https://auth.example.test/auth?state=" + url.QueryEscape(state), nil
}

func (f *fakeOIDC) Exchange(_ context.Context, code, verifier, nonce string) (*auth.Tokens, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.exchangeOK || code != "good" || nonce != f.lastNonce || verifier == "" {
		return nil, errors.New("exchange refused")
	}
	t := *f.tokens
	t.Scope = "openid profile email"
	if slices.Contains(f.lastScopes, "offline_access") {
		if f.offlineFor != "" {
			t.Subject = f.offlineFor
		}
		t.RefreshToken = f.newOffline(t.Subject)
		if !f.noOffline {
			t.Scope += " offline_access"
		}
	}
	if slices.Contains(f.lastScopes, "kc-admin-api") && !f.noAdminAPI {
		t.AccessToken, t.RefreshToken, t.Scope = "admin-at", "admin-rt", t.Scope+" kc-admin-api"
	}
	return &t, nil
}

func (f *fakeOIDC) newOffline(subject string) string {
	f.issued++
	rt := fmt.Sprintf("offline-%d", f.issued)
	if f.offline == nil {
		f.offline = map[string]string{}
	}
	f.offline[rt] = subject
	return rt
}

func (f *fakeOIDC) Refresh(ctx context.Context, rt string) (*auth.Tokens, error) {
	time.Sleep(f.slow) // the way to the sign-in service and back
	f.mu.Lock()
	defer f.mu.Unlock()
	if ctx.Err() != nil {
		f.refreshed++ // the old refresh token was used, and nobody was there to get the new one
		return nil, fmt.Errorf("%w: %v", auth.ErrNoProvider, ctx.Err())
	}
	t := *f.tokens
	t.Expiry = time.Now().Add(5 * time.Minute)
	t.IDToken = ""
	if rt == "admin-rt" {
		f.adminRefreshes++
		t.AccessToken, t.RefreshToken, t.Scope = "admin-at", "admin-rt", "openid profile email kc-admin-api"
		return &t, nil
	}
	if !strings.HasPrefix(rt, "offline-") {
		f.refreshed++
		return &t, nil
	}
	f.refreshes = append(f.refreshes, rt)
	if f.refreshErr != nil {
		return nil, f.refreshErr
	}
	subject, ok := f.offline[rt]
	if !ok {
		return nil, fmt.Errorf("%w: invalid_grant", auth.ErrRefused)
	}
	// Keycloak gives a new refresh token at every refresh and refuses the old one.
	delete(f.offline, rt)
	t.Subject, t.RefreshToken, t.Scope = subject, f.newOffline(subject), "openid profile email offline_access"
	return &t, nil
}

func (f *fakeOIDC) Revoke(_ context.Context, rt string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, rt)
	delete(f.offline, rt)
	return nil
}

// VerifyLogout takes "sid:<session>" and "sub:<subject>" for logout tokens.
func (f *fakeOIDC) VerifyLogout(_ context.Context, raw string) (*auth.SignedOut, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return nil, auth.ErrNoProvider
	}
	if sid, ok := strings.CutPrefix(raw, "sid:"); ok {
		return &auth.SignedOut{SessionID: sid, Subject: f.tokens.Subject}, nil
	}
	if sub, ok := strings.CutPrefix(raw, "sub:"); ok {
		return &auth.SignedOut{Subject: sub}, nil
	}
	return nil, auth.ErrInvalidToken
}

func (f *fakeOIDC) LogoutURL(_ context.Context, idToken, post string) string {
	return "https://auth.example.test/logout?id_token_hint=" + idToken + "&post_logout_redirect_uri=" + url.QueryEscape(post)
}

// barToken is the access token that an app's suite bar sends in the tests; it belongs to the signed-in person.
const barToken = "bar-token"

func (f *fakeOIDC) VerifyAccess(_ context.Context, raw string) (*auth.Tokens, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return nil, auth.ErrNoProvider
	}
	if raw != barToken {
		return nil, auth.ErrInvalidToken
	}
	t := *f.tokens
	t.AccessToken, t.RefreshToken, t.IDToken = raw, "", ""
	return &t, nil
}

// fakeSummaries answers per base URL.
type fakeSummaries struct {
	calls int
	lang  string
	token string
	byURL map[string]*summary.Summary
	errs  map[string]error
}

func (f *fakeSummaries) Fetch(_ context.Context, baseURL, publicURL, token, lang string) (*summary.Summary, error) {
	f.calls++
	f.lang, f.token = lang, token
	if err := f.errs[baseURL]; err != nil {
		return nil, err
	}
	return f.byURL[baseURL], nil
}

type testEnv struct {
	t       *testing.T
	srv     *Server
	ts      *httptest.Server
	oidc    *fakeOIDC
	sums    *fakeSummaries
	feeds   *fakeFeeds
	demos   *fakeDemos
	agendas *fakeAgendas
	store   *store.Store
}

// fakeFeeds answers per base URL; an app without an answer has no feed.
type fakeFeeds struct {
	mu    sync.Mutex
	calls []string
	day   time.Time
	byURL map[string]*feed.Feed
	errs  map[string]error
}

func (f *fakeFeeds) Fetch(_ context.Context, baseURL, publicURL, token, lang string, day time.Time) (*feed.Feed, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, baseURL)
	f.day = day
	if err := f.errs[baseURL]; err != nil {
		return nil, err
	}
	if v, ok := f.byURL[baseURL]; ok {
		return v, nil
	}
	return nil, feed.ErrNotSupported
}

// fakeDemos answers per base URL; an app without an answer has no example data support.
type fakeDemos struct {
	mu    sync.Mutex
	calls []string // method and base URL
	tz    string
	byURL map[string]*demo.Status
	errs  map[string]error
	links map[string]map[string]string // what each app was told, by base URL
	// records are the example records that an app gives after adding.
	records map[string]map[string]string
}

func (f *fakeDemos) Link(_ context.Context, baseURL, _ string, links map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.links == nil {
		f.links = map[string]map[string]string{}
	}
	f.links[baseURL] = links
	return nil
}

func (f *fakeDemos) Do(_ context.Context, method, baseURL, token, lang, tz string) (demo.Status, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, method+" "+baseURL)
	f.tz = tz
	if err := f.errs[baseURL]; err != nil {
		return demo.Status{}, err
	}
	st, ok := f.byURL[baseURL]
	if !ok {
		return demo.Status{}, demo.ErrNotSupported
	}
	switch method {
	case demo.Add:
		*st = demo.Status{Present: true, Items: 12, Records: f.records[baseURL]}
	case demo.Remove:
		*st = demo.Status{}
	}
	return *st, nil
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	cfg := config.Config{
		PublicURL: "http://suite.example.test", Issuer: "https://auth.example.test/realms/jsp-suite", ClientID: "suite-portal",
		ClientSecret: "portal-secret-for-tests",
		Language:     "fi", SessionIdle: time.Hour, SessionMax: 2 * time.Hour, SummaryTTL: time.Minute, Downloads: true,
		Organization: "Example Oy",
	}
	raw := map[string]string{
		"PORTAL_URL": "http://x", "OIDC_ISSUER": "http://x", "OIDC_CLIENT_SECRET": "s",
		"CONTRACTS_URL": "https://contracts.example.test", "CONTRACTS_INTERNAL_URL": "http://contracts:8080",
		"DOCUMENTS_URL": "https://documents.example.test", "QUOTES_URL": "https://quotes.example.test",
		"CALENDAR_URL": "https://calendar.example.test", "CASHFLOW_URL": "https://cashflow.example.test",
	}
	loaded, err := config.Load(func(k string) string { return raw[k] })
	if err != nil {
		t.Fatal(err)
	}
	cfg.Modules = loaded.Modules
	o := &fakeOIDC{exchangeOK: true, tokens: &auth.Tokens{
		AccessToken: "at", RefreshToken: "rt", IDToken: "idt", Expiry: time.Now().Add(5 * time.Minute),
		Subject: "sub-1", Name: "Maija Meikäläinen", Email: "maija@example.com",
		Roles: map[string][]string{"suite-portal": {"user"}, "contract-reminder": {"editor"}, "document-expiry-tracker": {"viewer"}, "business-calendar": {"viewer"}},
	}}
	s := &fakeSummaries{byURL: map[string]*summary.Summary{
		"http://contracts:8080": {Contract: 1, Items: []summary.Item{
			{ID: "due", Label: "Irtisanomisaika päättymässä", Value: 2, Tone: "warning", URL: "https://contracts.example.test/contracts"},
			{ID: "all", Label: "<script>alert(1)</script>", Value: 7, Tone: "neutral"},
		}},
		"https://documents.example.test": {Contract: 1},
	}, errs: map[string]error{}}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	f := &fakeFeeds{byURL: map[string]*feed.Feed{}, errs: map[string]error{}}
	d := &fakeDemos{byURL: map[string]*demo.Status{}, errs: map[string]error{}}
	a := &fakeAgendas{byURL: map[string]*feed.AgendaAnswer{}, errs: map[string]error{}}
	srv, err := New(cfg, o, auth.NewStore(cfg.SessionIdle, cfg.SessionMax), s, f, d, a, st, slog.New(slog.NewTextHandler(io.Discard, nil)), "test")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &testEnv{t: t, srv: srv, ts: ts, oidc: o, sums: s, feeds: f, demos: d, agendas: a, store: st}
}

// chooseAppSet stores the organisation's app set, as after the first-run step.
func (e *testEnv) chooseAppSet(id string) {
	e.t.Helper()
	if err := e.store.SaveSetting(e.t.Context(), appSetKey, []byte(id)); err != nil {
		e.t.Fatal(err)
	}
}

type browser struct {
	e *testEnv
	c *http.Client
}

func (e *testEnv) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{e: e, c: &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (b *browser) get(path string, header ...string) (*http.Response, string) {
	req, _ := http.NewRequest(http.MethodGet, b.e.ts.URL+path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	return b.do(req)
}

// getIn is get in another language: the person's own choice, put back to Finnish afterwards.
func (b *browser) getIn(lang, path string, header ...string) (*http.Response, string) {
	b.get("/language?lang=" + lang)
	defer b.get("/language?lang=fi")
	return b.get(path, header...)
}

func (b *browser) post(path string, form url.Values) (*http.Response, string) {
	req, _ := http.NewRequest(http.MethodPost, b.e.ts.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return b.do(req)
}

func (b *browser) do(req *http.Request) (*http.Response, string) {
	b.e.t.Helper()
	resp, err := b.c.Do(req)
	if err != nil {
		b.e.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, string(body)
}

// signIn goes through the sign-in and returns the redirect after the callback.
func (b *browser) signIn(next string) *http.Response {
	b.e.t.Helper()
	resp, _ := b.get("/auth/login?next=" + url.QueryEscape(next))
	if resp.StatusCode != http.StatusSeeOther {
		b.e.t.Fatalf("login: status %d", resp.StatusCode)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	return resp
}

func TestWelcomeAndHeaders(t *testing.T) {
	e := newTestEnv(t)
	resp, body := e.browser().get("/", "Accept-Language", "en-GB,en;q=0.9")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "Your business apps in one place") || !strings.Contains(body, `href="/auth/login"`) {
		t.Fatalf("welcome: %d", resp.StatusCode)
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "form-action 'self' https://auth.example.test") {
		t.Errorf("CSP: %q", csp)
	}
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy"} {
		if resp.Header.Get(h) == "" {
			t.Errorf("missing %s", h)
		}
	}
	if resp, _ := e.browser().get("/healthz"); resp.StatusCode != http.StatusOK {
		t.Errorf("healthz: %d", resp.StatusCode)
	}
	if resp, body := e.browser().get("/nope"); resp.StatusCode != http.StatusNotFound || !strings.Contains(body, "Sivua ei löytynyt") {
		t.Errorf("not found: %d", resp.StatusCode)
	}
	if resp, _ := e.browser().get("/static/app.css"); resp.StatusCode != http.StatusOK {
		t.Errorf("static: %d", resp.StatusCode)
	}
}

func TestSignInAndDashboard(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	resp := b.signIn("/?x=1")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/?x=1" {
		t.Fatalf("callback: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, body := b.get("/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("home: %d", resp.StatusCode)
	}
	for _, want := range []string{"Hei, Maija Meikäläinen", "Sopimusmuistuttaja", "Asiakirjaseuranta", "Vuosikello",
		"Inventaariolaskuri", `href="/downloads/stock"`, `data-summary="/summary/contracts"`, "Example Oy", "Kirjaudu ulos"} {
		if !strings.Contains(body, want) {
			t.Errorf("home lacks %q", want)
		}
	}
	// Server apps open through their single sign-on, so the app's own sign-in page is skipped.
	if !strings.Contains(body, `href="https://contracts.example.test/auth/oidc/login?next=%2F&amp;lang=fi"`) {
		t.Error("the tile of a server app does not open through single sign-on")
	}
	if strings.Contains(body, `href="https://contracts.example.test/"`) {
		t.Error("the tile of a server app links to the app's start page")
	}
	if strings.Contains(body, "Tarjouslaskuri") {
		t.Error("an app without a role is shown")
	}
	if strings.Contains(body, "Käyttäjien hallinta") {
		t.Error("a non-admin sees user management")
	}
	if strings.Contains(body, "github.com/JSP-IT/stock-counter/releases") {
		t.Error("a download tile links to GitHub instead of the download page")
	}
	if m := regexp.MustCompile(`>\s*(home|summary|nav|error|welcome|desc)\.[a-z_.]+\s*<`).FindString(body); m != "" {
		t.Errorf("untranslated key %q", m)
	}

	// Numbers: escaped, cached, in the person's language.
	resp, frag := b.getIn("en", "/summary/contracts")
	if resp.StatusCode != http.StatusOK || !strings.Contains(frag, "Irtisanomisaika päättymässä") || !strings.Contains(frag, "tone-warning") ||
		strings.Contains(frag, "<script>") || !strings.Contains(frag, "&lt;script&gt;") || !strings.Contains(frag, "(needs attention)") {
		t.Errorf("summary fragment: %d %s", resp.StatusCode, frag)
	}
	if !strings.Contains(frag, `href="https://contracts.example.test/auth/oidc/login?next=%2Fcontracts&amp;lang=en"`) {
		t.Errorf("a number does not open its page through single sign-on: %s", frag)
	}
	if e.sums.lang != "en" || e.sums.token != "at" {
		t.Errorf("summary request: lang %q token %q", e.sums.lang, e.sums.token)
	}
	b.getIn("en", "/summary/contracts")
	if e.sums.calls != 1 {
		t.Errorf("summary not cached: %d calls", e.sums.calls)
	}
	if _, frag := b.get("/summary/documents"); !strings.Contains(frag, "Ei huomioitavaa") {
		t.Errorf("empty summary: %s", frag)
	}
	if resp, _ := b.get("/summary/quotes"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("summary of an app without a role: %d", resp.StatusCode)
	}
	if resp, _ := b.get("/summary/expenses"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("summary of a download: %d", resp.StatusCode)
	}
	e.sums.errs["https://documents.example.test"] = summary.ErrForbidden
	e.sums.byURL["https://documents.example.test"] = nil
	if _, frag := b.getIn("en", "/summary/documents"); !strings.Contains(frag, "did not accept your sign-in") {
		t.Errorf("forbidden summary: %s", frag)
	}

	// Sign-out needs the CSRF token and goes to the provider.
	resp, _ = b.post("/auth/logout", url.Values{"csrf": {"wrong"}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("logout without CSRF: %d", resp.StatusCode)
	}
	csrf := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(body)
	if csrf == nil {
		t.Fatal("no CSRF field")
	}
	resp, _ = b.post("/auth/logout", url.Values{"csrf": {csrf[1]}})
	loc := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusSeeOther || !strings.Contains(loc, "id_token_hint=idt") || !strings.Contains(loc, url.QueryEscape("http://suite.example.test/")) {
		t.Errorf("logout: %d %q", resp.StatusCode, loc)
	}
	if _, body := b.get("/"); !strings.Contains(body, "/auth/login") {
		t.Error("still signed in after sign-out")
	}
	if _, frag := b.get("/summary/contracts"); !strings.Contains(frag, "Kirjaudu uudelleen") {
		t.Errorf("summary after sign-out: %s", frag)
	}
}

func TestAdminAndRefresh(t *testing.T) {
	e := newTestEnv(t)
	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	// Past the first-run step.
	e.chooseAppSet("all")
	e.oidc.tokens.Expiry = time.Now().Add(10 * time.Second) // about to expire: the next page refreshes
	b := e.browser()
	b.signIn("/")
	_, body := b.get("/")
	if !strings.Contains(body, "https://auth.example.test/admin/jsp-suite/console/") {
		t.Error("admin lacks the user management link")
	}
	if e.oidc.refreshed != 1 {
		t.Errorf("refreshed %d times", e.oidc.refreshed)
	}
}

// Two refreshes with the same refresh token would make Keycloak end the sign-in.
func TestPagesAtTheSameTimeRefreshOnce(t *testing.T) {
	e := newTestEnv(t)
	e.chooseAppSet("all")
	e.oidc.tokens.Expiry = time.Now().Add(10 * time.Second)
	b := e.browser()
	b.signIn("/")
	e.oidc.slow = 50 * time.Millisecond
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			resp, err := b.c.Get(e.ts.URL + "/")
			if err != nil {
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			if body, _ := io.ReadAll(resp.Body); !strings.Contains(string(body), "/auth/logout") {
				t.Errorf("status %d, and the page is not that of a signed-in person", resp.StatusCode)
			}
		})
	}
	wg.Wait()
	if e.oidc.refreshed != 1 {
		t.Errorf("refreshed %d times", e.oidc.refreshed)
	}
}

// A browser that leaves the page while the tokens are refreshed must not lose the new ones.
func TestRefreshGoesOnWithoutTheBrowser(t *testing.T) {
	e := newTestEnv(t)
	e.chooseAppSet("all")
	e.oidc.tokens.Expiry = time.Now().Add(10 * time.Second)
	b := e.browser()
	b.signIn("/")
	e.oidc.slow = 100 * time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, e.ts.URL+"/", nil)
	if resp, err := b.c.Do(req); err == nil {
		resp.Body.Close()
		t.Fatal("the page was ready too early for this test")
	}
	b.get("/")
	if e.oidc.refreshed != 1 {
		t.Errorf("refreshed %d times", e.oidc.refreshed)
	}
}

func TestSignInFailures(t *testing.T) {
	e := newTestEnv(t)

	// No role in the portal.
	e.oidc.tokens.Roles = map[string][]string{"contract-reminder": {"admin"}}
	if resp := e.browser().signIn("/"); resp.StatusCode != http.StatusForbidden {
		t.Errorf("no portal role: %d", resp.StatusCode)
	}
	e.oidc.tokens.Roles["suite-portal"] = []string{"user"}

	// An unknown or expired state (a sign-in page left open, or one from before a restart) starts the sign-in again.
	b := e.browser()
	resp, _ := b.get("/auth/login?next=" + url.QueryEscape("/x"))
	loc, _ := url.Parse(resp.Header.Get("Location"))
	state := loc.Query().Get("state")
	if resp, _ := b.get("/auth/oidc/callback?code=good&state=other"); resp.StatusCode != http.StatusSeeOther ||
		resp.Header.Get("Location") != "/auth/login?retry=1&next=%2F" {
		t.Errorf("unknown state: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, _ := b.get("/auth/oidc/callback?code=good"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("no state: %d", resp.StatusCode)
	}

	// A known state without its cookie starts again once, keeping where the person was going; the second time
	// the browser evidently does not keep cookies, so it gets the error page instead of a loop.
	nb := e.browser()
	resp, _ = nb.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(state))
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/auth/login?retry=1&next=%2Fx" {
		t.Fatalf("no state cookie: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, _ := nb.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(state)); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("reused state: %d", resp.StatusCode)
	}
	resp, _ = e.browser().get("/auth/login?retry=1&next=%2Fx")
	loc, _ = url.Parse(resp.Header.Get("Location"))
	if resp, body := e.browser().get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state"))); resp.StatusCode != http.StatusBadRequest ||
		!strings.Contains(body, "Kirjautuminen ei onnistunut") {
		t.Errorf("no state cookie on the retry: %d", resp.StatusCode)
	}

	// The retry signs in normally when the cookie is there.
	rb := e.browser()
	if resp := rb.signIn("/x"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/x" {
		t.Errorf("sign-in after a restart: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	b2 := e.browser()
	resp, _ = b2.get("/auth/login")
	loc, _ = url.Parse(resp.Header.Get("Location"))
	if resp, _ := b2.get("/auth/oidc/callback?error=access_denied&state=" + url.QueryEscape(loc.Query().Get("state"))); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("provider error: %d", resp.StatusCode)
	}

	// Open redirect attempts end at the dashboard.
	for _, next := range []string{"//evil.example", "https://evil.example", "/\\evil", "/\t/evil.example", "x"} {
		b := e.browser()
		if resp := b.signIn(next); resp.Header.Get("Location") != "/" {
			t.Errorf("next %q redirects to %q", next, resp.Header.Get("Location"))
		}
	}

	// Provider down.
	e.oidc.down = true
	if resp, body := e.browser().get("/auth/login"); resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body, "Kirjautumispalveluun") {
		t.Errorf("provider down: %d", resp.StatusCode)
	}
}

func TestLanguageSwitch(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	resp, _ := b.get("/language?lang=en&next=/")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" {
		t.Fatalf("switch: %d", resp.StatusCode)
	}
	if _, body := b.get("/"); !strings.Contains(body, "Sign in") || !strings.Contains(body, `lang="en"`) {
		t.Error("language did not change")
	}
	if resp, _ := b.get("/language?lang=sv&next=https://evil.example"); resp.Header.Get("Location") != "/" {
		t.Errorf("bad switch: %q", resp.Header.Get("Location"))
	}
	if resp, _ := b.get("/language?lang=en&next=/%09/evil.example"); resp.Header.Get("Location") != "/" {
		t.Errorf("address with a tab: %q", resp.Header.Get("Location"))
	}
}

func TestUsersURL(t *testing.T) {
	if got := usersURL("http://auth.localhost:8480/realms/jsp-suite"); got != "http://auth.localhost:8480/admin/jsp-suite/console/" {
		t.Errorf("usersURL: %q", got)
	}
	if usersURL("https://login.example.com/") != "" {
		t.Error("usersURL for a non-Keycloak issuer")
	}
}
