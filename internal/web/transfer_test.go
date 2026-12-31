package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
	"github.com/JSP-IT/jsp-business-suite/internal/transfer"
	"github.com/JSP-IT/jsp-business-suite/internal/transfer/kctest"
)

func TestMain(m *testing.M) {
	// Fast scrypt in tests; the format is the same.
	transfer.WorkFactor = 10
	os.Exit(m.Run())
}

// fakeApp is one app's export and import endpoints.
type fakeApp struct {
	repo         string
	exportStatus int
	counts       map[string]int
	empty, demo  bool
	blocking     map[string]int
	importedFrom string
	statusCode   int
	importStatus int
	importAnswer string
	imports      []map[string]json.RawMessage
}

// fakeApps serves every app under /<module id>.
type fakeApps struct {
	mu    sync.Mutex
	apps  map[string]*fakeApp
	calls []string
	token string
	// tokens are every Authorization header the apps got.
	tokens map[string]bool
}

func (f *fakeApps) app(id string) *fakeApp {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.apps[id]
}

func (f *fakeApps) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	f.calls = append(f.calls, r.Method+" "+id+" "+rest)
	a := f.apps[id]
	f.token = r.Header.Get("Authorization")
	if f.tokens == nil {
		f.tokens = map[string]bool{}
	}
	f.tokens[f.token] = true
	if a == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.Method + " " + rest {
	case "GET api/suite/export":
		if a.exportStatus != 0 {
			w.WriteHeader(a.exportStatus)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"contract": 1, "app": a.repo, "format": a.repo + "-suite-export", "formatVersion": 1,
			"appVersion": "0.6.0", "exportedAt": "2026-12-08T10:15:00Z", "users": []any{}, "data": map[string]any{"from": a.repo},
			"counts": a.counts})
	case "GET api/suite/import":
		if a.statusCode != 0 {
			w.WriteHeader(a.statusCode)
			return
		}
		var from any
		if a.importedFrom != "" {
			from = a.importedFrom
		}
		json.NewEncoder(w).Encode(map[string]any{"contract": 1, "app": a.repo, "empty": a.empty, "blocking": a.blocking, "demo": a.demo,
			"accepts": []any{map[string]any{"format": a.repo + "-suite-export", "formatVersions": []int{1}}}, "importedFrom": from})
	case "POST api/suite/import":
		var body map[string]json.RawMessage
		json.NewDecoder(r.Body).Decode(&body)
		a.imports = append(a.imports, body)
		if a.importStatus != 0 {
			w.WriteHeader(a.importStatus)
			io.WriteString(w, a.importAnswer)
			return
		}
		json.Unmarshal(body["exportId"], &a.importedFrom)
		a.empty, a.demo = false, false
		json.NewEncoder(w).Encode(map[string]any{"contract": 1, "app": a.repo, "imported": map[string]int{"records": 5},
			"users": map[string]int{"matched": 1, "created": 2}})
	default:
		http.NotFound(w, r)
	}
}

type transferEnv struct {
	*testEnv
	apps *fakeApps
	kc   *kctest.Fake
}

// newTransferEnv is the test environment with the apps and Keycloak's admin API behind real HTTP servers, and the
// signed-in person (maija@example.com, subject sub-1) a suite administrator.
func newTransferEnv(t *testing.T) *transferEnv {
	e := newTestEnv(t)
	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	e.chooseAppSet("all")
	fa := &fakeApps{apps: map[string]*fakeApp{}}
	ats := httptest.NewServer(fa)
	t.Cleanup(ats.Close)
	for i, m := range e.srv.cfg.Modules {
		e.srv.cfg.Modules[i].InternalURL = ats.URL + "/" + m.ID
		fa.apps[m.ID] = &fakeApp{repo: m.Repo, counts: map[string]int{"records": len(m.ID)}, empty: true, blocking: map[string]int{}}
	}
	kc := kctest.New("jsp-suite")
	// Only the admin API's own token passes; the session's ordinary token "at" gets 401, as from Keycloak.
	kc.Token = "admin-at"
	kc.Add(kctest.User{ID: "sub-1", Username: "maija@example.com", Email: "maija@example.com", FirstName: "Maija", LastName: "Meikäläinen",
		Enabled: true, EmailVerified: true, Groups: []string{"/Administrators"}, RealmRoles: []string{"default-roles-jsp-suite"},
		ClientRoles: map[string][]string{"realm-management": {"manage-users", "view-users"}}})
	kts := httptest.NewServer(kc.Handler())
	t.Cleanup(kts.Close)
	e.srv.kcBase = kts.URL + "/admin/realms/jsp-suite"
	return &transferEnv{testEnv: e, apps: fa, kc: kc}
}

