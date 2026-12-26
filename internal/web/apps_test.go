package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

func TestAppsPage(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	if resp, _ := b.get("/apps"); resp.StatusCode == http.StatusOK {
		t.Error("shown without signing in")
	}
	b.signIn("/")
	if _, body := b.get("/"); !strings.Contains(body, `href="/apps"`) {
		t.Error("the front page has no link")
	}
	resp, page := b.get("/apps")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("page: %d", resp.StatusCode)
	}
	// Every app is there, also those that this installation does not have.
	for _, m := range modules.All {
		if !strings.Contains(page, `id="`+m.ID+`"`) || !strings.Contains(page, m.Name) {
			t.Errorf("%s is missing", m.Name)
		}
	}
	section := func(id string) string {
		_, rest, _ := strings.Cut(page, `id="`+id+`"`)
		s, _, _ := strings.Cut(rest, "</details>")
		return s
	}
	for id, want := range map[string][]string{
		"staff":    {"Tarvitaan. Se voi olla organisaation oma.", "Palvelimella, sovelluksen omassa tietokannassa", "Business Calendar, Meeting Minutes"},
		"cashflow": {"Suitessa palvelimella. Yksin käytettynä omassa selaimessasi.", "ensimmäisen käynnin jälkeen", "Expense Calculator"},
		"calendar": {"Ei toimi<", "Tarvitaan suitessa."},
		"mileage":  {"Omalla laitteellasi.", "Ei yhteyksiä muihin sovelluksiin", "Ei kirjautumista", "Vain sovelluksen lataamiseen"},
		"stock":    {"Vain yhteydessä toiseen sovellukseen", "Equipment Checkout"},
	} {
		for _, w := range want {
			if !strings.Contains(section(id), w) {
				t.Errorf("%s lacks %q:\n%s", id, w, section(id))
			}
		}
	}
	// The same facts are on the download page, before installing.
	if _, page := b.get("/downloads/mileage"); !strings.Contains(page, "Hyvä tietää") || !strings.Contains(page, "Omalla laitteellasi.") {
		t.Error("the download page lacks the facts")
	}
}
