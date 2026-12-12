package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// localForm writes a time as the message form's fields do, in the suite's time zone.
func (e *testEnv) localForm(t time.Time) string { return t.In(e.srv.cfg.TimeZone).Format(localInput) }

func TestMessages(t *testing.T) {
	e := newTestEnv(t)
	// The app set is chosen, so the administrator's home page is the dashboard, not the first-run step.
	e.chooseAppSet("all")
	now := time.Now()

	// Not an administrator: no link, no page.
	user := e.browser()
	user.signIn("/")
	if _, home := user.get("/"); strings.Contains(home, `href="/messages"`) {
		t.Error("a non-admin sees the link")
	}
	if resp, body := user.get("/messages"); resp.StatusCode != http.StatusForbidden || !strings.Contains(body, "Vain suiten ylläpitäjät voivat hallita tiedotteita.") {
		t.Errorf("non-admin page: %d", resp.StatusCode)
	}

	// The administrator, another person.
	e.oidc.tokens.Subject, e.oidc.tokens.Email = "sub-admin", "admin@example.com"
	e.oidc.tokens.Roles = map[string][]string{"suite-portal": {"admin"}}
	admin := e.browser()
	admin.signIn("/")
	if _, home := admin.get("/"); !strings.Contains(home, `href="/messages"`) {
		t.Error("the administrator has no link")
	}
	resp, page := admin.get("/messages")
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "Ei vielä tiedotteita.") || !strings.Contains(page, `type="datetime-local"`) {
		t.Fatalf("messages page: %d", resp.StatusCode)
	}
	csrf := csrfOf(t, page)
	if resp, _ := user.post("/messages", url.Values{"csrf": {csrf}, "action": {"delete"}, "id": {"1"}}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-admin post: %d", resp.StatusCode)
	}
	save := func(form url.Values) (*http.Response, string) {
		form.Set("csrf", csrf)
		form.Set("action", "save")
		return admin.post("/messages", form)
	}

	// Checks.
	resp, body := save(url.Values{"severity": {"warning"}, "link": {"javascript:alert(1)"}, "starts": {e.localForm(now)}, "ends": {e.localForm(now.Add(-time.Hour))}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid message: %d", resp.StatusCode)
	}
	for _, want := range []string{"Kirjoita tiedote ainakin yhdellä kielellä.", "Linkin on oltava osoite", "Päättymisen on oltava alkamisen jälkeen."} {
		if !strings.Contains(body, want) {
			t.Errorf("problems lack %q", want)
		}
	}
	if _, body := save(url.Values{"text_fi": {strings.Repeat("a", maxMessageText+1)}, "starts": {"tomorrow"}, "ends": {e.localForm(now)}}); !strings.Contains(body, "Tiedote on liian pitkä.") ||
		!strings.Contains(body, "Anna kumpikin aika päivänä ja kellonaikana.") {
		t.Error("too long text and an unreadable time")
	}
	if _, body := save(url.Values{"text_fi": {"x"}, "starts": {e.localForm(now)}, "ends": {e.localForm(now.Add(400 * 24 * time.Hour))}}); !strings.Contains(body, "Tiedote voi näkyä enintään vuoden.") {
		t.Error("too long a window")
	}

	// A warning that is shown now.
	resp, _ = save(url.Values{"severity": {"warning"}, "text_fi": {"Huoltokatko\nlauantaina klo 8–10."}, "text_en": {"Service break on Saturday 8–10."},
		"link": {"https://status.example.com/"}, "starts": {e.localForm(now.Add(-time.Hour))}, "ends": {e.localForm(now.Add(time.Hour))}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/messages?done=saved" {
		t.Fatalf("save: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	msgs, _ := e.store.Messages(t.Context())
	if len(msgs) != 1 || msgs[0].TextFI != "Huoltokatko lauantaina klo 8–10." || msgs[0].CreatedBy != "admin@example.com" {
		t.Fatalf("stored %+v", msgs)
	}
	id := strconv.FormatInt(msgs[0].ID, 10)
	if _, page := admin.get("/messages?done=saved"); !strings.Contains(page, "Tiedote tallennettiin.") || !strings.Contains(page, "Näkyy nyt") {
		t.Error("saved message in the list")
	}

	// Everyone sees it under the top bar, in their language.
	_, home := user.get("/")
	for _, want := range []string{`class="banner banner-warning"`, "<strong>Varoitus:</strong> Huoltokatko lauantaina klo 8–10.",
		`<a href="https://status.example.com/">Lue lisää</a>`, `action="/messages/` + id + `/dismiss"`, `name="next" value="/"`} {
		if !strings.Contains(home, want) {
			t.Errorf("banner lacks %q", want)
		}
	}
	if _, home := user.get("/", "Accept-Language", "en"); !strings.Contains(home, "Service break on Saturday") {
		t.Error("no English text")
	}

	// A dismissal is the person's own; it returns to the page, or answers a script with 204.
	_, page = user.get("/customize")
	userCSRF := csrfOf(t, page)
	resp, _ = user.post("/messages/"+id+"/dismiss", url.Values{"csrf": {userCSRF}, "next": {"/customize"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/customize" {
		t.Errorf("dismiss: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, home := user.get("/"); strings.Contains(home, "Huoltokatko") {
		t.Error("a dismissed message is shown")
	}
	if _, home := admin.get("/"); !strings.Contains(home, "Huoltokatko") {
		t.Error("one person's dismissal hid the message from another")
	}
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/messages/"+id+"/dismiss", strings.NewReader(url.Values{"csrf": {csrf}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if resp, _ := admin.do(req); resp.StatusCode != http.StatusNoContent {
		t.Errorf("dismiss by a script: %d", resp.StatusCode)
	}
	// Another site is not a place to return to; a wrong CSRF token is refused.
	if resp, _ := admin.post("/messages/"+id+"/dismiss", url.Values{"csrf": {csrf}, "next": {"//evil.example.com/"}}); resp.Header.Get("Location") != "/" {
		t.Errorf("next to another site: %q", resp.Header.Get("Location"))
	}
	if resp, _ := user.post("/messages/"+id+"/dismiss", url.Values{"csrf": {"wrong"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}

	// A changed message is shown again, also to the people who dismissed it.
	if _, page := admin.get("/messages?edit=" + id); !strings.Contains(page, "Muuta tiedotetta") || !strings.Contains(page, `name="id" value="`+id+`"`) ||
		!strings.Contains(page, "Huoltokatko lauantaina klo 8–10.</textarea>") {
		t.Error("edit form")
	}
	save(url.Values{"id": {id}, "severity": {"warning"}, "text_fi": {"Huoltokatko sunnuntaina."}, "starts": {e.localForm(now.Add(-time.Hour))},
		"ends": {e.localForm(now.Add(time.Hour))}})
	if _, home := user.get("/"); !strings.Contains(home, "Huoltokatko sunnuntaina.") {
		t.Error("a changed message is not shown again")
	}
	// The English text is gone: English pages show the Finnish one.
	if _, home := user.get("/", "Accept-Language", "en"); !strings.Contains(home, "Huoltokatko sunnuntaina.") || !strings.Contains(home, "<strong>Warning:</strong>") {
		t.Error("no fallback to the other language")
	}

	// Ending it now hides it from everyone; it stays in the list.
	admin.post("/messages", url.Values{"csrf": {csrf}, "action": {"end"}, "id": {id}})
	if _, home := user.get("/"); strings.Contains(home, "Huoltokatko") {
		t.Error("an ended message is shown")
	}
	if _, page := admin.get("/messages?done=ended"); !strings.Contains(page, "Tiedote päätettiin.") || !strings.Contains(page, "Päättynyt") {
		t.Error("ended message in the list")
	}

	// An upcoming message is not shown yet.
	save(url.Values{"text_en": {"Welcome to the new suite"}, "starts": {e.localForm(now.Add(time.Hour))}, "ends": {e.localForm(now.Add(48 * time.Hour))}})
	if _, home := user.get("/"); strings.Contains(home, "Welcome to the new suite") {
		t.Error("an upcoming message is shown")
	}
	if _, page := admin.get("/messages"); !strings.Contains(page, "Tulossa") {
		t.Error("upcoming message in the list")
	}

	// Deleting; an unknown message.
	if resp, _ := admin.post("/messages", url.Values{"csrf": {csrf}, "action": {"delete"}, "id": {id}}); resp.Header.Get("Location") != "/messages?done=deleted" {
		t.Errorf("delete: %q", resp.Header.Get("Location"))
	}
	if resp, body := admin.post("/messages", url.Values{"csrf": {csrf}, "action": {"end"}, "id": {id}}); resp.StatusCode != http.StatusNotFound ||
		!strings.Contains(body, "Tiedotetta ei löytynyt.") {
		t.Errorf("unknown message: %d", resp.StatusCode)
	}
	if resp, _ := admin.post("/messages/"+id+"/dismiss", url.Values{"csrf": {csrf}}); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("dismissing a deleted message: %d", resp.StatusCode)
	}
	if resp, _ := admin.post("/messages", url.Values{"csrf": {csrf}, "action": {"explode"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("unknown action: %d", resp.StatusCode)
	}
	if left, _ := e.store.Messages(t.Context()); len(left) != 1 || left[0].TextEN != "Welcome to the new suite" {
		t.Errorf("left %+v", left)
	}

	// Signed out: no banner, and the page asks to sign in.
	if _, welcome := e.browser().get("/"); strings.Contains(welcome, "banner") {
		t.Error("a banner without a session")
	}
	if resp, _ := e.browser().get("/messages"); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("signed out: %d", resp.StatusCode)
	}
}

func TestMessageWarningsFirst(t *testing.T) {
	e := newTestEnv(t)
	now := time.Now()
	for _, m := range []store.Message{
		{Severity: "info", TextEN: "First info", Starts: now.Add(-2 * time.Hour), Ends: now.Add(time.Hour)},
		{Severity: "warning", TextEN: "A warning", Starts: now.Add(-time.Hour), Ends: now.Add(time.Hour)},
	} {
		if _, err := e.store.SaveMessage(t.Context(), m); err != nil {
			t.Fatal(err)
		}
	}
	b := e.browser()
	b.signIn("/")
	_, home := b.get("/", "Accept-Language", "en")
	w, i := strings.Index(home, "A warning"), strings.Index(home, "First info")
	if w < 0 || i < 0 || w > i || !strings.Contains(home, `role="region" aria-label="Messages from the administrators"`) {
		t.Errorf("banners: warning at %d, info at %d", w, i)
	}
}