// adminAPI opens the transfer page, which goes through the sign-in service for the admin API's tokens.
func (b *browser) adminAPI() {
	b.e.t.Helper()
	resp, _ := b.get("/transfer")
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "https://auth.example.test/auth?") {
		b.e.t.Fatalf("transfer page without admin API tokens: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/transfer") {
		b.e.t.Fatalf("admin API callback: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// upload posts the import form.
func (b *browser) upload(csrf, pass string, file []byte) (*http.Response, string) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("csrf", csrf)
	fw, _ := mw.CreateFormFile("file", "jsp-it-business-suite-2026-12-08.json.gz.age")
	fw.Write(file)
	mw.WriteField("passphrase", pass)
	mw.Close()
	req, _ := http.NewRequest(http.MethodPost, b.e.ts.URL+"/transfer/check", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return b.do(req)
}

func TestTransferAdminsOnly(t *testing.T) {
	e := newTransferEnv(t)
	e.oidc.tokens.Roles["suite-portal"] = []string{"user"}
	b := e.browser()
	b.signIn("/")
	if resp, body := b.get("/transfer"); resp.StatusCode != http.StatusForbidden || !strings.Contains(body, "Vain suiten ylläpitäjät voivat viedä") {
		t.Fatalf("non-admin page: %d", resp.StatusCode)
	}
	_, home := b.get("/")
	if strings.Contains(home, `href="/transfer"`) {
		t.Error("non-admin sees the link")
	}
	csrf := csrfOf(t, home)
	if resp, _ := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-admin export: %d", resp.StatusCode)
	}
	if resp, _ := b.upload(csrf, "x", []byte("x")); resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-admin check: %d", resp.StatusCode)
	}
	if resp, _ := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {"x"}}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("non-admin import: %d", resp.StatusCode)
	}
	if len(e.apps.calls) != 0 || len(e.kc.Requests) != 0 {
		t.Errorf("apps or Keycloak asked for a non-admin: %v %v", e.apps.calls, e.kc.Requests)
	}
	// Signed out: to the sign-in, like the other pages.
	if resp, _ := e.browser().get("/transfer"); resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "/auth/login") {
		t.Errorf("signed out: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}

	e.oidc.tokens.Roles["suite-portal"] = []string{"admin"}
	b = e.browser()
	b.signIn("/")
	if _, home := b.get("/"); !strings.Contains(home, `href="/transfer"`) {
		t.Error("admin has no link")
	}
	b.adminAPI()
	resp, page := b.get("/transfer")
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "Vienti ja tuonti") || !strings.Contains(page, `action="/transfer/export"`) ||
		!strings.Contains(page, `enctype="multipart/form-data"`) || !strings.Contains(page, "Vähintään 12 merkkiä") {
		t.Errorf("admin page: %d", resp.StatusCode)
	}
	if m := regexp.MustCompile(`>\s*(transfer|home)\.[a-z_.]+\s*<`).FindString(page); m != "" {
		t.Errorf("untranslated key %q", m)
	}
}

