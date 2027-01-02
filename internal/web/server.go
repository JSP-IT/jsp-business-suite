// Package web serves the suite dashboard: server-rendered pages, plus a small script that loads each app's
// numbers after the page has appeared. Every page works without JavaScript; the numbers then load as links.
package web

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
	"github.com/JSP-IT/jsp-business-suite/internal/notify"
	"github.com/JSP-IT/jsp-business-suite/internal/releases"
	"github.com/JSP-IT/jsp-business-suite/internal/seal"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
	"github.com/JSP-IT/jsp-business-suite/internal/summary"
	"github.com/JSP-IT/jsp-business-suite/internal/transfer"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// OIDC is what the server needs from the sign-in provider; tests replace it.
type OIDC interface {
	AuthCodeURL(ctx context.Context, state, nonce, verifier string, extraScopes ...string) (string, error)
	Exchange(ctx context.Context, code, verifier, nonce string) (*auth.Tokens, error)
	Refresh(ctx context.Context, refreshToken string) (*auth.Tokens, error)
	Revoke(ctx context.Context, refreshToken string) error
	LogoutURL(ctx context.Context, idToken, postLogout string) string
	// VerifyLogout checks the logout token that the provider sends when a person signs out in any of the apps.
	VerifyLogout(ctx context.Context, raw string) (*auth.SignedOut, error)
	// VerifyAccess checks the person's access token that an app's suite bar sends.
	VerifyAccess(ctx context.Context, raw string) (*auth.Tokens, error)
}

// Summaries fetches an app's numbers; tests replace it.
type Summaries interface {
	Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string) (*summary.Summary, error)
}

// Server handles HTTP requests.
type Server struct {
	cfg       config.Config
	oidc      OIDC
	sessions  *auth.Store
	summaries Summaries
	cache     *summary.Cache
	feeds     Feeds
	demos     Demos
	agendas   Agendas
	feedCache *feedCache
	calendars *calendars
	sealer    *seal.Sealer
	store     *store.Store
	pages     map[string]*template.Template
	log       *slog.Logger
	version   string
	csp       string
	now       func() time.Time

	// Notifications from the apps, kept for a short time per person.
	notices     Notices
	noticeCache *ttlCache[noticeSet]

	// Export and import: the apps' endpoints, the Keycloak admin API (with the administrator's own token) and the
	// checked packages that wait for confirmation.
	transferApps    TransferApps
	kcBase, kcRealm string
	kcHTTP          *http.Client
	pendingImports  *pendingImports

	// The latest releases of the desktop and mobile apps, for the download page.
	releases *releases.Cache
}

// New builds a server.
func New(cfg config.Config, o OIDC, sessions *auth.Store, s Summaries, f Feeds, d Demos, a Agendas, st *store.Store, log *slog.Logger,
	version string) (*Server, error) {
	if cfg.TimeZone == nil {
		cfg.TimeZone = time.UTC
	}
	// The calendar subscriptions' secrets are sealed with a key from the client secret, which only the portal and
	// Keycloak know.
	sealer, err := seal.New(cfg.ClientSecret)
	if err != nil {
		return nil, err
	}
	srv := &Server{cfg: cfg, oidc: o, sessions: sessions, summaries: s, log: log, version: version,
		cache: &summary.Cache{TTL: cfg.SummaryTTL}, feeds: f, demos: d, agendas: a, feedCache: &feedCache{ttl: cfg.SummaryTTL},
		calendars: newCalendars(), sealer: sealer, store: st, now: time.Now, noticeCache: &ttlCache[noticeSet]{ttl: cfg.SummaryTTL},
		notices: &notify.Client{HTTP: &http.Client{Timeout: 15 * time.Second}, Timeout: 4 * time.Second}, kcHTTP: &http.Client{},
		// No client-wide timeout: an export may take minutes; each request has its own.
		transferApps: &transfer.Apps{HTTP: &http.Client{}}, pendingImports: &pendingImports{}}
	srv.kcBase, srv.kcRealm, _ = transfer.AdminBase(cfg.Issuer)
	srv.releases = &releases.Cache{Log: log}
	if st != nil {
		srv.releases.Store = st
	}
	if cfg.ReleaseCheck {
		srv.releases.Fetcher = &releases.Client{UserAgent: "JSP-IT-Business-Suite/" + version, HTTP: &http.Client{
			Timeout: 10 * time.Second,
			// GitHub answers from its own API host; a redirect elsewhere is not followed.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 || req.URL.Scheme+"://"+req.URL.Host != releases.DefaultAPI {
					return http.ErrUseLastResponse
				}
				return nil
			},
		}}
	}
	if err := srv.parseTemplates(); err != nil {
		return nil, err
	}
	formAction := "'self'"
	if u, err := url.Parse(cfg.Issuer); err == nil {
		formAction += " " + u.Scheme + "://" + u.Host
	}
	srv.csp = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; " +
		"form-action " + formAction + "; frame-ancestors 'none'; base-uri 'none'"
	return srv, nil
}

