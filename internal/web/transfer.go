package web

import (
	"bytes"
	"cmp"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/layout"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
	"github.com/JSP-IT/jsp-business-suite/internal/notify"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
	"github.com/JSP-IT/jsp-business-suite/internal/transfer"
)

const (
	// maxUpload bounds the uploaded file; the form's other fields add a little.
	maxUpload = 200 << 20
	// pendingTTL is how long a checked package waits for the administrator's confirmation.
	pendingImportTTL = 15 * time.Minute
	// transferDeadline is how long an export or an import may take, including the upload and the download.
	transferDeadline = 30 * time.Minute
)

// TransferApps talks to the apps' export and import endpoints; tests may replace it.
type TransferApps interface {
	Export(ctx context.Context, baseURL, appID, token, lang string) (*transfer.Export, error)
	Status(ctx context.Context, baseURL, appID, token, lang string) (*transfer.Status, error)
	Import(ctx context.Context, baseURL, appID, token, lang, exportID string, document json.RawMessage,
		rewrites []transfer.Rewrite) (*transfer.ImportResult, error)
}

// pendingImports keeps each session's checked package, in memory only, until the administrator confirms the import.
type pendingImports struct {
	mu sync.Mutex
	m  map[string]*pendingImport // by session id
}

type pendingImport struct {
	token   string
	pkg     *transfer.Package
	created time.Time
}

// put keeps the package for the session, replacing an earlier one, and returns the token of the confirmation form.
func (p *pendingImports) put(sessionID string, pkg *transfer.Package, now time.Time) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweepLocked(now)
	if p.m == nil {
		p.m = map[string]*pendingImport{}
	}
	tok := auth.Token()
	p.m[sessionID] = &pendingImport{token: tok, pkg: pkg, created: now}
	return tok
}

// get returns the session's package when the token matches and the package has not expired.
func (p *pendingImports) get(sessionID, token string, now time.Time) (*transfer.Package, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweepLocked(now)
	e, ok := p.m[sessionID]
	if !ok || token == "" || subtle.ConstantTimeCompare([]byte(e.token), []byte(token)) != 1 {
		return nil, false
	}
	return e.pkg, true
}

func (p *pendingImports) drop(sessionID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.m, sessionID)
}

func (p *pendingImports) sweepLocked(now time.Time) {
	for id, e := range p.m {
		if now.Sub(e.created) > pendingImportTTL {
			delete(p.m, id)
		}
	}
}

func (p *pendingImports) len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.m)
}

// transferAdmin returns the session and tokens of a suite administrator, or answers the request itself.
func (s *Server) transferAdmin(w http.ResponseWriter, r *http.Request) (*auth.Session, *auth.Tokens, bool) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return nil, nil, false
	}
	if !t.HasRoleNamed(s.cfg.ClientID, "admin") {
		s.errorPage(w, r, http.StatusForbidden, "transfer.admins_only")
		return nil, nil, false
	}
	return sess, t, true
}

// tokenSource gives the session's current access token, refreshing it when it is about to expire. Calls are
// serialized, because the sign-in service accepts each refresh token once.
func (s *Server) tokenSource(sess *auth.Session) func(context.Context) (string, error) {
	var mu sync.Mutex
	return func(ctx context.Context) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		t := s.tokens(ctx, sess)
		if t == nil {
			return "", errors.New("the session has no tokens")
		}
		return t.AccessToken, nil
	}
}

// adminAPIScope is Keycloak's client scope that puts the admin API's address in the access token's audience. The
// admin API refuses tokens without it, so the export and import get such tokens through a second sign-in, and keep
// them apart from the session's own tokens, which go to the apps.
const adminAPIScope = "kc-admin-api"

// errNoAdminToken means the session has no usable tokens for the Keycloak admin API.
var errNoAdminToken = errors.New("no tokens for the Keycloak admin API")

// adminTokens returns the session's tokens for the Keycloak admin API, refreshing them with their own refresh token
// when the access token is about to expire. It returns nil (and forgets them) when they cannot be used.
func (s *Server) adminTokens(ctx context.Context, sess *auth.Session) *auth.Tokens {
	t := sess.AdminTokens()
	if t == nil {
		return nil
	}
	if time.Until(t.Expiry) > 30*time.Second {
		return t
	}
	defer sess.Renewing()()
	if t = sess.AdminTokens(); t == nil || time.Until(t.Expiry) > 30*time.Second {
		return t
	}
	if t.RefreshToken == "" {
		sess.SetAdminTokens(nil)
		return nil
	}
	rctx, cancel := renewal(ctx)
	defer cancel()
	nt, err := s.oidc.Refresh(rctx, t.RefreshToken)
	if err != nil || !nt.HasScope(adminAPIScope) || nt.Subject != t.Subject {
		s.log.Info("admin API token refresh failed", "err", err)
		sess.SetAdminTokens(nil)
		return nil
	}
	sess.SetAdminTokens(nt)
	return nt
}