func TestTransferExport(t *testing.T) {
	e := newTransferEnv(t)
	e.kc.Add(kctest.User{ID: "sub-2", Username: "bea", Email: "bea@example.com", Enabled: false, Groups: []string{"/Staff"},
		Attributes: map[string][]string{"locale": {"en"}}})
	e.kc.Add(kctest.User{Username: "service-account-x", ServiceAccount: "x", Enabled: true})
	ctx := t.Context()
	e.store.SaveLayout(ctx, "sub-1", "old-address@example.com", []byte(`{"hidden":["quotes"],"order":["nope"]}`))
	e.store.SaveLayout(ctx, "sub-gone", "gone@example.com", []byte(`{"feedOff":["contracts"]}`))
	e.store.SaveSetting(ctx, defaultLayoutKey, []byte(`{"hidden":["stock"]}`))
	e.chooseAppSet("retail")
	// A message that Bea dismissed, Maija's notification settings and Bea's marks.
	msgID, err := e.store.SaveMessage(ctx, store.Message{Severity: "warning", TextFI: "Huoltokatko lauantaina", TextEN: "Service break on Saturday",
		Link: "https://status.example.com/", Starts: time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC), Ends: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
		CreatedBy: "maija@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	e.store.DismissMessage(ctx, msgID, "sub-2", "bea-old@example.com")
	e.store.SaveNotificationPrefs(ctx, "sub-1", "maija@example.com", []byte(`{"appsOff":["quotes","nope"],"kindsOff":{"contracts":["deadline_reminder"]}}`))
	marked := time.Now().UTC().Truncate(time.Second)
	e.store.SaveNotificationMarks(ctx, "sub-2", "bea-old@example.com", []store.NotificationMark{
		{Module: "contracts", ItemID: "reminder:7", ItemTime: marked.Add(-time.Hour), ReadAt: marked, DismissedAt: marked}})
	e.srv.now = func() time.Time { return time.Date(2026, 12, 8, 23, 30, 0, 0, time.UTC) }

	b := e.browser()
	b.signIn("/")
	b.adminAPI()
	_, page := b.get("/transfer")
	csrf := csrfOf(t, page)
	if resp, _ := b.post("/transfer/export", url.Values{"csrf": {"wrong"}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	if resp, body := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"short"}, "passphrase2": {"short"}}); resp.StatusCode != http.StatusBadRequest ||
		!strings.Contains(body, "Tunnuslause on liian lyhyt") {
		t.Errorf("short passphrase: %d", resp.StatusCode)
	}
	if resp, body := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pazz"}}); resp.StatusCode != http.StatusBadRequest ||
		!strings.Contains(body, "Tunnuslauseet eivät ole samat") {
		t.Errorf("different passphrases: %d", resp.StatusCode)
	}
	if len(e.apps.calls) != 0 {
		t.Errorf("apps asked before the passphrase was right: %v", e.apps.calls)
	}

	// One app failing: no file, a row for each part.
	e.apps.app("calendar").exportStatus = http.StatusBadGateway
	e.apps.app("quotes").exportStatus = http.StatusNotFound
	resp, body := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}})
	if resp.StatusCode != http.StatusBadGateway || resp.Header.Get("Content-Disposition") != "" || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("failed export: %d %q", resp.StatusCode, resp.Header.Get("Content-Disposition"))
	}
	for _, want := range []string{"Vienti ei onnistunut, joten tiedostoa ei tehty", "Vuosikello", "Ei tavoitettavissa juuri nyt.",
		"Tässä sovellusversiossa ei ole vientiä ja tuontia", "Valmis: records 9", "Valmis: 2 käyttäjää"} {
		if !strings.Contains(body, want) {
			t.Errorf("failed export page lacks %q", want)
		}
	}

	e.apps.app("calendar").exportStatus = 0
	e.apps.app("quotes").exportStatus = 0
	resp, body = b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" ||
		resp.Header.Get("Content-Disposition") != `attachment; filename="jsp-it-business-suite-2026-12-08.json.gz.age"` {
		t.Fatalf("export: %d %q %q", resp.StatusCode, resp.Header.Get("Content-Disposition"), resp.Header.Get("Cache-Control"))
	}
	if e.apps.token != "Bearer at" {
		t.Errorf("apps got %q", e.apps.token)
	}
	if _, err := transfer.Open(strings.NewReader(body), "long enough paSS"); err == nil {
		t.Error("another passphrase opens the file")
	}
	p, err := transfer.Open(strings.NewReader(body), "long enough pass")
	if err != nil {
		t.Fatal(err)
	}
	if p.SuiteVersion != "test" || p.ExportID == "" || !p.ExportedAt.Equal(e.srv.now()) || p.Source.PortalURL != "http://suite.example.test" ||
		p.Source.Apps["contract-reminder"] != "https://contracts.example.test" || len(p.Source.Apps) != 5 || p.Keycloak.Realm != "jsp-suite" {
		t.Errorf("package head %+v", p)
	}
	if len(p.Apps) != 5 || p.Counts["document-expiry-tracker"]["records"] != len("documents") {
		t.Errorf("apps %v counts %v", slices.Collect(maps.Keys(p.Apps)), p.Counts)
	}
	// Since 0.8.0 Cashflow Planner keeps its plan on its server, so it is in the package like the other server apps.
	if p.Source.Apps["cashflow-planner"] != "https://cashflow.example.test" || p.Apps["cashflow-planner"] == nil {
		t.Errorf("Cashflow Planner is not in the package: %v", p.Source.Apps)
	}
	var doc map[string]any
	json.Unmarshal(p.Apps["business-calendar"], &doc)
	if doc["app"] != "business-calendar" || doc["data"].(map[string]any)["from"] != "business-calendar" {
		t.Errorf("calendar document %v", doc)
	}
	if len(p.Keycloak.Users) != 2 || p.Keycloak.Users[0].Email != "bea@example.com" || p.Keycloak.Users[0].Enabled ||
		p.Keycloak.Users[1].ClientRoles["realm-management"] == nil {
		t.Errorf("users %+v", p.Keycloak.Users)
	}
	// Layouts by the address Keycloak has now, else the saved one; unknown ids dropped.
	if len(p.Portal.Layouts) != 2 || p.Portal.Layouts[0].Email != "gone@example.com" || p.Portal.Layouts[1].Email != "maija@example.com" ||
		string(p.Portal.Layouts[1].Layout) != `{"hidden":["quotes"]}` || string(p.Portal.DefaultLayout) != `{"hidden":["stock"]}` {
		t.Errorf("portal %+v %s", p.Portal.Layouts, p.Portal.DefaultLayout)
	}
	if p.Portal.AppSet != "retail" {
		t.Errorf("app set %q", p.Portal.AppSet)
	}
	// Messages with the people who dismissed them, and notification data, by the addresses Keycloak has now.
	if len(p.Portal.Messages) != 1 {
		t.Fatalf("messages %+v", p.Portal.Messages)
	}
	if pm := p.Portal.Messages[0]; pm.Severity != "warning" || pm.Text["fi"] != "Huoltokatko lauantaina" || pm.Text["en"] != "Service break on Saturday" ||
		pm.Link != "https://status.example.com/" || !pm.Starts.Equal(time.Date(2026, 12, 12, 8, 0, 0, 0, time.UTC)) ||
		!slices.Equal(pm.DismissedBy, []string{"bea@example.com"}) || pm.CreatedBy != "maija@example.com" {
		t.Errorf("message %+v", pm)
	}
	if n := p.Portal.Notifications; len(n) != 2 || n[0].Email != "bea@example.com" || len(n[0].Marks) != 1 || n[0].Settings != nil ||
		n[0].Marks[0].App != "contracts" || n[0].Marks[0].ID != "reminder:7" || n[0].Marks[0].Dismissed == nil ||
		n[1].Email != "maija@example.com" || string(n[1].Settings) != `{"appsOff":["quotes"],"kindsOff":{"contracts":["deadline_reminder"]}}` {
		t.Errorf("notifications %+v", n)
	}
}

