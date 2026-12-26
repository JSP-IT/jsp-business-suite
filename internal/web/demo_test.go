package web

import (
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/notify"
)

func TestDemoPage(t *testing.T) {
	e := newTestEnv(t)
	e.demos.byURL["http://contracts:8080"] = &demo.Status{}
	e.demos.errs["https://calendar.example.test"] = errors.New("connection refused")

	// Only suite administrators may open the page.
	b := e.browser()
	b.signIn("/")
	if resp, body := b.get("/demo"); resp.StatusCode != http.StatusForbidden || !strings.Contains(body, "Vain suiten ylläpitäjät") {
		t.Fatalf("non-admin: %d", resp.StatusCode)
	}
	if _, body := b.get("/"); strings.Contains(body, `href="/demo"`) {
		t.Error("non-admin sees the example data link")
	}
	if len(e.demos.calls) != 0 {
		t.Fatalf("apps asked for a non-admin: %v", e.demos.calls)
	}

	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	e.chooseAppSet("all")
	b = e.browser()
	b.signIn("/")
	if _, body := b.get("/"); !strings.Contains(body, `href="/demo"`) {
		t.Error("admin has no example data link")
	}
	resp, page := b.get("/demo")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page: %d", resp.StatusCode)
	}
	for _, want := range []string{"Ei esimerkkiaineistoa", "Tämä sovellusversio ei tue esimerkkiaineistoa.", "Ei tavoitettavissa juuri nyt.", `value="add"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, `value="remove"`) {
		t.Error("remove offered without example data")
	}
	// Only the apps the person has a role in are asked, with the suite's time zone.
	if want := []string{"GET http://contracts:8080", "GET https://documents.example.test", "GET https://calendar.example.test"}; !sameSet(e.demos.calls, want) {
		t.Errorf("calls %v", e.demos.calls)
	}
	if e.demos.tz != "UTC" {
		t.Errorf("time zone %q", e.demos.tz)
	}
	csrf := csrfOf(t, page)

	if resp, _ := b.post("/demo", url.Values{"csrf": {"wrong"}, "action": {"add"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	if resp, _ := b.post("/demo", url.Values{"csrf": {csrf}, "action": {"explode"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown action: %d", resp.StatusCode)
	}

	// Adding asks first and reaches only the apps that have example data; the unreachable one is reported, the
	// unsupported one is not.
	e.demos.calls = nil
	resp, _ = b.post("/demo", url.Values{"csrf": {csrf}, "action": {"add"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/demo?done=added&failed=calendar" {
		t.Fatalf("add: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if want := []string{"GET http://contracts:8080", "GET https://documents.example.test", "GET https://calendar.example.test", "POST http://contracts:8080"}; !sameSet(e.demos.calls, want) {
		t.Errorf("add calls %v", e.demos.calls)
	}
	_, page = b.get(resp.Header.Get("Location"))
	for _, want := range []string{"Esimerkkiaineisto lisättiin.", "Näissä sovelluksissa toiminto ei onnistunut: Business Calendar", "Esimerkkiaineistoa: 12 tietuetta", `value="remove"`} {
		if !strings.Contains(page, want) {
			t.Errorf("after adding, page lacks %q", want)
		}
	}

	// Removing.
	delete(e.demos.errs, "https://calendar.example.test")
	resp, _ = b.post("/demo", url.Values{"csrf": {csrf}, "action": {"remove"}})
	if resp.Header.Get("Location") != "/demo?done=removed" {
		t.Fatalf("remove: %q", resp.Header.Get("Location"))
	}
	if !slices.Contains(e.demos.calls, "DELETE http://contracts:8080") {
		t.Errorf("remove calls %v", e.demos.calls)
	}
	if _, page = b.get("/demo?done=removed"); !strings.Contains(page, "Esimerkkiaineisto poistettiin.") || strings.Contains(page, `value="remove"`) {
		t.Error("page after removing")
	}

	// An app that refuses is reported.
	e.demos.errs["http://contracts:8080"] = demo.ErrForbidden
	if _, page = b.get("/demo"); !strings.Contains(page, "Et ole tämän sovelluksen ylläpitäjä.") {
		t.Error("forbidden app not shown")
	}
}

// Adding or removing the example data drops the kept notifications and calendars, not only the numbers and the day.
func TestDemoForgetsNoticesAndCalendars(t *testing.T) {
	e := newTestEnv(t)
	e.demos.byURL["http://contracts:8080"] = &demo.Status{}
	n := e.notices()
	e.srv.noticeCache = &ttlCache[noticeSet]{ttl: time.Minute}
	now := time.Now()
	n.byURL["http://contracts:8080"] = contractNotices(now)
	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	e.chooseAppSet("all")
	b := e.browser()
	b.signIn("/")
	if unread, _ := b.unread(); unread != 3 {
		t.Fatalf("unread before: %d", unread)
	}
	e.srv.calendars.put("sub-1", []byte("hash"), []byte("old calendar"), now, time.Hour)

	// The example data changes: the app now has one notification.
	n.byURL["http://contracts:8080"] = &notify.Answer{Contract: 1, App: "contract-reminder",
		Items: []notify.Item{{ID: "reminder:9", Kind: "deadline_reminder", Severity: notify.Info, Title: "Uusi", Time: now}}}
	for _, action := range []string{"add", "remove"} {
		_, page := b.get("/demo")
		if resp, _ := b.post("/demo", url.Values{"csrf": {csrfOf(t, page)}, "action": {action}}); resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("%s: %d", action, resp.StatusCode)
		}
		n.asked()
		if unread, _ := b.unread(); unread != 1 {
			t.Errorf("after %s, unread %d: the old notifications were kept", action, unread)
		}
		if asked := n.asked(); !slices.Contains(asked, "http://contracts:8080") {
			t.Errorf("after %s, the app was not asked: %v", action, asked)
		}
		if _, ok := e.srv.calendars.get("sub-1", []byte("hash"), now); ok {
			t.Errorf("after %s, the built calendar was kept", action)
		}
		// Kept again for the next round.
		n.byURL["http://contracts:8080"] = contractNotices(now)
		b.unread()
		n.byURL["http://contracts:8080"].Items = n.byURL["http://contracts:8080"].Items[:1]
		e.srv.calendars.put("sub-1", []byte("hash"), []byte("old calendar"), now, time.Hour)
	}
}

// After adding, every app is told the addresses of the others' example records.
func TestDemoLinksTheRecords(t *testing.T) {
	e := newTestEnv(t)
	e.demos.byURL["http://contracts:8080"] = &demo.Status{}
	e.demos.byURL["https://documents.example.test"] = &demo.Status{}
	e.demos.records = map[string]map[string]string{
		"http://contracts:8080": {
			"contract-clubroom": "https://contracts.example.test/contracts/7",
			"elsewhere":         "https://evil.example/contracts/7", // not a page of the app
			"Not a key":         "https://contracts.example.test/contracts/8",
		},
		"https://documents.example.test": {"document-safety-card": "https://documents.example.test/documents/3"},
	}
	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	e.chooseAppSet("all")
	b := e.browser()
	b.signIn("/")
	_, page := b.get("/demo")
	csrf := csrfOf(t, page)
	b.post("/demo", url.Values{"csrf": {csrf}, "action": {"add"}})
	want := map[string]string{"contract-clubroom": "https://contracts.example.test/contracts/7", "document-safety-card": "https://documents.example.test/documents/3"}
	for _, app := range []string{"http://contracts:8080", "https://documents.example.test"} {
		if !maps.Equal(e.demos.links[app], want) {
			t.Errorf("%s was told %v", app, e.demos.links[app])
		}
	}
	if len(e.demos.links) != 2 {
		t.Errorf("told %v", e.demos.links)
	}

	// Removing tells nobody anything.
	e.demos.links = nil
	b.post("/demo", url.Values{"csrf": {csrf}, "action": {"remove"}})
	if e.demos.links != nil {
		t.Errorf("after removing, told %v", e.demos.links)
	}
}

func sameSet(got, want []string) bool {
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	return slices.Equal(g, w)
}