// adminTokenSource gives the admin API's access token; calls are serialized like tokenSource's.
func (s *Server) adminTokenSource(sess *auth.Session) func(context.Context) (string, error) {
	var mu sync.Mutex
	return func(ctx context.Context) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		t := s.adminTokens(ctx, sess)
		if t == nil {
			return "", errNoAdminToken
		}
		return t.AccessToken, nil
	}
}

// keycloakAdmin talks to the Keycloak admin API with the session's admin API tokens only.
func (s *Server) keycloakAdmin(sess *auth.Session) *transfer.KeycloakAdmin {
	return &transfer.KeycloakAdmin{Base: s.kcBase, Realm: s.kcRealm, HTTP: s.kcHTTP, Token: s.adminTokenSource(sess)}
}

// adminAPIStart sends the browser through the sign-in service for tokens with the scope kc-admin-api. With the
// person's single sign-on session at Keycloak this asks nothing; the browser comes back to next.
func (s *Server) adminAPIStart(w http.ResponseWriter, r *http.Request, t *auth.Tokens, next string) {
	p := auth.Pending{State: auth.Token(), Nonce: auth.Token(), Verifier: auth.Token() + auth.Token(), Next: localPath(next),
		Purpose: auth.PurposeAdminAPI, Subject: t.Subject}
	target, err := s.oidc.AuthCodeURL(r.Context(), p.State, p.Nonce, p.Verifier, adminAPIScope)
	if err != nil {
		s.log.Warn("sign-in provider not reachable", "err", err)
		s.errorPage(w, r, http.StatusServiceUnavailable, "error.provider_down")
		return
	}
	if !s.sessions.Begin(p) {
		s.errorPage(w, r, http.StatusServiceUnavailable, "error.provider_down")
		return
	}
	s.setCookie(w, s.stateCookieName(), p.State, 600, http.SameSiteLaxMode)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// adminAPIFinish keeps the admin API tokens in the session, if they are the signed-in administrator's and carry the
// scope.
func (s *Server) adminAPIFinish(w http.ResponseWriter, r *http.Request, p auth.Pending, t *auth.Tokens) {
	sess, ok := s.session(r)
	var current *auth.Tokens
	if ok {
		current = sess.Tokens()
	}
	switch {
	case current == nil:
		// The session ended while the person was at the sign-in service.
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape("/transfer"), http.StatusSeeOther)
	case t.Subject != current.Subject || t.Subject != p.Subject:
		s.log.Warn("admin API tokens refused: another person is signed in at the sign-in service", "subject", current.Subject)
		http.Redirect(w, r, "/transfer?error=person", http.StatusSeeOther)
	case !t.HasRoleNamed(s.cfg.ClientID, "admin"):
		s.errorPage(w, r, http.StatusForbidden, "transfer.admins_only")
	case !t.HasScope(adminAPIScope):
		s.log.Warn("the sign-in service did not give the scope kc-admin-api; " +
			"the dashboard's client needs the optional client scope kc-admin-api (keycloak/upgrade.sh)")
		http.Redirect(w, r, "/transfer?error=adminapi", http.StatusSeeOther)
	default:
		sess.SetAdminTokens(t)
		http.Redirect(w, r, p.Next, http.StatusSeeOther)
	}
}

// needAdminAPI tells whether the session lacks admin API tokens; it then sends a POST back to the page, which gets
// them, with a note to choose the action again.
func (s *Server) needAdminAPI(w http.ResponseWriter, r *http.Request, sess *auth.Session) bool {
	if s.adminTokens(r.Context(), sess) != nil {
		return false
	}
	http.Redirect(w, r, "/transfer?again=1", http.StatusSeeOther)
	return true
}

// transferProblems are the notices of the page by its error parameter.
var transferProblems = map[string]string{
	"adminapi": "transfer.no_admin_api",
	"signin":   "transfer.admin_signin_failed",
	"person":   "transfer.wrong_person",
}

// serverModules are the enabled server apps, in the suite's order.
func (s *Server) serverModules() []config.Enabled {
	var out []config.Enabled
	for _, m := range s.cfg.Modules {
		if m.Kind == modules.Server {
			out = append(out, m)
		}
	}
	return out
}

// extendDeadlines lets a long export or import finish: the server's own timeouts are short.
func extendDeadlines(w http.ResponseWriter) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(transferDeadline))
	_ = rc.SetWriteDeadline(time.Now().Add(transferDeadline))
}

// countsText writes an app's numbers of records in the page's language, such as "contracts 18, partners 9", in the
// order of the kinds' names and without the kinds it has none of. The apps name the kinds by their own keys
// (counts in the export, imported and blocking in the import), and the texts are count.<app>.<key> where one app
// means something of its own by a key, else count.<key>; a key without a text is shown as it is.
func countsText(lang, app string, m map[string]int) string {
	type part struct {
		label string
		n     int
	}
	var parts []part
	for k, n := range m {
		if n > 0 {
			parts = append(parts, part{countLabel(lang, app, k), n})
		}
	}
	if len(parts) == 0 {
		return i18n.T(lang, "transfer.no_records")
	}
	slices.SortFunc(parts, func(a, b part) int { return cmp.Or(strings.Compare(a.label, b.label), a.n-b.n) })
	texts := make([]string, len(parts))
	for i, p := range parts {
		texts[i] = fmt.Sprintf("%s %d", p.label, p.n)
	}
	return strings.Join(texts, ", ")
}