func (s *Server) cookieName() string {
	if s.cfg.CookieSecure {
		return "__Host-suite_session"
	}
	return "suite_session"
}

func (s *Server) stateCookieName() string {
	if s.cfg.CookieSecure {
		return "__Host-suite_signin"
	}
	return "suite_signin"
}

// Handler returns the routes wrapped in the common middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(http.FileServer(http.FS(static)))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /auth/login", s.login)
	mux.HandleFunc("GET /auth/oidc/callback", s.callback)
	mux.HandleFunc("POST /auth/logout", s.logout)
	mux.HandleFunc("POST /auth/oidc/backchannel-logout", s.backchannelLogout)
	mux.HandleFunc("GET /language", s.language)
	mux.HandleFunc("GET /summary/{module}", s.summary)
	mux.HandleFunc("GET /feed", s.feedFragment)
	mux.HandleFunc("GET /today", s.todayPage)
	mux.HandleFunc("GET /customize", s.customize)
	mux.HandleFunc("POST /customize", s.customizePost)
	mux.HandleFunc("GET /setup", s.setupPage)
	mux.HandleFunc("PUT /settings/app-set", s.appSetSave)
	mux.HandleFunc("POST /settings/app-set", s.appSetSave)
	mux.HandleFunc("GET /demo", s.demoPage)
	mux.HandleFunc("POST /demo", s.demoPost)
	mux.HandleFunc("GET /transfer", s.transferPage)
	mux.HandleFunc("POST /transfer/export", s.transferExport)
	mux.HandleFunc("POST /transfer/check", s.transferCheck)
	mux.HandleFunc("POST /transfer/import", s.transferImport)
	mux.HandleFunc("GET /calendar", s.calendarPage)
	mux.HandleFunc("POST /calendar", s.calendarPost)
	mux.HandleFunc("GET /calendar/{file}", s.calendarFeed)
	mux.HandleFunc("GET /notifications", s.notificationsPage)
	mux.HandleFunc("POST /notifications", s.notificationsPost)
	mux.HandleFunc("GET /notifications/count", s.notificationsCount)
	mux.HandleFunc("GET /notifications/open", s.notificationOpen)
	mux.HandleFunc("GET /notifications/settings", s.notifySettingsPage)
	mux.HandleFunc("POST /notifications/settings", s.notifySettingsPost)
	mux.HandleFunc("GET /downloads/{module}", s.downloadPage)
	mux.HandleFunc("GET /apps", s.appsPage)
	mux.HandleFunc("GET /messages", s.messagesPage)
	mux.HandleFunc("POST /messages", s.messagesPost)
	mux.HandleFunc("POST /messages/{id}/dismiss", s.messageDismiss)
	// For the apps' suite bars: the person's own access token, and CORS for the suite's own app addresses.
	mux.HandleFunc("GET /api/suite-bar", s.suiteBar)
	mux.HandleFunc("OPTIONS /api/suite-bar", s.suiteBarPreflight)
	mux.HandleFunc("PUT /api/suite-bar/language", s.suiteBarLanguage)
	mux.HandleFunc("OPTIONS /api/suite-bar/language", s.suiteBarPreflight)
	mux.HandleFunc("POST /api/suite-bar/messages/{id}/dismiss", s.suiteBarDismiss)
	mux.HandleFunc("OPTIONS /api/suite-bar/messages/{id}/dismiss", s.suiteBarPreflight)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.errorPage(w, r, http.StatusNotFound, "error.not_found")
	})
	return s.headers(mux)
}