// testPackage is an export from another installation with the four apps of the test environment.
func testPackage(t *testing.T) (*transfer.Package, []byte) {
	t.Helper()
	p := &transfer.Package{
		Format: transfer.Format, FormatVersion: 1, ExportID: transfer.NewExportID(), ExportedAt: time.Date(2026, 12, 8, 8, 15, 0, 0, time.UTC),
		SuiteVersion: "0.5.0",
		Source:       transfer.Source{PortalURL: "https://old.example", Apps: map[string]string{}},
		Keycloak: transfer.Keycloak{Realm: "jsp-suite", Users: []transfer.User{
			{Username: "maija@example.com", Email: "Maija@Example.com", FirstName: "Maija", Enabled: true, Groups: []string{"/Administrators", "/Staff"}},
			{Username: "pekka@example.com", Email: "pekka@example.com", FirstName: "Pekka", LastName: "Puu", Enabled: true,
				Groups: []string{"/Staff", "/Nope"}, ClientRoles: map[string][]string{"contract-reminder": {"editor"}}},
		}},
		Portal: transfer.Portal{Layouts: []transfer.Layout{
			{Email: "pekka@example.com", Layout: json.RawMessage(`{"hidden":["calendar"]}`)},
			{Email: "nobody@example.com", Layout: json.RawMessage(`{}`)},
		}, DefaultLayout: json.RawMessage(`{"feedOff":["quotes"]}`), AppSet: "care"},
		Apps: map[string]json.RawMessage{}, Counts: map[string]map[string]int{},
	}
	for _, id := range []string{"contracts", "documents", "quotes", "calendar"} {
		m, _ := modules.ByID(id)
		p.Source.Apps[m.Repo] = "https://" + id + ".old.example"
		p.Apps[m.Repo] = json.RawMessage(fmt.Sprintf(`{"contract":1,"app":%q,"format":"%s-suite-export","formatVersion":1,"data":{}}`, m.Repo, m.Repo))
		p.Counts[m.Repo] = map[string]int{"records": 3}
	}
	p.Source.Apps["document-expiry-tracker"] = "https://documents.example.test" // the same address here
	// Messages: one that Pekka dismissed, one with a link that is not allowed, and one without text, which is left out.
	window := func(pm transfer.Message) transfer.Message {
		pm.Starts, pm.Ends = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)
		return pm
	}
	p.Portal.Messages = []transfer.Message{
		window(transfer.Message{Severity: "warning", Text: map[string]string{"fi": "Huoltokatko", "en": "Service break"}, Link: "https://status.example.com/",
			DismissedBy: []string{"Pekka@example.com", "nobody@example.com"}}),
		window(transfer.Message{Severity: "alarm", Text: map[string]string{"en": "Welcome"}, Link: "javascript:alert(1)"}),
		window(transfer.Message{Severity: "info", Text: map[string]string{"sv": "Hej"}}),
	}
	marked := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	p.Portal.Notifications = []transfer.NotificationPerson{
		{Email: "pekka@example.com", Settings: json.RawMessage(`{"appsOff":["documents","nope"]}`), Marks: []transfer.NotificationMark{
			{App: "contracts", ID: "reminder:7", Time: marked, Read: marked, Dismissed: &marked},
			{App: "nope", ID: "x", Time: marked, Read: marked},
			{App: "contracts", ID: "BAD ID", Time: marked, Read: marked},
		}},
		{Email: "nobody@example.com", Settings: json.RawMessage(`{"appsOff":["documents"]}`)},
	}
	var buf bytes.Buffer
	if err := transfer.Seal(&buf, "correct horse battery", p); err != nil {
		t.Fatal(err)
	}
	return p, buf.Bytes()
}

var tokenField = regexp.MustCompile(`name="token" value="([^"]+)"`)