// countLabel is the name of a kind of an app's records in lang.
func countLabel(lang, app, kind string) string {
	for _, key := range []string{"count." + app + "." + kind, "count." + kind} {
		if s := i18n.T(lang, key); s != key {
			return s
		}
	}
	return kind
}

// appReason is the page's short reason for an app's error.
func appReason(lang, app string, err error) (key, detail string) {
	var ne *transfer.NotEmptyError
	var re *transfer.RejectedError
	switch {
	case errors.As(err, &ne):
		return "transfer.reason_not_empty", countsText(lang, app, ne.Blocking)
	case errors.As(err, &re) && re.Code == "unsupported_format":
		return "transfer.reason_format", ""
	case errors.As(err, &re):
		return "transfer.reason_invalid_document", re.Detail
	case errors.Is(err, transfer.ErrNotSupported):
		return "transfer.reason_unsupported", ""
	case errors.Is(err, transfer.ErrForbidden):
		return "transfer.reason_forbidden", ""
	case errors.Is(err, transfer.ErrAppTooLarge):
		return "transfer.reason_too_large", ""
	case errors.Is(err, transfer.ErrInvalid):
		return "transfer.reason_invalid", ""
	}
	return "transfer.reason_unavailable", ""
}

// keycloakReason is the page's short reason for an error of the sign-in service.
func keycloakReason(err error) string {
	if errors.Is(err, errNoAdminToken) {
		return "transfer.reason_keycloak_signin"
	}
	if errors.Is(err, transfer.ErrKeycloakForbidden) {
		return "transfer.reason_keycloak_forbidden"
	}
	return "transfer.reason_keycloak_unavailable"
}

// transferPage shows the export and import forms. It first gets the tokens for the Keycloak admin API, unless the
// sign-in service has just refused them.
func (s *Server) transferPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.transferAdmin(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	problem := transferProblems[q.Get("error")]
	if problem == "" && s.adminTokens(r.Context(), sess) == nil {
		s.adminAPIStart(w, r, t, r.URL.RequestURI())
		return
	}
	if problem == "" && q.Get("again") == "1" {
		problem = "transfer.again"
	}
	s.renderTransfer(w, r, http.StatusOK, sess, problem, nil)
}

func (s *Server) renderTransfer(w http.ResponseWriter, r *http.Request, status int, sess *auth.Session, problem string, rows []exportRow) {
	s.render(w, r, status, "transfer", map[string]any{
		"Session": sess, "Problem": problem, "ExportRows": rows, "MinPassphrase": transfer.MinPassphrase,
		"MaxUploadMB": maxUpload >> 20,
	})
}

// exportRow is one part of an export that did not succeed as a whole.
type exportRow struct {
	ID, Name, Monogram string
	OK                 bool
	Reason, Detail     string
	Counts             string
}