func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", s.csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.cfg.CookieSecure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) session(r *http.Request) (*auth.Session, bool) {
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return nil, false
	}
	return s.sessions.Get(c.Value)
}

// tokens returns the session's tokens, refreshing them when the access token is about to expire. It returns
// nil when the session can no longer get tokens.
func (s *Server) tokens(ctx context.Context, sess *auth.Session) *auth.Tokens {
	t := sess.Tokens()
	if t == nil {
		return nil
	}
	if time.Until(t.Expiry) > 30*time.Second {
		return t
	}
	// Pages of several tabs and the bars of the apps ask at the same time. The first one refreshes, and the others take its tokens.
	defer sess.Renewing()()
	if t = sess.Tokens(); time.Until(t.Expiry) > 30*time.Second {
		return t
	}
	if t.RefreshToken == "" {
		return nil
	}
	rctx, cancel := renewal(ctx)
	defer cancel()
	nt, err := s.oidc.Refresh(rctx, t.RefreshToken)
	if err != nil {
		s.log.Info("token refresh failed", "err", err)
		return nil
	}
	sess.SetTokens(nt)
	return sess.Tokens()
}

// renewal is the context of a refresh. It goes on when the browser has left the page: the old refresh token may already be
// used, and the new one would be lost.
func renewal(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
}

func (s *Server) setCookie(w http.ResponseWriter, name, value string, maxAge int, sameSite http.SameSite) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		Secure: s.cfg.CookieSecure, SameSite: sameSite})
}

// localPath accepts only a path on this site.
func localPath(next string) string {
	if isLocalURL(next) {
		return next
	}
	return "/"
}

// isLocalURL tells whether next is a path on this server. Browsers read a backslash as a slash and leave tabs and line
// breaks out of an address, so "/\host" and "/\t/host" would both mean "//host".
func isLocalURL(next string) bool {
	if next == "" || next[0] != '/' || len(next) > 1 && (next[1] == '/' || next[1] == '\\') {
		return false
	}
	return !strings.Contains(next, "\\") && !strings.ContainsFunc(next, unicode.IsControl)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	p := auth.Pending{State: auth.Token(), Nonce: auth.Token(), Verifier: auth.Token() + auth.Token(),
		Next: localPath(r.URL.Query().Get("next")), Retry: r.URL.Query().Get("retry") == "1"}
	target, err := s.oidc.AuthCodeURL(r.Context(), p.State, p.Nonce, p.Verifier)
	if err != nil {
		s.log.Warn("sign-in provider not reachable", "err", err)
		s.errorPage(w, r, http.StatusServiceUnavailable, "error.provider_down")
		return
	}
	if !s.sessions.Begin(p) {
		s.errorPage(w, r, http.StatusServiceUnavailable, "error.provider_down")
		return
	}
	// The callback is a cross-site navigation from the provider, so this cookie must be SameSite=Lax.
	s.setCookie(w, s.stateCookieName(), p.State, 600, http.SameSiteLaxMode)
	// The provider's page is in the same language: ui_locales of OpenID Connect.
	http.Redirect(w, r, target+"&ui_locales="+s.lang(r), http.StatusSeeOther)
}

// restartSignIn sends the browser to start the sign-in again, marked as a retry.
func (s *Server) restartSignIn(w http.ResponseWriter, r *http.Request, next string) {
	http.Redirect(w, r, "/auth/login?retry=1&next="+url.QueryEscape(localPath(next)), http.StatusSeeOther)
}

