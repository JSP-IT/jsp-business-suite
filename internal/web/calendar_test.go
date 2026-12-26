package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// fakeAgendas answers per base URL; an app without an answer has no agenda.
type fakeAgendas struct {
	mu       sync.Mutex
	calls    []string
	lang     string
	token    string
	scope    string
	from, to time.Time
	byURL    map[string]*feed.AgendaAnswer
	errs     map[string]error
}

func (f *fakeAgendas) Agenda(_ context.Context, baseURL, publicURL, token, lang, scope string, from, to time.Time) (*feed.AgendaAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, baseURL)
	f.lang, f.token, f.scope, f.from, f.to = lang, token, scope, from, to
	if err := f.errs[baseURL]; err != nil {
		return nil, err
	}
	if a, ok := f.byURL[baseURL]; ok {
		return a, nil
	}
	return nil, feed.ErrNotSupported
}

func (f *fakeAgendas) takeCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.calls
	f.calls = nil
	return c
}

// clock is the server's time in the tests.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func (e *testEnv) clock() *clock {
	c := &clock{t: time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)}
	e.srv.now, e.store.Now = c.Now, c.Now
	return c
}

// startCalendar presses the create button and returns the redirect to the sign-in service.
func (b *browser) startCalendar() *http.Response {
	b.e.t.Helper()
	_, page := b.get("/calendar")
	resp, _ := b.post("/calendar", url.Values{"csrf": {csrfOf(b.e.t, page)}, "action": {"create"}})
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "https://auth.example.test/auth?") {
		b.e.t.Fatalf("create: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	return resp
}

// createCalendar goes through the create flow and returns the redirect after the callback.
func (b *browser) createCalendar() *http.Response {
	b.e.t.Helper()
	loc, _ := url.Parse(b.startCalendar().Header.Get("Location"))
	resp, _ := b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	return resp
}

var subscriptionPath = regexp.MustCompile(`http://suite\.example\.test(/calendar/[A-Za-z0-9_-]{43}\.ics)`)

// calendarPath reads the subscription's path from the page.
func (b *browser) calendarPath() string {
	b.e.t.Helper()
	_, page := b.get("/calendar")
	m := subscriptionPath.FindStringSubmatch(page)
	if m == nil {
		b.e.t.Fatal("no subscription address on the page")
	}
	return m[1]
}

// fetch gets a calendar as a calendar app does: without cookies.
func (e *testEnv) fetch(path string) (*http.Response, string) {
	return e.browser().get(path)
}

func (e *testEnv) subscription(subject string) store.Subscription {
	e.t.Helper()
	sub, err := e.store.Subscription(context.Background(), subject)
	if err != nil {
		e.t.Fatal(err)
	}
	return sub
}

// sealedRefresh opens the stored offline token.
func (e *testEnv) sealedRefresh(subject string) string {
	e.t.Helper()
	rt, err := e.srv.sealer.Open(e.subscription(subject).RefreshSealed, refreshAD(subject))
	if err != nil {
		e.t.Fatal(err)
	}
	return string(rt)
}

func TestCalendarPage(t *testing.T) {
	e := newTestEnv(t)
	if resp, _ := e.browser().get("/calendar"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/auth/login?next=%2Fcalendar" {
		t.Fatalf("signed out: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	b := e.browser()
	b.signIn("/")
	if _, home := b.get("/"); !strings.Contains(home, `href="/calendar">Kalenteritilaus</a>`) {
		t.Error("the dashboard has no link to the calendar subscription")
	}
	sessionCookie := func() string {
		for _, c := range b.c.Jar.Cookies(mustURL(e.ts.URL)) {
			if c.Name == "suite_session" {
				return c.Value
			}
		}
		return ""
	}
	session := sessionCookie()

	// No subscription.
	resp, page := b.get("/calendar")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page: %d", resp.StatusCode)
	}
	for _, want := range []string{"Sinulla ei ole vielä kalenteritilausta.", `value="create"`, "Luo tilausosoitteeni", "Älä jaa sitä muille."} {
		if !strings.Contains(page, want) {
			t.Errorf("empty page lacks %q", want)
		}
	}
	if strings.Contains(page, `value="stop"`) {
		t.Error("stop offered without a subscription")
	}
	if m := regexp.MustCompile(`>\s*(calendar|home|error)\.[a-z_.]+\s*<`).FindString(page); m != "" {
		t.Errorf("untranslated key %q", m)
	}

	// CSRF and unknown actions.
	csrf := csrfOf(t, page)
	if resp, _ := b.post("/calendar", url.Values{"csrf": {"wrong"}, "action": {"create"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	if resp, _ := b.post("/calendar", url.Values{"csrf": {csrf}, "action": {"explode"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown action: %d", resp.StatusCode)
	}
	if len(e.oidc.lastScopes) != 0 {
		t.Errorf("a refused request started the sign-in: %v", e.oidc.lastScopes)
	}

	// Creating asks the sign-in service for an offline token and keeps the session.
	resp = b.createCalendar()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/calendar?done=created" {
		t.Fatalf("callback: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if strings.Join(e.oidc.lastScopes, " ") != "offline_access" {
		t.Errorf("scopes asked: %v", e.oidc.lastScopes)
	}
	if sessionCookie() != session {
		t.Error("the calendar flow replaced the session")
	}
	resp, page = b.get("/calendar?done=created")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("active page: %d", resp.StatusCode)
	}
	path := subscriptionPath.FindStringSubmatch(page)
	if path == nil {
		t.Fatalf("no address: %s", page)
	}
	for _, want := range []string{"Tilausosoitteesi on valmis.", `readonly`, `href="webcal://suite.example.test` + path[1] + `"`,
		"Luotu ", "Kalenterisi ei ole vielä hakenut tapahtumia.", "Outlook", "Google-kalenteri", "Applen Kalenteri",
		`value="create"`, "Luo uusi osoite", `value="stop"`, "Lopeta tilaus"} {
		if !strings.Contains(page, want) {
			t.Errorf("active page lacks %q", want)
		}
	}

	// The database has only the hash of the token and sealed secrets.
	sub := e.subscription("sub-1")
	token := strings.TrimSuffix(strings.TrimPrefix(path[1], "/calendar/"), ".ics")
	if string(sub.TokenHash) != string(hashToken(token)) || sub.Lang != "fi" || sub.Broken() {
		t.Errorf("stored: %+v", sub)
	}
	if strings.Contains(string(sub.TokenSealed), token) || strings.Contains(string(sub.RefreshSealed), "offline-") {
		t.Error("a secret is stored in the clear")
	}
	if rt := e.sealedRefresh("sub-1"); rt != "offline-1" {
		t.Errorf("stored offline token %q", rt)
	}

	// The page in English, after a sign-in elsewhere ended the offline session.
	if err := e.store.BreakSubscription(context.Background(), "sub-1", sub.TokenHash); err != nil {
		t.Fatal(err)
	}
	_, page = b.get("/calendar", "Accept-Language", "en")
	for _, want := range []string{"has stopped working", "Create my subscription address", "Stop the subscription"} {
		if !strings.Contains(page, want) {
			t.Errorf("broken page lacks %q", want)
		}
	}
	if subscriptionPath.MatchString(page) {
		t.Error("the broken page shows the address")
	}
}

func mustURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}

func TestCalendarCreateRefused(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	b.signIn("/")

	// Another person is signed in at the sign-in service.
	e.oidc.offlineFor = "sub-2"
	if resp := b.createCalendar(); resp.Header.Get("Location") != "/calendar?error=person" {
		t.Errorf("another person: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	e.oidc.offlineFor = ""
	if _, page := b.get("/calendar?error=person"); !strings.Contains(page, "Kirjautumispalvelussa oli kirjautuneena toinen henkilö.") {
		t.Error("no message about another person")
	}

	// The dashboard's client lacks the optional client scope offline_access.
	e.oidc.noOffline = true
	if resp := b.createCalendar(); resp.Header.Get("Location") != "/calendar?error=offline" {
		t.Errorf("no offline scope: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	e.oidc.noOffline = false

	// The person cancels at the sign-in service.
	loc, _ := url.Parse(b.startCalendar().Header.Get("Location"))
	if resp, _ := b.get("/auth/oidc/callback?error=access_denied&state=" + url.QueryEscape(loc.Query().Get("state"))); resp.Header.Get("Location") != "/calendar?error=failed" {
		t.Errorf("cancelled: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	if _, err := e.store.Subscription(context.Background(), "sub-1"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a refused flow stored a subscription: %v", err)
	}
	if len(e.oidc.revoked) != 2 || e.oidc.revoked[0] != "offline-1" || e.oidc.revoked[1] != "offline-2" {
		t.Errorf("unused offline tokens not revoked: %v", e.oidc.revoked)
	}

	// The session ended while the person was at the sign-in service.
	other := e.browser()
	other.signIn("/")
	loc, _ = url.Parse(other.startCalendar().Header.Get("Location"))
	for _, c := range other.c.Jar.Cookies(mustURL(e.ts.URL)) {
		if c.Name == "suite_session" {
			e.srv.sessions.Delete(c.Value)
		}
	}
	if resp, _ := other.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state"))); resp.Header.Get("Location") != "/auth/login?next=%2Fcalendar" {
		t.Errorf("session ended: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	// The sign-in service is down.
	e.oidc.down = true
	_, page := b.get("/calendar")
	if resp, _ := b.post("/calendar", url.Values{"csrf": {csrfOf(t, page)}, "action": {"create"}}); resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("provider down: %d", resp.StatusCode)
	}
}

// agendaOf builds an app's answer.
func agendaOf(items ...feed.Item) *feed.AgendaAnswer {
	return &feed.AgendaAnswer{Contract: 1, Items: items}
}

func TestCalendarFeed(t *testing.T) {
	e := newTestEnv(t)
	clk := e.clock()
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	end := at("2026-12-09T11:30:00Z")
	e.agendas.byURL["http://contracts:8080"] = agendaOf(
		feed.Item{ID: "deadline:42:notice", Kind: "agenda", AllDay: true, Time: at("2026-12-31T00:00:00Z"),
			Title: "Irtisanomisaika päättyy: Siivous, Oy", Detail: "Ilmoitus; sähköpostilla", URL: "https://contracts.example.test/contracts/42"},
		feed.Item{ID: "meeting:7", Kind: "agenda", Time: at("2026-12-09T10:00:00Z"), End: &end, Title: "Sopimusneuvottelu"},
	)
	e.agendas.errs["https://documents.example.test"] = fmt.Errorf("%w: connection refused", feed.ErrUnavailable)
	// business-calendar has no agenda (an older version): it is simply left out.

	b := e.browser()
	b.signIn("/")
	b.createCalendar()
	path := b.calendarPath()

	resp, body := e.fetch(path)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("feed: %d %s", resp.StatusCode, body)
	}
	for h, want := range map[string]string{"Content-Type": "text/calendar; charset=utf-8", "Cache-Control": "private, max-age=900",
		"Content-Disposition": `inline; filename="jsp-it-business-suite.ics"`} {
		if got := resp.Header.Get(h); got != want {
			t.Errorf("%s: %q", h, got)
		}
	}
	if resp.Header.Get("Set-Cookie") != "" {
		t.Error("the feed sets a cookie")
	}
	unfolded := strings.ReplaceAll(body, "\r\n ", "")
	for _, want := range []string{
		"BEGIN:VCALENDAR\r\n", "PRODID:-//JSP-IT//JSP-IT Business Suite//EN\r\n", "X-WR-CALNAME:JSP-IT Business Suite\r\n",
		"X-WR-TIMEZONE:UTC\r\n", "REFRESH-INTERVAL;VALUE=DURATION:PT30M\r\n", "X-PUBLISHED-TTL:PT30M\r\n",
		"UID:contract-reminder.deadline:42:notice@suite.example.test\r\n", "DTSTART;VALUE=DATE:20261231\r\n",
		"SUMMARY:Irtisanomisaika päättyy: Siivous\\, Oy\r\n", "DESCRIPTION:Ilmoitus\\; sähköpostilla\\nContract Reminder\r\n",
		"URL:https://contracts.example.test/auth/oidc/login?next=%2Fcontracts%2F42\r\n", "CATEGORIES:Contract Reminder\r\n",
		"UID:contract-reminder.meeting:7@suite.example.test\r\n", "DTSTART:20261209T100000Z\r\nDTEND:20261209T113000Z\r\n",
		"DESCRIPTION:Contract Reminder\r\n", "END:VCALENDAR\r\n",
	} {
		if !strings.Contains(unfolded, want) {
			t.Errorf("calendar lacks %q", want)
		}
	}
	// Only the apps the person has a role in are asked (not Quotation Calculator), with the person's language and
	// 92 days from two weeks ago.
	if calls := e.agendas.takeCalls(); !sameSet(calls, []string{"http://contracts:8080", "https://documents.example.test", "https://calendar.example.test"}) {
		t.Errorf("apps asked: %v", calls)
	}
	if e.agendas.lang != "fi" || e.agendas.token != "at" || e.agendas.from.Format(time.DateOnly) != "2026-11-24" ||
		e.agendas.to.Format(time.DateOnly) != "2027-02-23" {
		t.Errorf("agenda request: %q %q %v %v", e.agendas.lang, e.agendas.token, e.agendas.from, e.agendas.to)
	}
	// The sign-in service gave a new refresh token, which replaced the old one.
	if rt := e.sealedRefresh("sub-1"); rt != "offline-2" {
		t.Errorf("stored offline token after a refresh: %q", rt)
	}
	if used := e.subscription("sub-1").LastUsedAt; !used.Equal(clk.Now()) {
		t.Errorf("last used %v", used)
	}

	// A calendar that lacks an app is reused only briefly.
	clk.add(time.Minute)
	if resp, again := e.fetch(path); resp.StatusCode != http.StatusOK || again != body {
		t.Errorf("cached feed: %d", resp.StatusCode)
	}
	if len(e.oidc.refreshes) != 1 || len(e.agendas.takeCalls()) != 0 {
		t.Errorf("a cached feed reached the sign-in service or the apps: %v", e.oidc.refreshes)
	}
	delete(e.agendas.errs, "https://documents.example.test")
	clk.add(2 * time.Minute)
	e.fetch(path)
	if len(e.oidc.refreshes) != 2 || len(e.agendas.takeCalls()) != 3 {
		t.Errorf("an incomplete calendar was kept: %v", e.oidc.refreshes)
	}
	if rt := e.sealedRefresh("sub-1"); rt != "offline-3" {
		t.Errorf("stored offline token after the second refresh: %q", rt)
	}

	// A complete one for 15 minutes; the use is recorded at most once an hour.
	clk.add(14 * time.Minute)
	e.fetch(path)
	if len(e.oidc.refreshes) != 2 {
		t.Errorf("complete calendar rebuilt within 15 minutes: %v", e.oidc.refreshes)
	}
	if used := e.subscription("sub-1").LastUsedAt; !used.Equal(clk.Now().Add(-17 * time.Minute)) {
		t.Errorf("last used updated within the hour: %v", used)
	}
	clk.add(2 * time.Minute)
	e.fetch(path)
	if len(e.oidc.refreshes) != 3 {
		t.Errorf("calendar not rebuilt after 15 minutes: %v", e.oidc.refreshes)
	}
	clk.add(45 * time.Minute)
	e.fetch(path)
	if used := e.subscription("sub-1").LastUsedAt; !used.Equal(clk.Now()) {
		t.Errorf("last used not updated after an hour: %v", used)
	}
	if _, page := b.get("/calendar"); !strings.Contains(page, "Kalenterisi haki tapahtumat viimeksi 8.12.2026 klo 10.04.") {
		t.Error("the page does not tell when the calendar was last fetched")
	}

	// Unknown and malformed addresses get a plain 404.
	for _, p := range []string{"/calendar/" + strings.Repeat("A", 43) + ".ics", "/calendar/short.ics", strings.TrimSuffix(path, ".ics"),
		strings.TrimSuffix(path, ".ics") + ".ICS", "/calendar/" + strings.Repeat("A", 42) + "!.ics"} {
		if resp, body := e.fetch(p); resp.StatusCode != http.StatusNotFound || strings.Contains(body, "<") {
			t.Errorf("%s: %d %q", p, resp.StatusCode, body)
		}
	}
	// A person who lost access to the suite gets nothing.
	e.oidc.tokens.Roles = map[string][]string{"contract-reminder": {"editor"}}
	clk.add(16 * time.Minute)
	if resp, _ := e.fetch(path); resp.StatusCode != http.StatusNotFound {
		t.Errorf("without a suite role: %d", resp.StatusCode)
	}
}

func TestCalendarFeedProviderProblems(t *testing.T) {
	e := newTestEnv(t)
	clk := e.clock()
	b := e.browser()
	b.signIn("/")
	b.createCalendar()
	path := b.calendarPath()

	// The sign-in service does not answer: try again later, the subscription stays.
	e.oidc.refreshErr = fmt.Errorf("%w: connection refused", auth.ErrNoProvider)
	resp, _ := e.fetch(path)
	if resp.StatusCode != http.StatusServiceUnavailable || resp.Header.Get("Retry-After") == "" {
		t.Errorf("provider down: %d %q", resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	if e.subscription("sub-1").Broken() {
		t.Error("an unreachable provider broke the subscription")
	}
	if len(e.agendas.takeCalls()) != 0 {
		t.Error("apps asked without a token")
	}

	// The sign-in service refuses the token (the person was disabled or signed out everywhere).
	e.oidc.refreshErr = fmt.Errorf("%w: invalid_grant", auth.ErrRefused)
	clk.add(time.Minute)
	if resp, body := e.fetch(path); resp.StatusCode != http.StatusNotFound || strings.Contains(body, "invalid_grant") {
		t.Errorf("refused: %d %q", resp.StatusCode, body)
	}
	if !e.subscription("sub-1").Broken() {
		t.Error("a refused token did not break the subscription")
	}
	refreshes := len(e.oidc.refreshes)
	if resp, _ := e.fetch(path); resp.StatusCode != http.StatusNotFound || len(e.oidc.refreshes) != refreshes {
		t.Errorf("broken subscription: %d, refreshed again %v", resp.StatusCode, len(e.oidc.refreshes) != refreshes)
	}
	if _, page := b.get("/calendar"); !strings.Contains(page, "on lakannut toimimasta") {
		t.Error("the page does not show the broken subscription")
	}

	// Creating a new address mends it.
	e.oidc.refreshErr = nil
	b.createCalendar()
	newPath := b.calendarPath()
	if newPath == path {
		t.Fatal("the new address is the old one")
	}
	if resp, _ := e.fetch(newPath); resp.StatusCode != http.StatusOK {
		t.Errorf("new address: %d", resp.StatusCode)
	}
	if resp, _ := e.fetch(path); resp.StatusCode != http.StatusNotFound {
		t.Errorf("old address: %d", resp.StatusCode)
	}
}

func TestCalendarRenewAndStop(t *testing.T) {
	e := newTestEnv(t)
	e.clock()
	b := e.browser()
	b.signIn("/")
	b.createCalendar()
	first := b.calendarPath()
	if resp, _ := e.fetch(first); resp.StatusCode != http.StatusOK {
		t.Fatalf("first address: %d", resp.StatusCode)
	}
	// The refresh rotated offline-1 into offline-2.

	// A new address replaces the old one at once and revokes the old offline token.
	b.createCalendar()
	second := b.calendarPath()
	if resp, _ := e.fetch(first); resp.StatusCode != http.StatusNotFound {
		t.Errorf("old address after a new one: %d", resp.StatusCode)
	}
	if resp, _ := e.fetch(second); resp.StatusCode != http.StatusOK {
		t.Errorf("new address: %d", resp.StatusCode)
	}
	if strings.Join(e.oidc.revoked, ",") != "offline-2" {
		t.Errorf("revoked %v", e.oidc.revoked)
	}

	// Stopping revokes the current offline token and removes the subscription.
	_, page := b.get("/calendar")
	resp, _ := b.post("/calendar", url.Values{"csrf": {csrfOf(t, page)}, "action": {"stop"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/calendar?done=stopped" {
		t.Fatalf("stop: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if strings.Join(e.oidc.revoked, ",") != "offline-2,offline-4" {
		t.Errorf("revoked %v", e.oidc.revoked)
	}
	if _, err := e.store.Subscription(context.Background(), "sub-1"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("subscription after stop: %v", err)
	}
	if resp, _ := e.fetch(second); resp.StatusCode != http.StatusNotFound {
		t.Errorf("address after stop: %d", resp.StatusCode)
	}
	if _, page := b.get("/calendar?done=stopped"); !strings.Contains(page, "Tilaus lopetettiin") || !strings.Contains(page, "Luo tilausosoitteeni") {
		t.Error("the page after stopping")
	}
	// Stopping again changes nothing.
	if resp, _ := b.post("/calendar", url.Values{"csrf": {csrfOf(t, page)}, "action": {"stop"}}); resp.Header.Get("Location") != "/calendar?done=stopped" {
		t.Errorf("second stop: %q", resp.Header.Get("Location"))
	}
	if len(e.oidc.revoked) != 2 {
		t.Errorf("revoked %v", e.oidc.revoked)
	}
}

func TestCalendarConcurrentFetches(t *testing.T) {
	e := newTestEnv(t)
	e.clock()
	b := e.browser()
	b.signIn("/")
	b.createCalendar()
	path := b.calendarPath()
	// Calendar apps that fetch at the same time refresh the offline token once: a second refresh with the old
	// token would be refused.
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() {
			resp, err := http.Get(e.ts.URL + path)
			if err == nil {
				codes[i] = resp.StatusCode
				resp.Body.Close()
			}
		})
	}
	wg.Wait()
	for _, c := range codes {
		if c != http.StatusOK {
			t.Errorf("codes %v", codes)
			break
		}
	}
	if len(e.oidc.refreshes) != 1 {
		t.Errorf("refreshed %d times", len(e.oidc.refreshes))
	}
}