// transferExport gathers every app's export, the people of Keycloak and the dashboard's layouts into one package
// and sends it encrypted. If any part fails, there is no file.
func (s *Server) transferExport(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.transferAdmin(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	if s.needAdminAPI(w, r, sess) {
		return
	}
	pass := r.PostFormValue("passphrase")
	switch {
	case !transfer.CheckPassphrase(pass):
		s.renderTransfer(w, r, http.StatusBadRequest, sess, "transfer.passphrase_short", nil)
		return
	case pass != r.PostFormValue("passphrase2"):
		s.renderTransfer(w, r, http.StatusBadRequest, sess, "transfer.passphrase_mismatch", nil)
		return
	}
	extendDeadlines(w)
	ctx, lang := r.Context(), s.lang(r)
	mods := s.serverModules()
	exports := make([]*transfer.Export, len(mods))
	rows := make([]exportRow, len(mods)+1)
	var users []transfer.User
	var emails map[string]string
	var wg sync.WaitGroup
	kc := s.keycloakAdmin(sess)
	wg.Go(func() {
		var err error
		users, emails, err = kc.ExportUsers(ctx)
		rows[0] = exportRow{ID: "keycloak", Name: i18n.T(lang, "transfer.users"), Monogram: "ID", OK: err == nil}
		if err != nil {
			s.log.Warn("export: reading the users failed", "err", err)
			rows[0].Reason = keycloakReason(err)
		} else {
			rows[0].Counts = i18n.T(lang, "transfer.users_count", len(users))
		}
	})
	for i, m := range mods {
		wg.Go(func() {
			ex, err := s.transferApps.Export(ctx, m.InternalURL, m.Repo, t.AccessToken, lang)
			row := exportRow{ID: m.ID, Name: m.In(lang).Name, Monogram: m.Monogram, OK: err == nil}
			if err != nil {
				s.log.Warn("export failed", "module", m.ID, "err", err)
				row.Reason, row.Detail = appReason(lang, m.Repo, err)
			} else {
				row.Counts = countsText(lang, m.Repo, ex.Counts)
				exports[i] = ex
			}
			rows[i+1] = row
		})
	}
	wg.Wait()
	if slices.ContainsFunc(rows, func(r exportRow) bool { return !r.OK }) {
		s.renderTransfer(w, r, http.StatusBadGateway, sess, "transfer.export_failed", rows)
		return
	}

	now := s.now()
	p := &transfer.Package{
		Format: transfer.Format, FormatVersion: transfer.FormatVersion, ExportID: transfer.NewExportID(),
		ExportedAt: now.UTC().Truncate(time.Second), SuiteVersion: s.version,
		Source:   transfer.Source{PortalURL: s.cfg.PublicURL, Apps: map[string]string{}},
		Keycloak: transfer.Keycloak{Realm: s.kcRealm, Users: users},
		Apps:     map[string]json.RawMessage{}, Counts: map[string]map[string]int{},
	}
	for i, m := range mods {
		p.Source.Apps[m.Repo] = m.URL
		p.Apps[m.Repo] = exports[i].Document
		p.Counts[m.Repo] = exports[i].Counts
	}
	var err error
	if p.Portal, err = s.exportPortal(ctx, emails); err != nil {
		s.log.Error("export: reading the dashboard's layouts failed", "err", err)
		s.renderTransfer(w, r, http.StatusInternalServerError, sess, "transfer.export_portal_failed", nil)
		return
	}
	name := "jsp-it-business-suite-" + now.In(s.cfg.TimeZone).Format("2006-01-02") + ".json.gz.age"
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	h.Set("Cache-Control", "no-store")
	if err := transfer.Seal(w, pass, p); err != nil {
		// The download has started: cut it off, so the browser does not keep a broken file as if it were whole.
		s.log.Error("export: writing the file failed", "err", err)
		panic(http.ErrAbortHandler)
	}
	s.log.Info("suite exported", "exportId", p.ExportID, "apps", len(p.Apps), "users", len(users))
}

// exportPortal gathers the dashboard's own data: each person's layout by their email address (from Keycloak, else
// the address saved with the layout), and the default layout.
func (s *Server) exportPortal(ctx context.Context, emails map[string]string) (transfer.Portal, error) {
	out := transfer.Portal{Layouts: []transfer.Layout{}}
	stored, err := s.store.Layouts(ctx)
	if err != nil {
		return out, err
	}
	seen := map[string]bool{}
	for _, l := range stored {
		email := emails[l.Subject]
		if email == "" {
			email = l.Email
		}
		key := strings.ToLower(email)
		if email == "" || seen[key] {
			continue
		}
		seen[key] = true
		out.Layouts = append(out.Layouts, transfer.Layout{Email: email, Layout: layout.Parse(l.Layout).Clean(knownIDs()).JSON()})
	}
	slices.SortFunc(out.Layouts, func(a, b transfer.Layout) int {
		return strings.Compare(strings.ToLower(a.Email), strings.ToLower(b.Email))
	})
	switch b, err := s.store.Setting(ctx, defaultLayoutKey); {
	case err == nil:
		out.DefaultLayout = layout.Parse(b).Clean(knownIDs()).JSON()
	case !errors.Is(err, store.ErrNotFound):
		return out, err
	}
	switch b, err := s.store.Setting(ctx, appSetKey); {
	case err == nil:
		out.AppSet = modules.SetOf(string(b)).ID
	case !errors.Is(err, store.ErrNotFound):
		return out, err
	}
	if out.Messages, err = s.exportMessages(ctx, emails); err != nil {
		return out, err
	}
	if out.Notifications, err = s.exportNotifications(ctx, emails); err != nil {
		return out, err
	}
	return out, nil
}

// maxImportedMarks bounds the notification marks of one person that an import restores.
const maxImportedMarks = 5000

// importMessages replaces the administrators' messages with the package's, when it has some, and restores who
// dismissed them. A message that does not pass the form's checks is left out. It returns the number of messages.
func (s *Server) importMessages(ctx context.Context, in []transfer.Message, subjects map[string]string) int {
	if len(in) == 0 {
		return 0
	}
	var msgs []store.Message
	var dismissals [][]store.Dismissal
	for _, pm := range in {
		m := store.Message{Severity: "info", TextFI: shortText(oneLine(pm.Text["fi"]), maxMessageText),
			TextEN: shortText(oneLine(pm.Text["en"]), maxMessageText), Starts: pm.Starts, Ends: pm.Ends,
			CreatedBy: shortText(oneLine(pm.CreatedBy), 200), CreatedAt: pm.CreatedAt}
		if pm.Severity == "warning" {
			m.Severity = "warning"
		}
		if validLink(pm.Link) {
			m.Link = pm.Link
		}
		if m.TextFI == "" && m.TextEN == "" || m.Starts.IsZero() || !m.Ends.After(m.Starts) {
			s.log.Warn("import: a message was left out: it has no text or no valid time window")
			continue
		}
		var ds []store.Dismissal
		for _, email := range pm.DismissedBy {
			if subject := subjects[strings.ToLower(email)]; subject != "" {
				ds = append(ds, store.Dismissal{Subject: subject, Email: email})
			}
		}
		msgs, dismissals = append(msgs, m), append(dismissals, ds)
	}
	if err := s.store.ReplaceMessages(ctx, msgs, dismissals); err != nil {
		s.log.Error("import: saving the messages failed", "err", err)
		return 0
	}
	return len(msgs)
}

// importNotifications restores each person's notification settings and marks, for the people who are now in
// Keycloak. It returns the number of people.
func (s *Server) importNotifications(ctx context.Context, in []transfer.NotificationPerson, subjects map[string]string) int {
	n := 0
	for _, np := range in {
		subject := subjects[strings.ToLower(np.Email)]
		if subject == "" {
			continue
		}
		p := store.NotificationPerson{Subject: subject, Email: np.Email}
		if prefs := notify.ParsePrefs(np.Settings).Known(knownIDs()); len(np.Settings) > 0 && !prefs.IsZero() {
			p.Prefs = prefs.JSON()
		}
		for _, tm := range np.Marks {
			if len(p.Marks) >= maxImportedMarks {
				break
			}
			if !slices.Contains(knownIDs(), tm.App) || !notify.ValidID(tm.ID) || tm.Time.IsZero() {
				continue
			}
			mk := store.NotificationMark{Module: tm.App, ItemID: tm.ID, ItemTime: tm.Time.UTC().Truncate(time.Second),
				ReadAt: tm.Read.UTC().Truncate(time.Second)}
			if tm.Dismissed != nil && !tm.Dismissed.IsZero() {
				mk.DismissedAt = tm.Dismissed.UTC().Truncate(time.Second)
			}
			if mk.ReadAt.IsZero() {
				mk.ReadAt = mk.DismissedAt
			}
			if mk.ReadAt.IsZero() {
				continue
			}
			p.Marks = append(p.Marks, mk)
		}
		if p.Prefs == nil && len(p.Marks) == 0 {
			continue
		}
		if err := s.store.ReplaceNotificationPerson(ctx, p); err != nil {
			s.log.Error("import: saving notification settings failed", "err", err)
			continue
		}
		n++
	}
	return n
}

// emailOf is a person's email address: from Keycloak, else the one saved with their data.
func emailOf(emails map[string]string, subject, saved string) string {
	if email := emails[subject]; email != "" {
		return email
	}
	return saved
}

// exportMessages gathers the administrators' messages, with the people who dismissed each.
func (s *Server) exportMessages(ctx context.Context, emails map[string]string) ([]transfer.Message, error) {
	msgs, err := s.store.Messages(ctx)
	if err != nil {
		return nil, err
	}
	dismissals, err := s.store.Dismissals(ctx)
	if err != nil {
		return nil, err
	}
	by := map[int64][]string{}
	for _, d := range dismissals {
		if email := emailOf(emails, d.Subject, d.Email); email != "" {
			by[d.MessageID] = append(by[d.MessageID], email)
		}
	}
	var out []transfer.Message
	for _, m := range msgs {
		pm := transfer.Message{Severity: m.Severity, Text: map[string]string{}, Link: m.Link, Starts: m.Starts.UTC(), Ends: m.Ends.UTC(),
			CreatedBy: m.CreatedBy, CreatedAt: m.CreatedAt.UTC(), DismissedBy: by[m.ID]}
		if m.TextFI != "" {
			pm.Text["fi"] = m.TextFI
		}
		if m.TextEN != "" {
			pm.Text["en"] = m.TextEN
		}
		out = append(out, pm)
	}
	return out, nil
}

// exportNotifications gathers each person's notification settings and marks by their email address.
func (s *Server) exportNotifications(ctx context.Context, emails map[string]string) ([]transfer.NotificationPerson, error) {
	people, err := s.store.NotificationPeople(ctx)
	if err != nil {
		return nil, err
	}
	var out []transfer.NotificationPerson
	seen := map[string]bool{}
	for _, p := range people {
		email := emailOf(emails, p.Subject, p.Email)
		key := strings.ToLower(email)
		if email == "" || seen[key] {
			continue
		}
		seen[key] = true
		np := transfer.NotificationPerson{Email: email}
		if prefs := notify.ParsePrefs(p.Prefs).Known(knownIDs()); len(p.Prefs) > 0 && !prefs.IsZero() {
			np.Settings = prefs.JSON()
		}
		for _, mk := range p.Marks {
			tm := transfer.NotificationMark{App: mk.Module, ID: mk.ItemID, Time: mk.ItemTime.UTC(), Read: mk.ReadAt.UTC()}
			if !mk.DismissedAt.IsZero() {
				d := mk.DismissedAt.UTC()
				tm.Dismissed = &d
			}
			np.Marks = append(np.Marks, tm)
		}
		if np.Settings == nil && len(np.Marks) == 0 {
			continue
		}
		out = append(out, np)
	}
	slices.SortFunc(out, func(a, b transfer.NotificationPerson) int {
		return strings.Compare(strings.ToLower(a.Email), strings.ToLower(b.Email))
	})
	return out, nil
}

// checkRow is one app on the confirmation page.
type checkRow struct {
	ID, AppID, Name, Monogram string
	Module                    config.Enabled
	InFile, Enabled           bool
	Counts                    string
	// State: empty, demo, imported (from this file), not_empty, not_enabled, missing (from the file), unavailable,
	// forbidden, unsupported or format.
	State    string
	Blocking string
	OK       bool
}

// checkView is what the confirmation page shows.
type checkView struct {
	Rows                   []checkRow
	UsersCreate, UsersHere int
	UsersProblem           string
	Layouts                int
	AppSet                 string // the name of the package's app set, if it has one
	CanImport              bool
	Messages               int
	Notifications          int // people with notification settings or marks
}

// moduleOf names an app of the package: an enabled one, else one the suite knows, else by its id.
func (s *Server) moduleOf(appID string) (config.Enabled, bool) {
	for _, m := range s.cfg.Modules {
		if m.Repo == appID && m.Kind == modules.Server {
			return m, true
		}
	}
	for _, m := range modules.All {
		if m.Repo == appID {
			return config.Enabled{Module: m}, false
		}
	}
	return config.Enabled{Module: modules.Module{ID: "other", Repo: appID, Name: appID, Monogram: "?"}}, false
}

// docFormat reads the format of an app's export document.
func docFormat(doc json.RawMessage) (string, int) {
	var head struct {
		Format        string `json:"format"`
		FormatVersion int    `json:"formatVersion"`
	}
	_ = json.Unmarshal(doc, &head)
	return head.Format, head.FormatVersion
}

// importCheck asks every app and Keycloak whether this installation can take the package.
func (s *Server) importCheck(ctx context.Context, sess *auth.Session, p *transfer.Package, lang string) checkView {
	var v checkView
	tokens := s.tokenSource(sess)
	token, _ := tokens(ctx)
	ids := map[string]bool{}
	for id := range p.Apps {
		ids[id] = true
	}
	for _, m := range s.serverModules() {
		ids[m.Repo] = true
	}
	for id := range ids {
		m, enabled := s.moduleOf(id)
		_, inFile := p.Apps[id]
		v.Rows = append(v.Rows, checkRow{ID: m.ID, AppID: id, Name: m.In(lang).Name, Monogram: m.Monogram, Module: m, InFile: inFile,
			Enabled: enabled, Counts: countsText(lang, id, p.Counts[id])})
	}
	order := func(r checkRow) int {
		if i := slices.IndexFunc(modules.All, func(m modules.Module) bool { return m.Repo == r.AppID }); i >= 0 {
			return i
		}
		return len(modules.All)
	}
	slices.SortFunc(v.Rows, func(a, b checkRow) int {
		if c := order(a) - order(b); c != 0 {
			return c
		}
		return strings.Compare(a.AppID, b.AppID)
	})

	var wg sync.WaitGroup
	for i := range v.Rows {
		row := &v.Rows[i]
		if !row.Enabled {
			row.State = "not_enabled"
			continue
		}
		wg.Go(func() {
			st, err := s.transferApps.Status(ctx, row.Module.InternalURL, row.AppID, token, lang)
			switch {
			case errors.Is(err, transfer.ErrNotSupported):
				row.State = "unsupported"
			case errors.Is(err, transfer.ErrForbidden):
				row.State = "forbidden"
			case err != nil:
				s.log.Warn("import status failed", "module", row.ID, "err", err)
				row.State = "unavailable"
			case !row.InFile:
				row.State, row.OK = "missing", true
			case st.ImportedFrom != nil && *st.ImportedFrom == p.ExportID:
				row.State, row.OK = "imported", true
			case !st.Accept(docFormat(p.Apps[row.AppID])):
				row.State = "format"
			case !st.Empty:
				row.State, row.Blocking = "not_empty", countsText(lang, row.AppID, st.Blocking)
			case st.Demo:
				row.State, row.OK = "demo", true
			default:
				row.State, row.OK = "empty", true
			}
		})
	}
	existing, err := s.keycloakAdmin(sess).ExistingByEmail(ctx)
	wg.Wait()
	if err != nil {
		s.log.Warn("import check: reading the users failed", "err", err)
		v.UsersProblem = keycloakReason(err)
	} else {
		seen := map[string]bool{}
		for _, u := range p.Keycloak.Users {
			key := strings.ToLower(strings.TrimSpace(u.Email))
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			if _, ok := existing[key]; ok {
				v.UsersHere++
			} else {
				v.UsersCreate++
			}
		}
	}
	v.Layouts = len(p.Portal.Layouts)
	v.Messages, v.Notifications = len(p.Portal.Messages), len(p.Portal.Notifications)
	if set, ok := modules.SetByID(p.Portal.AppSet); ok {
		v.AppSet = set.Name.In(lang)
	}
	v.CanImport = v.UsersProblem == ""
	for _, r := range v.Rows {
		if r.InFile && !r.OK {
			v.CanImport = false
		}
	}
	return v
}

func (s *Server) renderCheck(w http.ResponseWriter, r *http.Request, status int, sess *auth.Session, p *transfer.Package,
	v checkView, token, problem string) {
	lang := s.lang(r)
	s.render(w, r, status, "transfer_check", map[string]any{
		"Lang": lang, "Session": sess, "View": v, "Token": token, "Problem": problem,
		"ExportedAt": i18n.DateTime(lang, p.ExportedAt.In(s.cfg.TimeZone)), "SourceURL": p.Source.PortalURL,
		"Minutes": int(pendingImportTTL / time.Minute),
	})
}

// readUpload reads the import form: the CSRF token, the passphrase and the file, into memory only.
func readUpload(w http.ResponseWriter, r *http.Request) (csrf, pass string, file []byte, err error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+1<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		return "", "", nil, err
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return csrf, pass, file, nil
		}
		if err != nil {
			return "", "", nil, err
		}
		switch part.FormName() {
		case "csrf", "passphrase":
			b, err := io.ReadAll(io.LimitReader(part, 4<<10))
			if err != nil {
				return "", "", nil, err
			}
			if part.FormName() == "csrf" {
				csrf = string(b)
			} else {
				pass = string(b)
			}
		case "file":
			var buf bytes.Buffer
			if _, err := buf.ReadFrom(io.LimitReader(part, maxUpload+1)); err != nil {
				return "", "", nil, err
			}
			if buf.Len() > maxUpload {
				return "", "", nil, &http.MaxBytesError{Limit: maxUpload}
			}
			file = buf.Bytes()
		}
		part.Close()
	}
}

