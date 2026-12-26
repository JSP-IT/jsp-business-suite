package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/notify"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// fakeNotices answers per base URL; an app without an answer has no notifications.
type fakeNotices struct {
	mu     sync.Mutex
	calls  []string
	tokens []string
	since  time.Time
	byURL  map[string]*notify.Answer
	errs   map[string]error
}

func (f *fakeNotices) Fetch(_ context.Context, baseURL, publicURL, token, lang string, since time.Time) (*notify.Answer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, baseURL)
	f.tokens = append(f.tokens, token)
	f.since = since
	if err := f.errs[baseURL]; err != nil {
		return nil, err
	}
	if a, ok := f.byURL[baseURL]; ok {
		return a, nil
	}
	return nil, notify.ErrNotSupported
}

func (f *fakeNotices) asked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := slices.Clone(f.calls)
	f.calls = nil
	return out
}

// notices gives the server fake apps for notifications. The cache is off, so that every request asks the apps.
func (e *testEnv) notices() *fakeNotices {
	f := &fakeNotices{byURL: map[string]*notify.Answer{}, errs: map[string]error{}}
	e.srv.notices = f
	e.srv.noticeCache = &ttlCache[noticeSet]{}
	return f
}

// contractNotices are Contract Reminder's notifications in the tests: two deadline reminders and a change.
func contractNotices(now time.Time) *notify.Answer {
	return &notify.Answer{Contract: 1, App: "contract-reminder",
		Kinds: []notify.Kind{{ID: "deadline_reminder", Label: "Määräaikamuistutus"}, {ID: "contract_changed", Label: "Sopimusta muutettiin"}},
		Items: []notify.Item{
			{ID: "reminder:1", Kind: "deadline_reminder", Severity: notify.Warning, Title: "Irtisanomisaika päättyy: <b>Siivous</b>",
				Detail: "Example Oy", Time: now.Add(-time.Hour), URL: "https://contracts.example.test/contracts/1"},
			{ID: "reminder:2", Kind: "deadline_reminder", Severity: notify.Info, Title: "Sopimus uusittava", Time: now.Add(-2 * time.Hour)},
			{ID: "changed:3", Kind: "contract_changed", Severity: notify.Info, Title: "Pekka muutti sopimusta", Time: now.Add(-3 * time.Hour)},
		}}
}