func TestTransferImport(t *testing.T) {
	e := newTransferEnv(t)
	p, file := testPackage(t)
	e.apps.app("documents").demo = true
	e.apps.app("quotes").empty, e.apps.app("quotes").blocking = false, map[string]int{"quotations": 2}

	b := e.browser()
	b.signIn("/")
	b.adminAPI()
	_, page := b.get("/transfer")
	csrf := csrfOf(t, page)

	if resp, _ := b.upload("wrong", "correct horse battery", file); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong CSRF: %d", resp.StatusCode)
	}
	if resp, body := b.upload(csrf, "wrong horse battery", file); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "Tunnuslause ei avaa tiedostoa") {
		t.Errorf("wrong passphrase: %d", resp.StatusCode)
	}
	if resp, body := b.upload(csrf, "correct horse battery", []byte("hello")); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "ei ole Business Suiten vientitiedosto") {
		t.Errorf("not an export: %d", resp.StatusCode)
	}
	if resp, body := b.upload(csrf, "correct horse battery", nil); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "Valitse tuotava vientitiedosto") {
		t.Errorf("no file: %d", resp.StatusCode)
	}

	// An app with its own data: no import button.
	resp, body := b.upload(csrf, "correct horse battery", file)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("check: %d", resp.StatusCode)
	}
	for _, want := range []string{"Sisältää omia tietoja (tarjoukset 2): tuonti ei ole mahdollinen.", "Sisältää esimerkkiaineistoa, jonka tuonti korvaa.",
		"Tyhjä: valmis tuontiin.", "Tiedostossa: records 3", "Luodaan 1 käyttäjää, ja 1 on jo täällä", "Tämä asennus ei voi ottaa tiedostoa vastaan",
		"https://old.example", "8.12.2026 klo 8.15", "Sovellusvalikoima: Hoiva, terveys ja hyvinvointi.",
		"Tiedotteita: 3. Henkilöitä, joilla on ilmoitusasetuksia: 2."} {
		if !strings.Contains(body, want) {
			t.Errorf("check page lacks %q", want)
		}
	}
	if tokenField.MatchString(body) || strings.Contains(body, `action="/transfer/import"`) || e.srv.pendingImports.len() != 0 {
		t.Error("import offered for an app that is not empty")
	}

	// The app was imported from this file earlier: skipped, and the import is offered.
	e.apps.app("quotes").importedFrom = p.ExportID
	_, body = b.upload(csrf, "correct horse battery", file)
	if !strings.Contains(body, "Tuotu jo tästä tiedostosta: ohitetaan.") {
		t.Error("already imported app not shown")
	}
	m := tokenField.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no import button")
	}
	if resp, _ := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {"wrong"}}); resp.StatusCode != http.StatusConflict {
		t.Errorf("wrong token: %d", resp.StatusCode)
	}
	e.kc.NotMappable["contract-reminder: editor"] = true
	resp, body = b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m[1]}})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("import: %d %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}

	// People: the administrator is reused; Pekka is created with a temporary password shown once.
	pekka := e.kc.User("pekka@example.com")
	if pekka == nil || !pekka.Temporary || pekka.Password == "" || !strings.Contains(body, pekka.Password) {
		t.Fatalf("created user %+v", pekka)
	}
	maija := e.kc.User("maija@example.com")
	if maija.Password != "" || !slices.Contains(maija.Groups, "/Staff") {
		t.Errorf("existing user %+v", maija)
	}
	for _, want := range []string{"Tuonti valmis", "Väliaikaiset salasanat", "niitä ei näytetä uudelleen", "pekka@example.com",
		"Käyttäjiä luotiin: 1. Jo olemassa: 1.", "näitä ryhmiä ei löydy täältä: /Nope.", "näitä rooleja ei annettu: contract-reminder: editor.",
		"Tuotu tästä tiedostosta aiemmin: ohitettiin", "käyttäjiä: 1 yhdistetty, 2 luotu", "Etusivun asetteluja palautettiin: 1."} {
		if !strings.Contains(body, want) {
			t.Errorf("result page lacks %q", want)
		}
	}
	if strings.Count(body, pekka.Password) != 1 {
		t.Error("the password is not shown exactly once")
	}

	// Apps: the three not imported yet, with the addresses of this installation.
	if n := len(e.apps.app("quotes").imports); n != 0 {
		t.Errorf("an app imported from this file earlier got %d imports", n)
	}
	for _, id := range []string{"contracts", "documents", "calendar"} {
		a := e.apps.app(id)
		if len(a.imports) != 1 || string(a.imports[0]["exportId"]) != `"`+p.ExportID+`"` || string(a.imports[0]["document"]) != string(p.Apps[a.repo]) {
			t.Fatalf("%s imports %v", id, a.imports)
		}
	}
	var rw []transfer.Rewrite
	json.Unmarshal(e.apps.app("contracts").imports[0]["urlRewrites"], &rw)
	want := []transfer.Rewrite{
		{From: "https://contracts.old.example", To: "https://contracts.example.test"},
		{From: "https://calendar.old.example", To: "https://calendar.example.test"},
		{From: "https://quotes.old.example", To: "https://quotes.example.test"},
		{From: "https://old.example", To: "http://suite.example.test"},
	}
	if !slices.Equal(rw, want) {
		t.Errorf("rewrites %v", rw)
	}
	// Layouts for the people who are here now; the default layout too.
	if l, err := e.store.Layout(t.Context(), pekka.ID); err != nil || string(l) != `{"hidden":["calendar"]}` {
		t.Errorf("layout %s %v", l, err)
	}
	if l, err := e.store.Setting(t.Context(), defaultLayoutKey); err != nil || string(l) != `{"feedOff":["quotes"]}` {
		t.Errorf("default layout %s %v", l, err)
	}
	if set, err := e.store.Setting(t.Context(), appSetKey); err != nil || string(set) != "care" {
		t.Errorf("app set %s %v", set, err)
	}
	// Messages and notification data, for the people who are here now.
	msgs, err := e.store.Messages(t.Context())
	if err != nil || len(msgs) != 2 {
		t.Fatalf("messages %+v %v", msgs, err)
	}
	slices.SortFunc(msgs, func(a, b store.Message) int { return strings.Compare(a.Severity, b.Severity) })
	if msgs[0].Severity != "info" || msgs[0].TextEN != "Welcome" || msgs[0].Link != "" ||
		msgs[1].Severity != "warning" || msgs[1].TextFI != "Huoltokatko" || msgs[1].Link != "https://status.example.com/" {
		t.Errorf("messages %+v", msgs)
	}
	if ds, err := e.store.Dismissals(t.Context()); err != nil || len(ds) != 1 || ds[0].Subject != pekka.ID || ds[0].MessageID != msgs[1].ID {
		t.Errorf("dismissals %+v %v", ds, err)
	}
	if prefs, err := e.store.NotificationPrefs(t.Context(), pekka.ID); err != nil || string(prefs) != `{"appsOff":["documents"]}` {
		t.Errorf("notification settings %s %v", prefs, err)
	}
	if marks, err := e.store.NotificationMarks(t.Context(), pekka.ID); err != nil || len(marks) != 1 || marks["contracts|reminder:7"].DismissedAt.IsZero() {
		t.Errorf("marks %+v %v", marks, err)
	}
	if !strings.Contains(body, "Tiedotteita palautettiin: 2. Ilmoitusasetukset palautettiin 1 henkilölle.") {
		t.Error("result page lacks the messages and notifications")
	}

	// The package is gone after the import.
	if resp, body := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m[1]}}); resp.StatusCode != http.StatusConflict ||
		!strings.Contains(body, "Tarkistettua tiedostoa ei enää säilytetä") {
		t.Errorf("second import with the same token: %d", resp.StatusCode)
	}
	if e.srv.pendingImports.len() != 0 {
		t.Error("package kept after the import")
	}

	// Checking the same file again: every app imported from it, everyone is here.
	_, body = b.upload(csrf, "correct horse battery", file)
	if strings.Count(body, "Tuotu jo tästä tiedostosta: ohitetaan.") != 4 || !strings.Contains(body, "Luodaan 0 käyttäjää, ja 2 on jo täällä") {
		t.Error("second check")
	}
}