// transferCheck opens the uploaded package and shows what an import would do. The package then waits in memory
// for the confirmation.
func (s *Server) transferCheck(w http.ResponseWriter, r *http.Request) {
	sess, _, ok := s.transferAdmin(w, r)
	if !ok {
		return
	}
	extendDeadlines(w)
	csrf, pass, file, err := readUpload(w, r)
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		s.renderTransfer(w, r, http.StatusRequestEntityTooLarge, sess, "transfer.file_too_large", nil)
		return
	case err != nil || subtle.ConstantTimeCompare([]byte(csrf), []byte(sess.CSRF)) != 1:
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	case s.needAdminAPI(w, r, sess):
		return
	case len(file) == 0:
		s.renderTransfer(w, r, http.StatusBadRequest, sess, "transfer.no_file", nil)
		return
	}
	p, err := transfer.Open(bytes.NewReader(file), pass)
	if err != nil {
		key := "transfer.not_export"
		switch {
		case errors.Is(err, transfer.ErrPassphrase):
			key = "transfer.wrong_passphrase"
		case errors.Is(err, transfer.ErrNewer):
			key = "transfer.newer_format"
		case errors.Is(err, transfer.ErrTooLarge):
			key = "transfer.file_too_large"
		}
		s.log.Info("import: the file could not be opened", "err", err)
		s.renderTransfer(w, r, http.StatusBadRequest, sess, key, nil)
		return
	}
	v := s.importCheck(r.Context(), sess, p, s.lang(r))
	token := ""
	if v.CanImport {
		token = s.pendingImports.put(sess.ID, p, s.now())
	} else {
		s.pendingImports.drop(sess.ID)
	}
	s.renderCheck(w, r, http.StatusOK, sess, p, v, token, "")
}