// unread reads the bell's number.
func (b *browser) unread() (int, string) {
	b.e.t.Helper()
	resp, body := b.get("/notifications/count")
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		b.e.t.Fatalf("count: %d %s", resp.StatusCode, body)
	}
	var v struct {
		Unread int    `json:"unread"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		b.e.t.Fatal(err)
	}
	return v.Unread, v.Text
}

func TestNotificationsPanel(t *testing.T) {
	e := newTestEnv(t)
	n := e.notices()
	now := time.Now().UTC().Truncate(time.Second)
	n.byURL["http://contracts:8080"] = contractNotices(now)
	n.errs["https://documents.example.test"] = notify.ErrUnavailable

	// Signed out: the page asks to sign in and the count is refused.
	if resp, _ := e.browser().get("/notifications"); resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/auth/login") {
		t.Errorf("signed out page: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, body := e.browser().get("/notifications/count"); resp.StatusCode != http.StatusUnauthorized || !strings.Contains(body, `"error":"unauthorized"`) {
		t.Errorf("signed out count: %d %s", resp.StatusCode, body)
	}

	b := e.browser()
	b.signIn("/")
	_, home := b.get("/")
	for _, want := range []string{`<a class="bell" href="/notifications">`, `data-bell-count="/notifications/count" hidden`, `aria-live="polite" data-bell-status`,
		`<span class="visually-hidden">Ilmoitukset</span>`} {
		if !strings.Contains(home, want) {
			t.Errorf("home lacks %q", want)
		}
	}
	if got, text := b.unread(); got != 3 || text != "3 lukematonta" {
		t.Errorf("unread %d %q", got, text)
	}
	// Only the apps with a role are asked, with the person's own token, for the last 30 days.
	asked := n.asked()
	if slices.Contains(asked, "https://quotes.example.test") || !slices.Contains(asked, "http://contracts:8080") || n.tokens[0] != "at" ||
		time.Since(n.since) < 29*24*time.Hour {
		t.Errorf("asked %v with %v since %v", asked, n.tokens, n.since)
	}

	resp, page := b.get("/notifications")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("panel: %d", resp.StatusCode)
	}
	for _, want := range []string{"<h1>Ilmoitukset</h1>", "Irtisanomisaika päättyy: &lt;b&gt;Siivous&lt;/b&gt;", "Example Oy", "Tärkeä", "Uusi",
		`href="/notifications/open?app=contracts&amp;id=reminder%3A1"`, "Contract Reminder", "3 lukematonta", "Merkitse kaikki luetuiksi",
		"Ei juuri nyt tavoitettavissa: Document Expiry Tracker.", `aria-label="Merkitse luetuksi: Sopimus uusittava"`, `aria-current="page"`} {
		if !strings.Contains(page, want) {
			t.Errorf("panel lacks %q", want)
		}
	}
	if strings.Contains(page, "<b>Siivous") {
		t.Error("the title is not escaped")
	}
	// Without a link, a notification is plain text.
	if strings.Contains(page, `id=reminder%3A2"`) {
		t.Error("a notification without a link has one")
	}
	csrf := csrfOf(t, page)

	// Opening marks it read and goes to the app through its single sign-on.
	resp, _ = b.get("/notifications/open?app=contracts&id=reminder:1")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "https://contracts.example.test/auth/oidc/login?next=%2Fcontracts%2F1&lang=fi" {
		t.Errorf("open: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if got, _ := b.unread(); got != 2 {
		t.Errorf("after opening: %d unread", got)
	}
	// An unknown notification or one without a link opens the panel.
	for _, q := range []string{"app=contracts&id=nope", "app=contracts&id=reminder:2", "app=quotes&id=reminder:1"} {
		if resp, _ := b.get("/notifications/open?" + q); resp.Header.Get("Location") != "/notifications" {
			t.Errorf("open %s: %q", q, resp.Header.Get("Location"))
		}
	}

	post := func(action, id string) *http.Response {
		resp, _ := b.post("/notifications", url.Values{"csrf": {csrf}, "action": {action}, "app": {"contracts"}, "id": {id}})
		return resp
	}
	if resp := post("dismiss", "reminder:2"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/notifications" {
		t.Errorf("dismiss: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, page := b.get("/notifications"); strings.Contains(page, "Sopimus uusittava") {
		t.Error("a dismissed notification is shown")
	}
	if got, _ := b.unread(); got != 1 {
		t.Errorf("after dismissing: %d unread", got)
	}
	post("read", "changed:3")
	if got, text := b.unread(); got != 0 || text != "Ei lukemattomia ilmoituksia" {
		t.Errorf("after reading: %d %q", got, text)
	}
	if _, page := b.get("/notifications"); !strings.Contains(page, "Pekka muutti sopimusta") || strings.Contains(page, "Merkitse kaikki luetuiksi") {
		t.Error("a read notification is not shown, or read-all is offered with nothing unread")
	}

	// A later time makes a notification new again, also a dismissed one.
	n.byURL["http://contracts:8080"].Items[1].Time = now.Add(-time.Minute)
	if got, _ := b.unread(); got != 1 {
		t.Errorf("after a change in the app: %d unread", got)
	}
	if resp := post("read-all", ""); resp.Header.Get("Location") != "/notifications?done=read-all" {
		t.Errorf("read all: %q", resp.Header.Get("Location"))
	}
	if got, _ := b.unread(); got != 0 {
		t.Errorf("after reading all: %d unread", got)
	}
	if _, page := b.get("/notifications?done=read-all"); !strings.Contains(page, "Kaikki ilmoitukset merkittiin luetuiksi.") {
		t.Error("no notice after reading all")
	}

	// Marks are the person's own.
	e.oidc.tokens.Subject, e.oidc.tokens.Email = "sub-2", "pekka@example.com"
	b2 := e.browser()
	b2.signIn("/")
	if got, _ := b2.unread(); got != 3 {
		t.Errorf("another person: %d unread", got)
	}

	// Wrong CSRF and unknown actions are refused.
	if resp, _ := b.post("/notifications", url.Values{"csrf": {"wrong"}, "action": {"read-all"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	if resp := post("explode", "reminder:1"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown action: %d", resp.StatusCode)
	}

	// No app offers notifications: the panel says so.
	delete(n.byURL, "http://contracts:8080")
	delete(n.errs, "https://documents.example.test")
	if _, page := b.get("/notifications"); !strings.Contains(page, "Ei ilmoituksia.") || strings.Contains(page, "tavoitettavissa") {
		t.Errorf("empty panel: %s", page)
	}
}

func TestNotificationCache(t *testing.T) {
	e := newTestEnv(t)
	n := e.notices()
	e.srv.noticeCache = &ttlCache[noticeSet]{ttl: time.Minute}
	n.byURL["http://contracts:8080"] = contractNotices(time.Now())
	b := e.browser()
	b.signIn("/")
	// Before the apps have been asked, the page has no number; the script loads it.
	if _, home := b.get("/"); !strings.Contains(home, `data-bell-count="/notifications/count" hidden><span data-n></span>`) {
		t.Error("the bell has a number before the apps were asked")
	}
	b.unread()
	n.asked()
	// Then the pages show it at once, without asking the apps again.
	if _, home := b.get("/"); !strings.Contains(home, `data-bell-count="/notifications/count"><span data-n>3</span>`) {
		t.Error("the bell has no number from the cache")
	}
	b.unread()
	if asked := n.asked(); len(asked) != 0 {
		t.Errorf("the apps were asked again: %v", asked)
	}
	// An app that did not answer is asked again next time.
	n.errs["https://documents.example.test"] = notify.ErrUnavailable
	e.srv.noticeCache.forget("")
	b.unread()
	n.asked()
	b.unread()
	if asked := n.asked(); len(asked) == 0 {
		t.Error("an answer with a missing app was kept")
	}
}

func TestNotificationSettings(t *testing.T) {
	e := newTestEnv(t)
	n := e.notices()
	n.byURL["http://contracts:8080"] = contractNotices(time.Now())
	n.errs["https://documents.example.test"] = notify.ErrUnavailable
	// An earlier choice for an app that cannot be shown now is kept.
	e.store.SaveNotificationPrefs(t.Context(), "sub-1", "maija@example.com", []byte(`{"kindsOff":{"documents":["document_expired"]}}`))
	b := e.browser()
	b.signIn("/")
	resp, page := b.get("/notifications/settings")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("settings: %d", resp.StatusCode)
	}
	for _, want := range []string{"<h1>Ilmoitusasetukset</h1>", `name="app" value="contracts" checked`, "Ilmoitukset sovelluksesta Contract Reminder",
		`name="kind" value="contracts:deadline_reminder" checked`, "Määräaikamuistutus", "Sopimusta muutettiin",
		`name="shown" value="contracts:contract_changed"`, "Tämä sovelluksen versio ei tarjoa ilmoituksia.", "Aiemmat valintasi säilyvät."} {
		if !strings.Contains(page, want) {
			t.Errorf("settings lack %q", want)
		}
	}
	if strings.Contains(page, `value="quotes"`) {
		t.Error("an app without a role is offered")
	}
	csrf := csrfOf(t, page)
	save := func(form url.Values) {
		t.Helper()
		form.Set("csrf", csrf)
		if resp, _ := b.post("/notifications/settings", form); resp.StatusCode != http.StatusSeeOther ||
			resp.Header.Get("Location") != "/notifications/settings?done=saved" {
			t.Fatalf("save: %d %q", resp.StatusCode, resp.Header.Get("Location"))
		}
	}
	// The change of contracts off.
	save(url.Values{"app": {"contracts", "documents", "calendar"}, "kind": {"contracts:deadline_reminder"},
		"shown": {"contracts:deadline_reminder", "contracts:contract_changed"}})
	stored, _ := e.store.NotificationPrefs(t.Context(), "sub-1")
	if string(stored) != `{"kindsOff":{"contracts":["contract_changed"],"documents":["document_expired"]}}` {
		t.Errorf("stored %s", stored)
	}
	if got, _ := b.unread(); got != 2 {
		t.Errorf("with a kind off: %d unread", got)
	}
	if _, page := b.get("/notifications"); strings.Contains(page, "Pekka muutti sopimusta") {
		t.Error("a kind that is off is shown")
	}
	if _, page := b.get("/notifications/settings?done=saved"); !strings.Contains(page, "Ilmoitusasetuksesi tallennettiin.") ||
		strings.Contains(page, `value="contracts:contract_changed" checked`) {
		t.Error("saved settings page")
	}
	// The whole app off: it is not asked any more.
	save(url.Values{"app": {"documents", "calendar"}, "kind": {"contracts:deadline_reminder", "contracts:contract_changed"},
		"shown": {"contracts:deadline_reminder", "contracts:contract_changed"}})
	n.asked()
	if got, _ := b.unread(); got != 0 || slices.Contains(n.asked(), "http://contracts:8080") {
		t.Errorf("with the app off: %d unread", got)
	}
	stored, _ = e.store.NotificationPrefs(t.Context(), "sub-1")
	if string(stored) != `{"appsOff":["contracts"],"kindsOff":{"documents":["document_expired"]}}` {
		t.Errorf("stored %s", stored)
	}
	// Forged values are ignored.
	save(url.Values{"app": {"contracts", "documents", "calendar"}, "shown": {"quotes:x", "nope", "contracts:BAD KIND"}})
	stored, _ = e.store.NotificationPrefs(t.Context(), "sub-1")
	if string(stored) != `{"kindsOff":{"documents":["document_expired"]}}` {
		t.Errorf("stored after forged values %s", stored)
	}
	if resp, _ := b.post("/notifications/settings", url.Values{"csrf": {"wrong"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
}

func TestSuiteBar(t *testing.T) {
	e := newTestEnv(t)
	n := e.notices()
	n.byURL["http://contracts:8080"] = contractNotices(time.Now())
	now := time.Now()
	id, err := e.store.SaveMessage(t.Context(), store.Message{Severity: "warning", TextFI: "Huoltokatko tänään", TextEN: "Service break today",
		Link: "https://status.example.com/", Starts: now.Add(-time.Hour), Ends: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	bar := func(method, path, token, origin string) (*http.Response, string) {
		req, _ := http.NewRequest(method, e.ts.URL+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		req.Header.Set("Accept-Language", "en")
		return e.browser().do(req)
	}

	// Without a token, or with a token the sign-in service does not accept.
	resp, body := bar(http.MethodGet, "/api/suite-bar", "", "")
	if resp.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer") ||
		!strings.Contains(body, `"error":"unauthorized"`) {
		t.Errorf("no token: %d %q %s", resp.StatusCode, resp.Header.Get("WWW-Authenticate"), body)
	}
	resp, body = bar(http.MethodGet, "/api/suite-bar", "forged", "")
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(resp.Header.Get("WWW-Authenticate"), `error="invalid_token"`) ||
		!strings.Contains(body, "access token") {
		t.Errorf("forged token: %d %s", resp.StatusCode, body)
	}

	// An app of the suite: the answer, with CORS for its address.
	resp, body = bar(http.MethodGet, "/api/suite-bar", barToken, "https://contracts.example.test")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Access-Control-Allow-Origin") != "https://contracts.example.test" ||
		resp.Header.Get("Access-Control-Allow-Credentials") != "" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("suite bar: %d %v", resp.StatusCode, resp.Header)
	}
	var v struct {
		Contract   int    `json:"contract"`
		Unread     int    `json:"unread"`
		UnreadText string `json:"unreadText"`
		Complete   bool   `json:"complete"`
		PanelURL   string `json:"panelUrl"`
		Messages   []struct {
			ID       int64   `json:"id"`
			Severity string  `json:"severity"`
			Text     string  `json:"text"`
			Link     *string `json:"link"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	if v.Contract != 1 || v.Unread != 3 || v.UnreadText != "3 unread" || !v.Complete || v.PanelURL != "http://suite.example.test/notifications" ||
		len(v.Messages) != 1 || v.Messages[0].ID != id || v.Messages[0].Severity != "warning" || v.Messages[0].Text != "Service break today" ||
		v.Messages[0].Link == nil || *v.Messages[0].Link != "https://status.example.com/" {
		t.Errorf("answer %s", body)
	}
	// The apps are asked with the token the app sent.
	if !slices.Contains(n.tokens, barToken) {
		t.Errorf("apps asked with %v", n.tokens)
	}

	// Another site gets no CORS headers, so a browser does not give it the answer.
	resp, _ = bar(http.MethodGet, "/api/suite-bar", barToken, "https://evil.example.com")
	if resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("CORS for another site")
	}
	// The preflight.
	resp, _ = bar(http.MethodOptions, "/api/suite-bar", "", "https://documents.example.test")
	if resp.StatusCode != http.StatusNoContent || resp.Header.Get("Access-Control-Allow-Origin") != "https://documents.example.test" ||
		!strings.Contains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Errorf("preflight: %d %v", resp.StatusCode, resp.Header)
	}
	resp, _ = bar(http.MethodOptions, "/api/suite-bar", "", "https://evil.example.com")
	if resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("preflight for another site")
	}

	// Dismissing in an app's bar hides the message also on the dashboard.
	if resp, _ := bar(http.MethodPost, "/api/suite-bar/messages/999/dismiss", barToken, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown message: %d", resp.StatusCode)
	}
	if resp, _ := bar(http.MethodPost, "/api/suite-bar/messages/1/dismiss", "", ""); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("dismiss without a token: %d", resp.StatusCode)
	}
	if resp, _ := bar(http.MethodPost, "/api/suite-bar/messages/"+strconv.FormatInt(id, 10)+"/dismiss", barToken, "https://contracts.example.test"); resp.StatusCode != http.StatusNoContent ||
		resp.Header.Get("Access-Control-Allow-Origin") != "https://contracts.example.test" {
		t.Errorf("dismiss: %d", resp.StatusCode)
	}
	if _, body := bar(http.MethodGet, "/api/suite-bar", barToken, ""); !strings.Contains(body, `"messages":[]`) {
		t.Errorf("after dismissing: %s", body)
	}
	b := e.browser()
	b.signIn("/")
	if _, home := b.get("/"); strings.Contains(home, "Huoltokatko tänään") {
		t.Error("a message dismissed in an app is shown on the dashboard")
	}

	// Without a role in the dashboard; with the sign-in service down.
	e.oidc.tokens.Roles = map[string][]string{"contract-reminder": {"editor"}}
	if resp, body := bar(http.MethodGet, "/api/suite-bar", barToken, ""); resp.StatusCode != http.StatusForbidden || !strings.Contains(body, `"error":"forbidden"`) {
		t.Errorf("no role: %d %s", resp.StatusCode, body)
	}
	e.oidc.down = true
	if resp, _ := bar(http.MethodGet, "/api/suite-bar", barToken, ""); resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("sign-in service down: %d", resp.StatusCode)
	}
}
