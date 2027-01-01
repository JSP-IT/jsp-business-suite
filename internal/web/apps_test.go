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
		if !strings.Contains(page, `id="`+m.ID+`"`) || !strings.Contains(page, m.NameFi) {
			t.Errorf("%s is missing", m.Name)
		}
	}
	section := func(id string) string {
		_, rest, _ := strings.Cut(page, `id="`+id+`"`)
		s, _, _ := strings.Cut(rest, "</details>")
		return s
	}
	for id, want := range map[string][]string{
		"staff":    {"Tarvitaan. Se voi olla organisaation oma.", "Palvelimella, sovelluksen omassa tietokannassa", "Kokousmuistio, Perehdytys, Projektinhallinta, Tuntikirjaus, Vuosikello"},
		"cashflow": {"Suitessa palvelimella. Yksin käytettynä omassa selaimessasi.", "ensimmäisen käynnin jälkeen", "Kululaskuri", "Nimi englanniksi", "Cashflow Planner"},
		"calendar": {"ensimmäisen käynnin jälkeen", "Tarvitaan suitessa."},
		"mileage":  {"Omalla laitteellasi.", "Asiakkuudenhallinta, CSV- ja Excel-työkalut, Laskutus, Projektinhallinta, Tuntikirjaus", "Ei kirjautumista", "Vain sovelluksen lataamiseen"},
		"stock":    {"Vain yhteydessä toiseen sovellukseen", "Lainausrekisteri"},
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

// The apps have one name in each language on every page of the dashboard. The page about the apps gives the English name
// too, because the releases have it.
func TestAppNamesInOneLanguage(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	b.signIn("/")
	for _, lang := range []string{"fi", "en"} {
		for _, path := range []string{"/", "/today", "/customize", "/notifications", "/notifications/settings", "/demo", "/transfer", "/downloads/stock"} {
			_, page := b.getIn(lang, path)
			page, _, _ = strings.Cut(page, `class="facts"`)
			for _, m := range modules.All {
				if other := m.In(map[string]string{"fi": "en", "en": "fi"}[lang]).Name; strings.Contains(page, other) {
					t.Errorf("%s in %s has the name %q", path, lang, other)
				}
			}
		}
	}
	if _, page := b.getIn("fi", "/"); !strings.Contains(page, "Sopimusmuistuttaja") {
		t.Error("no Finnish name on the dashboard")
	}
	if _, page := b.getIn("en", "/"); !strings.Contains(page, "Contract Reminder") {
		t.Error("no English name on the dashboard")
	}
}