func TestTransferImportStopsAtAnError(t *testing.T) {
	e := newTransferEnv(t)
	p, file := testPackage(t)
	docs := e.apps.app("documents")
	docs.importStatus, docs.importAnswer = http.StatusBadRequest, `{"error":"invalid_document","detail":"contract 3 refers to <b>partner</b> 9"}`
	b := e.browser()
	b.signIn("/")
	b.adminAPI()
	_, page := b.get("/transfer")
	csrf := csrfOf(t, page)
	_, body := b.upload(csrf, "correct horse battery", file)
	m := tokenField.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no import button")
	}
	resp, body := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m[1]}})
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("import: %d", resp.StatusCode)
	}
	for _, want := range []string{"Tuonti keskeytyi", "Tuonti pysähtyi sovellukseen Asiakirjaseuranta", "Sovellus ei hyväksynyt tiedostossa olevia tietoja",
		"&lt;b&gt;partner&lt;/b&gt;", "Ei yritetty", "Väliaikaiset salasanat"} {
		if !strings.Contains(body, want) {
			t.Errorf("result page lacks %q", want)
		}
	}
	if len(e.apps.app("contracts").imports) != 1 || len(e.apps.app("quotes").imports) != 0 || len(e.apps.app("calendar").imports) != 0 {
		t.Error("apps after the failing one were tried")
	}

	// Fixed, the same file again: the imported app is skipped and the people are reused.
	docs.importStatus = 0
	users := e.kc.Count()
	_, body = b.upload(csrf, "correct horse battery", file)
	m = tokenField.FindStringSubmatch(body)
	if m == nil || !strings.Contains(body, "Luodaan 0 käyttäjää, ja 2 on jo täällä") {
		t.Fatal("second check")
	}
	resp, body = b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m[1]}})
	if resp.StatusCode != http.StatusOK || strings.Contains(body, "Väliaikaiset salasanat") || e.kc.Count() != users {
		t.Errorf("second import: %d", resp.StatusCode)
	}
	if len(e.apps.app("contracts").imports) != 1 || len(e.apps.app("documents").imports) != 2 || len(e.apps.app("calendar").imports) != 1 {
		t.Error("second import calls")
	}
	if e.apps.app("calendar").importedFrom != p.ExportID {
		t.Error("importedFrom")
	}
}

func TestTransferImportAppsMissing(t *testing.T) {
	e := newTransferEnv(t)
	p, _ := testPackage(t)
	// The file has an app that is not in use here, and lacks one that is.
	delete(p.Apps, "business-calendar")
	p.Apps["meeting-minutes"] = json.RawMessage(`{"contract":1,"app":"meeting-minutes","format":"meeting-minutes-suite-export","formatVersion":1}`)
	var buf bytes.Buffer
	transfer.Seal(&buf, "correct horse battery", p)
	b := e.browser()
	b.signIn("/")
	b.adminAPI()
	_, page := b.get("/transfer")
	csrf := csrfOf(t, page)
	_, body := b.upload(csrf, "correct horse battery", buf.Bytes())
	if !strings.Contains(body, "Ei käytössä tässä asennuksessa") || !strings.Contains(body, "Ei tiedostossa: jätetään ennalleen.") || tokenField.MatchString(body) {
		t.Error("an app of the file that is not in use here must block the import")
	}

	delete(p.Apps, "meeting-minutes")
	buf.Reset()
	transfer.Seal(&buf, "correct horse battery", p)
	_, body = b.upload(csrf, "correct horse battery", buf.Bytes())
	if !strings.Contains(body, "Ei tiedostossa: jätetään ennalleen.") || !tokenField.MatchString(body) {
		t.Error("an app missing from the file is only noted")
	}
	// An app that does not accept the format version, and one that cannot be reached.
	e.apps.app("contracts").statusCode = http.StatusNotFound
	e.apps.app("quotes").statusCode = http.StatusBadGateway
	_, body = b.upload(csrf, "correct horse battery", buf.Bytes())
	if !strings.Contains(body, "Tässä sovellusversiossa ei ole vientiä ja tuontia") || !strings.Contains(body, "Ei tavoitettavissa juuri nyt.") || tokenField.MatchString(body) {
		t.Error("unsupported and unreachable apps")
	}
}

