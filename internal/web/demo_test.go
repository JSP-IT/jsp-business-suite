package web

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/JSP-IT/jsp-business-suite/internal/demo"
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

func sameSet(got, want []string) bool {
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	return slices.Equal(g, w)
}
