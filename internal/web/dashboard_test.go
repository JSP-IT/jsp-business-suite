package web

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/summary"
)

func csrfOf(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no CSRF field")
	}
	return m[1]
}

// tileOrder lists the module ids of the tiles on the dashboard, in order.
func tileOrder(body string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`<li class="tile m-([a-z]+)">`).FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

func TestFeed(t *testing.T) {
	e := newTestEnv(t)
	loc := time.Now().Location()
	today := time.Now()
	at := func(h, m int) time.Time { return time.Date(today.Year(), today.Month(), today.Day(), h, m, 0, 0, loc) }
	end := at(11, 0)
	e.feeds.byURL["http://contracts:8080"] = &feed.Feed{Contract: 1, Items: []feed.Item{
		{ID: "deadline:1", Kind: feed.Agenda, AllDay: true, Time: at(0, 0), Title: "Irtisanomisaika päättyy: Siivous", Tone: "warning",
			URL: "https://contracts.example.test/contracts/1"},
		{ID: "meeting:2", Kind: feed.Agenda, Time: at(10, 0), End: &end, Title: "<b>Palaveri</b>", Detail: "Neuvotteluhuone"},
		{ID: "done:3", Kind: feed.Activity, Time: at(0, 5), Title: "Sopimus lisätty", Tone: "good"},
	}}
	e.feeds.errs["https://documents.example.test"] = feed.ErrUnavailable
	b := e.browser()
	b.signIn("/")
	_, body := b.get("/")
	if !strings.Contains(body, `data-feed="/feed"`) || !strings.Contains(body, "Tänään") || !strings.Contains(body, `href="/today"`) {
		t.Fatalf("home has no feed section: %s", body)
	}
	resp, frag := b.get("/feed")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("feed: %d", resp.StatusCode)
	}
	for _, want := range []string{"<h3>Tänään</h3>", "Päivän aikataulu", "Tänään tapahtunut", "Irtisanomisaika päättyy: Siivous", "10.00", "11.00",
		"&lt;b&gt;Palaveri&lt;/b&gt;", "Neuvotteluhuone", `href="https://contracts.example.test/auth/oidc/login?next=%2Fcontracts%2F1&amp;lang=fi"`,
		"Näistä ei saatu tietoja juuri nyt: Document Expiry Tracker", "(vaatii huomiota)"} {
		if !strings.Contains(frag, want) {
			t.Errorf("feed lacks %q:\n%s", want, frag)
		}
	}
	if strings.Contains(frag, "<b>") {
		t.Error("feed text is not escaped")
	}
	// Only apps with a role are asked.
	if slices.Contains(e.feeds.calls, "https://quotes.example.test") {
		t.Error("an app without a role was asked")
	}
	if _, page := b.get("/today"); !strings.Contains(page, "Irtisanomisaika päättyy: Siivous") || !strings.Contains(page, "<h1>Tänään") {
		t.Errorf("today page: %s", page)
	}

	// An app without the endpoint is left out quietly; nothing at all says so.
	delete(e.feeds.byURL, "http://contracts:8080")
	delete(e.feeds.errs, "https://documents.example.test")
	b2 := e.browser()
	b2.signIn("/")
	if _, frag := b2.get("/feed"); !strings.Contains(frag, "Sovelluksissasi ei ole tälle päivälle mitään") || strings.Contains(frag, "ei saatu tietoja") {
		t.Errorf("empty feed: %s", frag)
	}
	if _, frag := e.browser().get("/feed"); !strings.Contains(frag, "Kirjaudu uudelleen") {
		t.Errorf("feed without a session: %s", frag)
	}
}

