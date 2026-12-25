package web

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// allTiles are the tiles of the test person when every app is on: the server apps they have a role in and the
// downloads. They have no role in Cashflow Planner, which is installed too.
var allTiles = []string{"contracts", "documents", "calendar", "expenses", "csvtoolbox", "stock", "mileage"}

func adminRoles() map[string][]string {
	return map[string][]string{"suite-portal": {"admin"}, "contract-reminder": {"editor"}, "document-expiry-tracker": {"viewer"},
		"business-calendar": {"viewer"}}
}

func (b *browser) put(path, csrf string, form url.Values) *http.Response {
	req, _ := http.NewRequest(http.MethodPut, b.e.ts.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, _ := b.do(req)
	return resp
}

func (e *testEnv) storedAppSet() string {
	e.t.Helper()
	v, err := e.store.Setting(e.t.Context(), appSetKey)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(v)
}

// The first administrator who opens the dashboard chooses the app set once; Skip keeps every app. Nobody else is
// asked, and nothing changes for them while no set is chosen.
func TestFirstRunStep(t *testing.T) {
	e := newTestEnv(t)
	user := e.browser()
	user.signIn("/")
	resp, body := user.get("/")
	if resp.StatusCode != http.StatusOK || !slices.Equal(tileOrder(body), allTiles) || strings.Contains(body, "Sovellusvalikoima:") {
		t.Fatalf("a person without a chosen set: %d %v", resp.StatusCode, tileOrder(body))
	}
	if resp, _ := user.get("/setup"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" {
		t.Errorf("the step for a non-admin: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	e.oidc.tokens.Subject, e.oidc.tokens.Roles = "sub-admin", adminRoles()
	admin := e.browser()
	admin.signIn("/")
	if resp, _ := admin.get("/"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/setup" {
		t.Fatalf("the administrator's first visit: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, page := admin.get("/setup")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("setup: %d", resp.StatusCode)
	}
	for _, want := range []string{"<h1>Mitä yrityksesi tekee?</h1>", `<fieldset class="appset">`, "<legend>Toimiala</legend>",
		`<input type="radio" name="set" value="all" id="set-all" aria-describedby="set-all-desc" checked>`,
		`<label for="set-retail">Kauppa ja myymälät</label>`, `id="set-retail-desc"`, "Kaupat, myymälät ja kioskit.",
		// The apps of each set in this installation, in the suite's order.
		"Sovellukset: Contract Reminder, Business Calendar, Cashflow Planner, Expense Calculator, CSV Excel Toolbox, Stock Counter.",
		`name="action" value="skip"`, "Käytä tätä valikoimaa"} {
		if !strings.Contains(page, want) {
			t.Errorf("setup lacks %q", want)
		}
	}
	if n := strings.Count(page, `type="radio" name="set"`); n != len(modules.Sets) {
		t.Errorf("%d choices", n)
	}
	if _, en := admin.get("/setup", "Accept-Language", "en"); !strings.Contains(en, "What does your business do?") {
		t.Error("no English step")
	}

	// Skip stores every app, even with a set checked, and the step is not shown again.
	csrf := csrfOf(t, page)
	resp, _ = admin.post("/settings/app-set", url.Values{"csrf": {csrf}, "from": {"setup"}, "set": {"retail"}, "action": {"skip"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/" || e.storedAppSet() != "all" {
		t.Fatalf("skip: %d %q %q", resp.StatusCode, resp.Header.Get("Location"), e.storedAppSet())
	}
	resp, body = admin.get("/")
	if resp.StatusCode != http.StatusOK || !slices.Equal(tileOrder(body), allTiles) {
		t.Fatalf("after skip: %d %v", resp.StatusCode, tileOrder(body))
	}
	// It can still be opened, with the current choice.
	if _, page := admin.get("/setup"); !strings.Contains(page, `value="all" id="set-all" aria-describedby="set-all-desc" checked`) {
		t.Error("setup after skip")
	}
	// Choosing a set on the step goes to the dashboard.
	resp, _ = admin.post("/settings/app-set", url.Values{"csrf": {csrf}, "from": {"setup"}, "set": {"events"}})
	if resp.Header.Get("Location") != "/" || e.storedAppSet() != "events" {
		t.Errorf("choose: %q %q", resp.Header.Get("Location"), e.storedAppSet())
	}
}

func TestAppSetSetting(t *testing.T) {
	e := newTestEnv(t)
	user := e.browser()
	user.signIn("/")
	_, page := user.get("/customize")
	userCSRF := csrfOf(t, page)
	// Everyone sees the set in use; only administrators choose it.
	if !strings.Contains(page, "Käytössä: <strong>Kaikki sovellukset</strong>") || !strings.Contains(page, "Ylläpitäjä valitsee sovellusvalikoiman.") ||
		strings.Contains(page, `action="/settings/app-set"`) {
		t.Error("customize page of a non-admin")
	}
	if resp, body := user.post("/settings/app-set", url.Values{"csrf": {userCSRF}, "set": {"retail"}}); resp.StatusCode != http.StatusForbidden ||
		!strings.Contains(body, "Vain ylläpitäjä voi valita sovellusvalikoiman.") {
		t.Errorf("non-admin: %d", resp.StatusCode)
	}
	if resp := user.put("/settings/app-set", userCSRF, url.Values{"set": {"retail"}}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-admin PUT: %d", resp.StatusCode)
	}

	e.oidc.tokens.Subject, e.oidc.tokens.Roles = "sub-admin", adminRoles()
	admin := e.browser()
	admin.signIn("/")
	_, page = admin.get("/customize")
	csrf := csrfOf(t, page)
	for _, want := range []string{`<h2 id="appset-title">Sovellusvalikoima</h2>`, `action="/settings/app-set"`, `name="from" value="customize"`,
		"<legend>Toimiala</legend>", "Tallenna sovellusvalikoima"} {
		if !strings.Contains(page, want) {
			t.Errorf("admin's customize page lacks %q", want)
		}
	}
	for name, form := range map[string]url.Values{
		"wrong CSRF":  {"csrf": {"wrong"}, "set": {"retail"}},
		"no CSRF":     {"set": {"retail"}},
		"unknown set": {"csrf": {csrf}, "set": {"farming"}},
		"no set":      {"csrf": {csrf}},
	} {
		if resp, _ := admin.post("/settings/app-set", form); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: %d", name, resp.StatusCode)
		}
	}
	if resp := admin.put("/settings/app-set", "", url.Values{"set": {"retail"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("PUT without CSRF: %d", resp.StatusCode)
	}
	if got := e.storedAppSet(); got != "<not found>" {
		t.Fatalf("a refused request stored %q", got)
	}
	if resp := admin.put("/settings/app-set", csrf, url.Values{"set": {"retail"}}); resp.StatusCode != http.StatusNoContent || e.storedAppSet() != "retail" {
		t.Errorf("PUT: %d %q", resp.StatusCode, e.storedAppSet())
	}
	resp, _ := admin.post("/settings/app-set", url.Values{"csrf": {csrf}, "set": {"care"}, "from": {"customize"}})
	if resp.Header.Get("Location") != "/customize?done=set-saved" || e.storedAppSet() != "care" {
		t.Errorf("from customize: %q %q", resp.Header.Get("Location"), e.storedAppSet())
	}
	if _, page := admin.get("/customize?done=set-saved"); !strings.Contains(page, "Sovellusvalikoima tallennettiin.") ||
		!strings.Contains(page, `value="care" id="set-care" aria-describedby="set-care-desc" checked`) {
		t.Error("customize after saving")
	}
	// Only an administrator can open the step.
	if resp, _ := e.browser().get("/setup"); resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/auth/login") {
		t.Errorf("setup signed out: %d", resp.StatusCode)
	}
	// An unknown stored set (one removed from the suite later) shows every app.
	e.chooseAppSet("removed-set")
	if _, body := user.get("/"); !slices.Equal(tileOrder(body), allTiles) {
		t.Errorf("unknown set: %v", tileOrder(body))
	}
}

// The set decides which tiles, Today items and calendar sources are on by default; each person's own changes win
// and survive a change of the set; apps outside it keep working.
func TestAppSetDecidesDefaults(t *testing.T) {
	e := newTestEnv(t)
	// Events, media and rental: Document Expiry Tracker, CSV Excel Toolbox and Stock Counter are outside it.
	e.chooseAppSet("events")
	b := e.browser()
	b.signIn("/")
	_, body := b.get("/")
	if got := tileOrder(body); !slices.Equal(got, []string{"contracts", "calendar", "expenses", "mileage"}) {
		t.Fatalf("tiles of the set: %v", got)
	}
	if !strings.Contains(body, "Sovellusvalikoima: Tapahtumat, media ja vuokraus. Muita sovelluksia saatavilla: 3.") {
		t.Error("no note about the apps outside the set")
	}
	e.feeds.calls = nil
	b.get("/feed")
	if slices.Contains(e.feeds.calls, "https://documents.example.test") || !slices.Contains(e.feeds.calls, "http://contracts:8080") {
		t.Errorf("Today asked %v", e.feeds.calls)
	}
	if got := sourceIDs(e.srv.calendarSources(t.Context(), e.oidc.tokens)); !slices.Equal(got, []string{"contracts", "calendar"}) {
		t.Errorf("calendar sources %v", got)
	}
	// Direct links still work: the app's numbers answer.
	if resp, _ := b.get("/summary/documents"); resp.StatusCode != http.StatusOK {
		t.Errorf("summary of an app outside the set: %d", resp.StatusCode)
	}

	// The layout editor lists every app; those outside the set are marked and can be turned on.
	_, page := b.get("/customize")
	if !strings.Contains(page, "Käytössä: <strong>Tapahtumat, media ja vuokraus</strong>") ||
		strings.Count(page, `<span class="badge">Ei valikoimassa</span>`) != 3 {
		t.Errorf("customize page: %s", page)
	}
	csrf := csrfOf(t, page)
	post := func(action, module string) {
		t.Helper()
		if resp, _ := b.post("/customize", url.Values{"csrf": {csrf}, "action": {action}, "module": {module}}); resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("%s %s: %d", action, module, resp.StatusCode)
		}
	}
	post("show", "documents")
	post("hide", "contracts")
	_, body = b.get("/")
	if got := tileOrder(body); !slices.Equal(got, []string{"documents", "calendar", "expenses", "mileage"}) {
		t.Fatalf("after own changes: %v", got)
	}
	e.feeds.calls = nil
	b.get("/feed")
	if !slices.Contains(e.feeds.calls, "https://documents.example.test") {
		t.Errorf("Today of an app turned on: %v", e.feeds.calls)
	}
	if got := sourceIDs(e.srv.calendarSources(t.Context(), e.oidc.tokens)); !slices.Equal(got, []string{"contracts", "documents", "calendar"}) {
		t.Errorf("calendar sources after turning one on %v", got)
	}

	// Another set (Retail and shops: documents and mileage are outside it, Stock Counter and CSV Excel Toolbox inside): the
	// person's own choices stay.
	e.chooseAppSet("retail")
	_, body = b.get("/")
	if got := tileOrder(body); !slices.Equal(got, []string{"documents", "calendar", "expenses", "csvtoolbox", "stock"}) {
		t.Errorf("after a change of the set: %v", got)
	}
	// Every app: everything the person did not hide.
	e.chooseAppSet("all")
	_, body = b.get("/")
	if got := tileOrder(body); !slices.Equal(got, []string{"documents", "calendar", "expenses", "csvtoolbox", "stock", "mileage"}) ||
		strings.Contains(body, "Sovellusvalikoima:") {
		t.Errorf("every app: %v", got)
	}
}

// Example data goes to every app, also to those outside the set: they keep running.
func TestAppSetAndExampleData(t *testing.T) {
	e := newTestEnv(t)
	e.oidc.tokens.Roles = adminRoles()
	e.chooseAppSet("events")
	e.demos.byURL["https://documents.example.test"] = &demo.Status{}
	b := e.browser()
	b.signIn("/")
	_, page := b.get("/demo")
	if !strings.Contains(page, "Document Expiry Tracker") {
		t.Error("the example data page leaves out an app outside the set")
	}
	b.post("/demo", url.Values{"csrf": {csrfOf(t, page)}, "action": {"add"}})
	if !slices.Contains(e.demos.calls, demo.Add+" https://documents.example.test") {
		t.Errorf("example data calls %v", e.demos.calls)
	}
}

func sourceIDs(ms []config.Enabled) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	return out
}