func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	c, err := r.Cookie(s.stateCookieName())
	s.setCookie(w, s.stateCookieName(), "", -1, http.SameSiteLaxMode)
	state := q.Get("state")
	if state == "" {
		s.errorPage(w, r, http.StatusBadRequest, "error.signin_failed")
		return
	}
	p, ok := s.sessions.Finish(state)
	if !ok {
		// A sign-in page left open too long, or one started before the portal restarted. The provider usually
		// still has a session, so starting again signs the person in without a question.
		s.log.Info("sign-in expired or unknown, starting again")
		s.restartSignIn(w, r, "/")
		return
	}
	calendar := p.Purpose == auth.PurposeCalendar
	adminAPI := p.Purpose == auth.PurposeAdminAPI
	if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(state)) != 1 {
		// Another sign-in in the same browser replaced the cookie, or the browser did not keep it. Start again
		// once; a second miss means the browser does not keep cookies.
		if calendar {
			s.log.Info("calendar subscription: sign-in state cookie does not match")
			http.Redirect(w, r, "/calendar?error=failed", http.StatusSeeOther)
			return
		}
		if adminAPI {
			s.log.Info("admin API sign-in: state cookie does not match")
			http.Redirect(w, r, "/transfer?error=signin", http.StatusSeeOther)
			return
		}
		if p.Retry {
			s.log.Info("sign-in state cookie missing again")
			s.errorPage(w, r, http.StatusBadRequest, "error.signin_failed")
			return
		}
		s.log.Info("sign-in state cookie does not match, starting again")
		s.restartSignIn(w, r, p.Next)
		return
	}
	if e := q.Get("error"); e != "" {
		s.log.Info("sign-in refused by provider", "error", e)
		if calendar {
			http.Redirect(w, r, "/calendar?error=failed", http.StatusSeeOther)
			return
		}
		if adminAPI {
			// invalid_scope: the dashboard's client does not have the optional client scope kc-admin-api.
			problem := "signin"
			if e == "invalid_scope" {
				problem = "adminapi"
			}
			http.Redirect(w, r, "/transfer?error="+problem, http.StatusSeeOther)
			return
		}
		s.errorPage(w, r, http.StatusBadRequest, "error.signin_failed")
		return
	}
	t, err := s.oidc.Exchange(r.Context(), q.Get("code"), p.Verifier, p.Nonce)
	if err != nil {
		if errors.Is(err, auth.ErrNoProvider) {
			s.errorPage(w, r, http.StatusServiceUnavailable, "error.provider_down")
			return
		}
		s.log.Warn("sign-in failed", "err", err)
		if calendar {
			http.Redirect(w, r, "/calendar?error=failed", http.StatusSeeOther)
			return
		}
		if adminAPI {
			http.Redirect(w, r, "/transfer?error=signin", http.StatusSeeOther)
			return
		}
		s.errorPage(w, r, http.StatusBadRequest, "error.signin_failed")
		return
	}
	if adminAPI {
		// This flow only gets the tokens for the Keycloak admin API: the session's own tokens stay as they are.
		s.adminAPIFinish(w, r, p, t)
		return
	}
	if calendar {
		// This flow only gets the offline token: the person's session stays as it is.
		s.calendarFinish(w, r, p, t)
		return
	}
	if !t.HasRole(s.cfg.ClientID) {
		s.errorPage(w, r, http.StatusForbidden, "error.no_access")
		return
	}
	sess := s.sessions.Create(t)
	s.setCookie(w, s.cookieName(), sess.ID, 0, http.SameSiteLaxMode)
	s.signedInLang(w, r, t.Subject)
	s.log.Info("signed in", "subject", t.Subject)
	http.Redirect(w, r, p.Next, http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.session(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	var idToken string
	if t := sess.Tokens(); t != nil {
		idToken = t.IDToken
	}
	s.setLangCookie(w, s.lang(r)) // the signed-out page stays in the person's language
	s.sessions.Delete(sess.ID)
	s.forget(sess.ID)
	s.setCookie(w, s.cookieName(), "", -1, http.SameSiteLaxMode)
	target := s.oidc.LogoutURL(r.Context(), idToken, s.cfg.PublicURL+"/")
	if target == "" {
		target = "/"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// forget drops what the dashboard keeps for a session that has ended.
func (s *Server) forget(session string) {
	s.pendingImports.drop(session)
	s.cache.Forget(session + "|")
	s.feedCache.forget(session + "|")
}

// backchannelLogout ends the sessions of a person who signed out in one of the apps, or whom an administrator signed out
// in Keycloak. Keycloak calls it, not the browser: the signed logout token is the authorization.
func (s *Server) backchannelLogout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	refuse := func(status int, code string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
	}
	raw := r.PostFormValue("logout_token")
	if raw == "" {
		refuse(http.StatusBadRequest, "invalid_request")
		return
	}
	out, err := s.oidc.VerifyLogout(r.Context(), raw)
	if errors.Is(err, auth.ErrNoProvider) {
		s.log.Warn("sign-out from the provider: provider not reachable", "err", err)
		refuse(http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err != nil {
		s.log.Info("sign-out from the provider refused", "err", err)
		refuse(http.StatusBadRequest, "invalid_request")
		return
	}
	ended := s.sessions.End(*out)
	for _, id := range ended {
		s.forget(id)
	}
	s.log.Info("signed out by the provider", "subject", out.Subject, "sessions", len(ended))
	w.WriteHeader(http.StatusOK)
}

// tile is one module on the dashboard.
type tile struct {
	config.Enabled
	Description string
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	lang := s.lang(r)
	sess, ok := s.session(r)
	if !ok {
		s.render(w, r, http.StatusOK, "welcome", map[string]any{"Lang": lang})
		return
	}
	t := s.tokens(r.Context(), sess)
	if t == nil {
		s.sessions.Delete(sess.ID)
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}
	admin := t.HasRoleNamed(s.cfg.ClientID, "admin")
	set, chosen := s.appSet(r.Context())
	if admin && !chosen {
		// The first run: the administrator chooses the organisation's app set, or skips it, once.
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	l, _ := s.layoutOf(r.Context(), t)
	all := s.groups(lang, t)
	visible, hidden, outside := arrange(all, l, set)
	hasApps := len(all[0].Tiles) > 0
	name := t.Name
	if name == "" {
		name = t.Email
	}
	s.render(w, r, http.StatusOK, "home", map[string]any{
		"Lang": lang, "Session": sess, "Name": name, "Groups": visible, "HasApps": hasApps, "Hidden": hidden,
		"Outside": outside, "AppSetName": set.Name.In(lang),
		"ShowFeed": len(s.feedModules(t, l, set)) > 0, "Today": i18n.Date(lang, time.Now().In(s.cfg.TimeZone)),
		"Mine": s.onlyMine(w, r), "IsAdmin": admin, "UsersURL": usersURL(s.cfg.Issuer),
	})
}

// usersURL is the realm's own admin console, where realm admins manage people.
func usersURL(issuer string) string {
	i := strings.LastIndex(issuer, "/realms/")
	if i < 0 {
		return ""
	}
	return issuer[:i] + "/admin/" + issuer[i+len("/realms/"):] + "/console/"
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
	lang := s.lang(r)
	w.Header().Set("Cache-Control", "no-store")
	m, ok := s.cfg.Module(r.PathValue("module"))
	if !ok || m.Kind != modules.Server {
		http.NotFound(w, r)
		return
	}
	data := map[string]any{"Lang": lang, "Module": m}
	sess, ok := s.session(r)
	var t *auth.Tokens
	if ok {
		t = s.tokens(r.Context(), sess)
	}
	if t == nil {
		data["Message"] = "summary.signin"
		s.render(w, r, http.StatusOK, "summary", data)
		return
	}
	if !t.HasRole(m.Repo) {
		http.NotFound(w, r)
		return
	}
	key := sess.ID + "|" + m.ID + "|" + lang
	sum, ok := s.cache.Get(key)
	if !ok {
		var err error
		sum, err = s.summaries.Fetch(r.Context(), m.InternalURL, m.URL, t.AccessToken, lang)
		switch {
		case errors.Is(err, summary.ErrForbidden):
			data["Message"] = "summary.forbidden"
		case err != nil:
			s.log.Warn("summary failed", "module", m.ID, "err", err)
			data["Message"] = "summary.unavailable"
		default:
			s.cache.Put(key, sum)
		}
	}
	if sum != nil {
		// The numbers open the app through its single sign-on, like the tile's own link. The cached answer stays as is.
		view := *sum
		view.Items = make([]summary.Item, len(sum.Items))
		for i, it := range sum.Items {
			if it.URL != "" {
				it.URL = m.SignInURL(it.URL, lang)
			}
			view.Items[i] = it
		}
		data["Summary"] = &view
		if len(sum.Items) == 0 {
			data["Message"] = "summary.empty"
		}
	}
	s.render(w, r, http.StatusOK, "summary", data)
}