func TestPendingImportExpires(t *testing.T) {
	e := newTransferEnv(t)
	_, file := testPackage(t)
	now := time.Now()
	e.srv.now = func() time.Time { return now }
	b := e.browser()
	b.signIn("/")
	b.adminAPI()
	_, page := b.get("/transfer")
	csrf := csrfOf(t, page)
	_, body := b.upload(csrf, "correct horse battery", file)
	m := tokenField.FindStringSubmatch(body)
	if m == nil || e.srv.pendingImports.len() != 1 {
		t.Fatal("no pending import")
	}
	// A second check replaces the first: one per session.
	_, body = b.upload(csrf, "correct horse battery", file)
	m2 := tokenField.FindStringSubmatch(body)
	if m2 == nil || m2[1] == m[1] || e.srv.pendingImports.len() != 1 {
		t.Fatal("second check")
	}
	if resp, _ := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m[1]}}); resp.StatusCode != http.StatusConflict {
		t.Errorf("replaced token: %d", resp.StatusCode)
	}
	// Another person's session cannot use the token.
	other := e.browser()
	other.signIn("/")
	other.adminAPI()
	_, opage := other.get("/transfer")
	if resp, _ := other.post("/transfer/import", url.Values{"csrf": {csrfOf(t, opage)}, "token": {m2[1]}}); resp.StatusCode != http.StatusConflict {
		t.Errorf("token of another session: %d", resp.StatusCode)
	}
	now = now.Add(pendingImportTTL + time.Second)
	if resp, body := b.post("/transfer/import", url.Values{"csrf": {csrf}, "token": {m2[1]}}); resp.StatusCode != http.StatusConflict ||
		!strings.Contains(body, "Tarkistettua tiedostoa ei enää säilytetä") {
		t.Errorf("expired: %d", resp.StatusCode)
	}
	if e.srv.pendingImports.len() != 0 || len(e.apps.app("contracts").imports) != 0 || e.kc.Count() != 1 {
		t.Error("expired package used or kept")
	}

	// Signing out drops the package.
	e.srv.now = time.Now
	b.upload(csrf, "correct horse battery", file)
	if e.srv.pendingImports.len() != 1 {
		t.Fatal("no pending import")
	}
	b.post("/auth/logout", url.Values{"csrf": {csrf}})
	if e.srv.pendingImports.len() != 0 {
		t.Error("package kept after sign-out")
	}
}