func TestCustomize(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	b.signIn("/")
	_, body := b.get("/")
	if got := tileOrder(body); !slices.Equal(got[:3], []string{"contracts", "documents", "calendar"}) {
		t.Fatalf("default order: %v", got)
	}
	resp, page := b.get("/customize")
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "Muokkaa etusivua") || strings.Contains(page, "Ylläpitäjälle") {
		t.Fatalf("customize page: %d", resp.StatusCode)
	}
	csrf := csrfOf(t, page)
	post := func(action, module string) *http.Response {
		resp, _ := b.post("/customize", url.Values{"csrf": {csrf}, "action": {action}, "module": {module}})
		return resp
	}
	if resp := post("down", "contracts"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/customize#row-contracts" {
		t.Fatalf("move: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	post("hide", "calendar")
	_, body = b.get("/")
	order := tileOrder(body)
	if !slices.Equal(order[:2], []string{"documents", "contracts"}) || slices.Contains(order, "calendar") {
		t.Fatalf("after moving and hiding: %v", order)
	}
	if !strings.Contains(body, "Piilotettuja ruutuja: 1.") {
		t.Error("no note about hidden tiles")
	}

	// Leaving an app out of the feed stops asking it.
	post("feed-off", "documents")
	e.feeds.calls = nil
	b.get("/feed")
	if slices.Contains(e.feeds.calls, "https://documents.example.test") || !slices.Contains(e.feeds.calls, "http://contracts:8080") {
		t.Errorf("feed asked %v", e.feeds.calls)
	}
	post("feed-off", "contracts")
	post("feed-off", "calendar")
	if _, body := b.get("/"); strings.Contains(body, `data-feed=`) {
		t.Error("the feed is shown with every app left out")
	}
	// A download has no feed.
	if resp := post("feed-on", "expenses"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("feed for a download: %d", resp.StatusCode)
	}
	// Apps the person cannot use, unknown actions and a wrong CSRF token are refused.
	if resp := post("hide", "quotes"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("hiding an app without a role: %d", resp.StatusCode)
	}
	if resp := post("explode", "contracts"); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown action: %d", resp.StatusCode)
	}
	if resp, _ := b.post("/customize", url.Values{"csrf": {"wrong"}, "action": {"hide"}, "module": {"contracts"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	// Only admins set the default.
	if resp := post("save-default", ""); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("save-default by a non-admin: %d", resp.StatusCode)
	}
	// Reset gives the default back.
	if resp := post("reset", ""); resp.Header.Get("Location") != "/customize?done=reset" {
		t.Errorf("reset: %q", resp.Header.Get("Location"))
	}
	_, body = b.get("/")
	if got := tileOrder(body); !slices.Equal(got[:3], []string{"contracts", "documents", "calendar"}) || !strings.Contains(body, `data-feed=`) {
		t.Errorf("after reset: %v", got)
	}
	if _, page := b.get("/customize?done=reset"); !strings.Contains(page, "Etusivusi käyttää taas oletusnäkymää.") {
		t.Error("no notice after reset")
	}
	// Signed out: the page asks to sign in.
	if resp, _ := e.browser().get("/customize"); resp.StatusCode != http.StatusSeeOther ||
		!strings.HasPrefix(resp.Header.Get("Location"), "/auth/login?next=") {
		t.Errorf("customize without a session: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// Since 0.8.0 Cashflow Planner runs in server mode: like the other server apps it is a tile only for people with a
// role in it, opens through single sign-on, and has numbers, Today items, example data and a calendar layer.
func TestCashflowPlannerIsAServerApp(t *testing.T) {
	e := newTestEnv(t)
	e.oidc.tokens.Roles = map[string][]string{"suite-portal": {"user"}}
	b := e.browser()
	b.signIn("/")
	_, body := b.get("/")
	if got := tileOrder(body); !slices.Equal(got, []string{"expenses", "csvtoolbox", "stock", "mileage"}) {
		t.Fatalf("tiles of a person without app roles: %v", got)
	}
	if resp, _ := b.get("/summary/cashflow"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("summary without a role: %d", resp.StatusCode)
	}

	e = newTestEnv(t)
	e.oidc.tokens.Roles["cashflow-planner"] = []string{"viewer"}
	e.sums.byURL["https://cashflow.example.test"] = &summary.Summary{Contract: 1, Items: []summary.Item{
		{ID: "balance_today", Label: "Kassa tänään (EUR)", Value: 35412, Tone: "neutral", URL: "https://cashflow.example.test/#/"},
	}}
	e.feeds.byURL["https://cashflow.example.test"] = &feed.Feed{Contract: 1}
	b = e.browser()
	b.signIn("/")
	_, body = b.get("/")
	for _, want := range []string{"Kassavirtasuunnittelu", `data-summary="/summary/cashflow"`,
		`href="https://cashflow.example.test/auth/oidc/login?next=%2F&amp;lang=fi"`} {
		if !strings.Contains(body, want) {
			t.Errorf("home lacks %q", want)
		}
	}
	if _, sum := b.get("/summary/cashflow"); !strings.Contains(sum, "Kassa tänään (EUR)") {
		t.Errorf("summary: %s", sum)
	}
	b.get("/feed")
	if !slices.Contains(e.feeds.calls, "https://cashflow.example.test") {
		t.Errorf("the feed did not ask Cashflow Planner: %v", e.feeds.calls)
	}
	_, page := b.get("/customize")
	resp, _ := b.post("/customize", url.Values{"csrf": {csrfOf(t, page)}, "action": {"feed-off"}, "module": {"cashflow"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("leaving Cashflow Planner out of Today: %d", resp.StatusCode)
	}

	// Example data and the calendar ask it like the other server apps.
	admin := newTestEnv(t)
	admin.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	admin.oidc.tokens.Roles["cashflow-planner"] = []string{"admin"}
	admin.demos.byURL["https://cashflow.example.test"] = &demo.Status{}
	ab := admin.browser()
	ab.signIn("/")
	if _, page := ab.get("/demo"); !strings.Contains(page, "Cashflow Planner") {
		t.Error("the example data page does not list Cashflow Planner")
	}
	if !slices.Contains(admin.demos.calls, "GET https://cashflow.example.test") {
		t.Errorf("example data did not ask Cashflow Planner: %v", admin.demos.calls)
	}
	if !slices.ContainsFunc(admin.srv.roleModules(admin.oidc.tokens), func(m config.Enabled) bool { return m.ID == "cashflow" }) {
		t.Error("Cashflow Planner is not among the apps the calendar asks")
	}
}

func TestDefaultLayout(t *testing.T) {
	e := newTestEnv(t)
	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	admin := e.browser()
	admin.signIn("/")
	_, page := admin.get("/customize")
	if !strings.Contains(page, "Ylläpitäjälle") || strings.Contains(page, "Poista oletusnäkymä") {
		t.Fatal("admin section")
	}
	csrf := csrfOf(t, page)
	post := func(action, module string) *http.Response {
		resp, _ := admin.post("/customize", url.Values{"csrf": {csrf}, "action": {action}, "module": {module}})
		return resp
	}
	post("hide", "stock")
	if resp := post("save-default", ""); resp.Header.Get("Location") != "/customize?done=default-saved" {
		t.Fatalf("save-default: %q", resp.Header.Get("Location"))
	}
	// Another person without a layout of their own gets the default.
	// A new map: the admin's session shares the old one.
	e.oidc.tokens.Subject = "sub-2"
	e.oidc.tokens.Roles = map[string][]string{"suite-portal": {"user"}, "contract-reminder": {"editor"}}
	other := e.browser()
	other.signIn("/")
	if _, body := other.get("/"); slices.Contains(tileOrder(body), "stock") {
		t.Error("the default layout does not apply to others")
	}
	// The admin removes the default.
	if resp := post("clear-default", ""); resp.Header.Get("Location") != "/customize?done=default-cleared" {
		t.Fatalf("clear-default: %q", resp.Header.Get("Location"))
	}
	if _, body := other.get("/"); !slices.Contains(tileOrder(body), "stock") {
		t.Error("the default layout still applies after removing it")
	}
}