// resultRow is one app on the result page.
type resultRow struct {
	ID, Name, Monogram string
	// State: imported, skipped (imported from this file earlier), failed, not_tried or missing (from the file).
	State          string
	Counts         string
	Matched        int
	Created        int
	Reason, Detail string
}

// transferImport runs the checked import: people into Keycloak, each app's data, then the dashboard's layouts.
func (s *Server) transferImport(w http.ResponseWriter, r *http.Request) {
	sess, _, ok := s.transferAdmin(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	p, ok := s.pendingImports.get(sess.ID, r.PostFormValue("token"), s.now())
	if !ok {
		s.renderTransfer(w, r, http.StatusConflict, sess, "transfer.expired", nil)
		return
	}
	if s.needAdminAPI(w, r, sess) {
		// After the sign-in the administrator checks the file again, which replaces this package.
		return
	}
	extendDeadlines(w)
	ctx, lang := r.Context(), s.lang(r)
	// Something may have changed since the check, such as an app that got data of its own.
	v := s.importCheck(ctx, sess, p, lang)
	if !v.CanImport {
		s.pendingImports.drop(sess.ID)
		s.renderCheck(w, r, http.StatusConflict, sess, p, v, "", "transfer.changed")
		return
	}
	s.pendingImports.drop(sess.ID)
	s.log.Info("suite import started", "exportId", p.ExportID, "apps", len(p.Apps), "users", len(p.Keycloak.Users))

	// 1. People.
	users, kcErr := s.keycloakAdmin(sess).ImportUsers(ctx, p.Keycloak.Users)
	data := map[string]any{"Lang": lang, "Session": sess, "Users": users}
	var rows []resultRow
	stopped := kcErr != nil
	if kcErr != nil {
		s.log.Warn("import: creating the users failed", "err", kcErr)
		data["UsersProblem"] = keycloakReason(kcErr)
	}

	// 2. Apps, one at a time, stopping at the first error.
	public := map[string]string{}
	for _, m := range s.serverModules() {
		public[m.Repo] = m.URL
	}
	rewrites := transfer.Rewrites(p.Source, s.cfg.PublicURL, public)
	tokens := s.tokenSource(sess)
	for _, c := range v.Rows {
		row := resultRow{ID: c.ID, Name: c.Name, Monogram: c.Monogram}
		switch {
		case !c.InFile:
			row.State = "missing"
		case c.State == "imported":
			row.State = "skipped"
		case stopped:
			row.State = "not_tried"
		default:
			token, err := tokens(ctx)
			var res *transfer.ImportResult
			if err == nil {
				res, err = s.transferApps.Import(ctx, c.Module.InternalURL, c.AppID, token, lang, p.ExportID, p.Apps[c.AppID], rewrites)
			}
			if err != nil {
				s.log.Warn("import failed", "module", c.ID, "err", err)
				row.State, stopped = "failed", true
				row.Reason, row.Detail = appReason(lang, c.AppID, err)
				data["FailedApp"] = c.Name
				break
			}
			row.State, row.Counts, row.Matched, row.Created = "imported", countsText(lang, c.AppID, res.Imported), res.Users.Matched, res.Users.Created
			s.log.Info("app imported", "module", c.ID, "exportId", p.ExportID)
		}
		rows = append(rows, row)
	}

	// 3. The dashboard's layouts, for the people who are now in Keycloak.
	subjects := map[string]string{}
	for _, u := range users {
		if u.Subject != "" {
			subjects[strings.ToLower(u.Email)] = u.Subject
		}
	}
	restored := 0
	for _, l := range p.Portal.Layouts {
		subject := subjects[strings.ToLower(l.Email)]
		if subject == "" {
			continue
		}
		if err := s.store.SaveLayout(ctx, subject, l.Email, layout.Parse(l.Layout).Clean(knownIDs()).JSON()); err != nil {
			s.log.Error("import: saving a layout failed", "err", err)
			continue
		}
		restored++
	}
	if len(p.Portal.DefaultLayout) > 0 {
		if err := s.store.SaveSetting(ctx, defaultLayoutKey, layout.Parse(p.Portal.DefaultLayout).Clean(knownIDs()).JSON()); err != nil {
			s.log.Error("import: saving the default layout failed", "err", err)
		}
	}
	// The app set, when the package has one this suite knows; an unknown set leaves the setting as it is.
	if _, ok := modules.SetByID(p.Portal.AppSet); ok {
		if err := s.store.SaveSetting(ctx, appSetKey, []byte(p.Portal.AppSet)); err != nil {
			s.log.Error("import: saving the app set failed", "err", err)
		}
	} else if p.Portal.AppSet != "" {
		s.log.Warn("import: the package's app set is not known to this suite; it was left out", "set", p.Portal.AppSet)
	}
	// The administrators' messages, when the package has some, and each person's notification settings and marks.
	data["Messages"] = s.importMessages(ctx, p.Portal.Messages, subjects)
	data["Notifications"] = s.importNotifications(ctx, p.Portal.Notifications, subjects)
	s.noticeCache.forget("")
	s.calendars.forgetAll()
	// Every person's numbers and day may have changed.
	s.cache.Forget("")
	s.feedCache.forget("")
	s.log.Info("suite import finished", "exportId", p.ExportID, "complete", !stopped)

	var created, existing, problems []transfer.UserResult
	for _, u := range users {
		switch {
		case u.Created:
			created = append(created, u)
		case u.Problem == "":
			existing = append(existing, u)
		}
		if u.Problem != "" || len(u.MissingGroups) > 0 || len(u.NotGranted) > 0 {
			problems = append(problems, u)
		}
	}
	data["Rows"], data["Complete"], data["Layouts"] = rows, !stopped, restored
	data["Created"], data["Existing"], data["Problems"] = created, existing, problems
	status := http.StatusOK
	if stopped {
		status = http.StatusBadGateway
	}
	s.render(w, r, status, "transfer_result", data)
}