func TestTransferAdminAPISignIn(t *testing.T) {
	e := newTransferEnv(t)
	b := e.browser()
	b.signIn("/")
	_, home := b.get("/")
	csrf := csrfOf(t, home)

	// Without the admin API's tokens, an action goes back to the page, which gets them; nothing is asked.
	resp, _ := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/transfer?again=1" {
		t.Fatalf("export without admin API tokens: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if len(e.apps.calls) != 0 || len(e.kc.Requests) != 0 {
		t.Errorf("asked before the admin API sign-in: %v %v", e.apps.calls, e.kc.Requests)
	}
	resp, _ = b.get("/transfer?again=1")
	if resp.StatusCode != http.StatusSeeOther || !slices.Equal(e.oidc.lastScopes, []string{"kc-admin-api"}) {
		t.Fatalf("step-up: %d, scopes %v", resp.StatusCode, e.oidc.lastScopes)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	if resp.Header.Get("Location") != "/transfer?again=1" {
		t.Fatalf("callback: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, page := b.get("/transfer?again=1"); resp.StatusCode != http.StatusOK || !strings.Contains(page, "Valitse toiminto uudelleen") {
		t.Errorf("page after the step-up: %d", resp.StatusCode)
	}

	// The session's own tokens stay as they were and go to the apps; the admin API's token goes only to Keycloak.
	b.get("/summary/contracts")
	if e.sums.token != "at" {
		t.Errorf("the session's token was replaced: %q", e.sums.token)
	}
	resp, body := b.post("/transfer/export", url.Values{"csrf": {csrf}, "passphrase": {"long enough pass"}, "passphrase2": {"long enough pass"}})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Disposition") == "" {
		t.Fatalf("export: %d %s", resp.StatusCode, body)
	}
	if !e.apps.tokens["Bearer at"] || e.apps.tokens["Bearer admin-at"] || len(e.apps.tokens) != 1 {
		t.Errorf("tokens the apps got: %v", e.apps.tokens)
	}

	// The admin API's tokens are refreshed with their own refresh token.
	e.oidc.tokens.Expiry = time.Now().Add(10 * time.Second)
	b2 := e.browser()
	b2.signIn("/")
	b2.adminAPI()
	e.oidc.tokens.Expiry = time.Now().Add(5 * time.Minute)
	if resp, _ := b2.get("/transfer"); resp.StatusCode != http.StatusOK || e.oidc.adminRefreshes != 1 {
		t.Errorf("refresh: %d, %d admin refreshes", resp.StatusCode, e.oidc.adminRefreshes)
	}
}

func TestTransferAdminAPIRefused(t *testing.T) {
	e := newTransferEnv(t)
	// An installation whose dashboard client lacks the optional client scope kc-admin-api (no upgrade.sh yet).
	e.oidc.noAdminAPI = true
	b := e.browser()
	b.signIn("/")
	resp, _ := b.get("/transfer")
	loc, _ := url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	if resp.Header.Get("Location") != "/transfer?error=adminapi" {
		t.Fatalf("callback without the scope: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, page := b.get("/transfer?error=adminapi")
	if resp.StatusCode != http.StatusOK || !strings.Contains(page, "keycloak/upgrade.sh") || !strings.Contains(page, "ei sallinut käyttäjien hallintaa") {
		t.Errorf("refused page: %d", resp.StatusCode)
	}
	resp, page = b.getIn("en", "/transfer?error=adminapi")
	if !strings.Contains(page, "The sign-in service did not allow user management") {
		t.Error("English message")
	}

	// Keycloak may also refuse the scope at once (invalid_scope).
	e.oidc.noAdminAPI = false
	resp, _ = b.get("/transfer")
	loc, _ = url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?error=invalid_scope&state=" + url.QueryEscape(loc.Query().Get("state")))
	if resp.Header.Get("Location") != "/transfer?error=adminapi" {
		t.Errorf("invalid_scope: %q", resp.Header.Get("Location"))
	}
	resp, _ = b.get("/transfer")
	loc, _ = url.Parse(resp.Header.Get("Location"))
	resp, _ = b.get("/auth/oidc/callback?error=access_denied&state=" + url.QueryEscape(loc.Query().Get("state")))
	if resp.Header.Get("Location") != "/transfer?error=signin" {
		t.Errorf("other error: %q", resp.Header.Get("Location"))
	}
	if len(e.kc.Requests) != 0 {
		t.Errorf("Keycloak asked without the admin API's token: %v", e.kc.Requests)
	}
	// Another person at the sign-in service.
	resp, _ = b.get("/transfer")
	loc, _ = url.Parse(resp.Header.Get("Location"))
	e.oidc.tokens.Subject = "sub-other"
	resp, _ = b.get("/auth/oidc/callback?code=good&state=" + url.QueryEscape(loc.Query().Get("state")))
	e.oidc.tokens.Subject = "sub-1"
	if resp.Header.Get("Location") != "/transfer?error=person" {
		t.Errorf("another person: %q", resp.Header.Get("Location"))
	}
}

// The apps' count keys are shown in the page's language, without zeros, with app-specific names where needed.
func TestCountsText(t *testing.T) {
	m := map[string]int{"checklists": 1, "categories": 6, "comments": 0, "templates": 2, "somethingNew": 3}
	for _, c := range []struct{ lang, app, want string }{
		{"fi", "business-checklists", "kategoriat 6, somethingNew 3, tarkistuslistapohjat 2, tarkistuslistat 1"},
		{"en", "business-checklists", "categories 6, checklist templates 2, checklists 1, somethingNew 3"},
		{"fi", "contract-reminder", "kategoriat 6, pohjat 2, somethingNew 3, tarkistuslistat 1"},
	} {
		if got := countsText(c.lang, c.app, m); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.lang, c.app, got, c.want)
		}
	}
	if got := countsText("fi", "office-booking", map[string]int{"bookings": 0}); got != "ei tietueita" {
		t.Errorf("all zero: %q", got)
	}
	if got := countsText("en", "office-booking", nil); got != "no records" {
		t.Errorf("none: %q", got)
	}
	if _, d := appReason("fi", "office-booking", &transfer.NotEmptyError{Blocking: map[string]int{"bookings": 2, "series": 0}}); d != "varaukset 2" {
		t.Errorf("blocking: %q", d)
	}

	// Every key of the seventeen server apps has a name in both languages.
	keys := map[string][]string{
		"cashflow-planner":        {"actuals", "categories", "items", "scenarios"},
		"equipment-checkout":      {"auditEvents", "borrowers", "categories", "equipment", "loans", "reminderDeliveries"},
		"handover-log":            {"amendments", "auditEntries", "followUps", "handovers", "teams", "templates", "workAreas"},
		"business-checklists":     {"categories", "checklists", "comments", "schedules", "templates"},
		"meeting-minutes":         {"actionItems", "decisions", "meetings", "templates"},
		"office-booking":          {"bookings", "equipment", "resources", "series", "unavailablePeriods"},
		"contract-reminder":       {"categories", "contractDocuments", "contracts", "partners", "reminderDeliveries"},
		"document-expiry-tracker": {"categories", "documents", "reminderDeliveries", "renewals"},
		"employee-onboarding":     {"planStages", "planTasks", "plans", "templateStages", "templateTasks", "templates"},
		"quotation-calculator":    {"customers", "quotations"},
		"business-calendar":       {"activities", "categories", "persons", "templates"},
		"price-list-builder":      {"priceLists", "templates"},
		"staff-manager":           {"absenceTypes", "absences", "balanceEntries", "employees", "employments", "teams"},
		"timesheet":               {"customers", "entries", "projects", "teams", "weeks"},
		"customer-management":     {"activities", "auditEvents", "categories", "contacts", "customerTags", "customers", "distinctions", "references", "tags"},
		"project-management":      {"costs", "links", "members", "milestones", "notes", "projects", "tasks"},
		"invoicing":               {"customers", "invoices", "payments"},
	}
	for _, m := range modules.All {
		if _, ok := keys[m.Repo]; m.IsServer() && !ok {
			t.Errorf("%s: its export's kinds are not checked here", m.Repo)
		}
	}
	for app, ks := range keys {
		for _, k := range ks {
			own, shared := "count."+app+"."+k, "count."+k
			if i18n.T("en", own) == own && i18n.T("en", shared) == shared {
				t.Errorf("%s %s: no name", app, k)
			}
			if countLabel("fi", app, k) == countLabel("en", app, k) {
				t.Errorf("%s %s: no Finnish name", app, k)
			}
		}
	}
}
