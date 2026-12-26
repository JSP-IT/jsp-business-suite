package web

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/ical"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// Agendas fetches an app's agenda over a range of days; tests replace it.
type Agendas interface {
	Agenda(ctx context.Context, baseURL, publicURL, accessToken, lang, scope string, from, to time.Time) (*feed.AgendaAnswer, error)
}

const (
	// calendarTTL is how long a built calendar is reused, so frequent polling does not reach Keycloak and the apps.
	calendarTTL = 15 * time.Minute
	// calendarPartialTTL is how long a calendar that lacks an app is reused: the app is asked again soon.
	calendarPartialTTL = 2 * time.Minute
	// calendarTouchEvery limits the writes of last_used_at.
	calendarTouchEvery = time.Hour
	// calendarPastDays is how far back the calendar goes; it covers feed.MaxAgendaDays days in all.
	calendarPastDays = 14
	calendarRefresh  = 30 * time.Minute
	calendarName     = "Business Suite"
	calendarProdID   = "-//JSP-IT//JSP-IT Business Suite//EN"
	offlineScope     = "offline_access"
)

// calendarToken is the form of the secret in a subscription address: 32 random bytes, base64url.
var calendarToken = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// calendars keeps the built calendars for a short time and serializes the work on each subscription. The sign-in
// service gives a new refresh token at every refresh and refuses the old one, so two refreshes must never race.
type calendars struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex   // by subject
	built map[string]builtCalendar // by subject
}

type builtCalendar struct {
	hash  []byte
	body  []byte
	until time.Time
}

func newCalendars() *calendars {
	return &calendars{locks: map[string]*sync.Mutex{}, built: map[string]builtCalendar{}}
}

// lock takes the subscription's lock and returns its release.
func (c *calendars) lock(subject string) func() {
	c.mu.Lock()
	l, ok := c.locks[subject]
	if !ok {
		l = &sync.Mutex{}
		c.locks[subject] = l
	}
	c.mu.Unlock()
	l.Lock()
	return l.Unlock
}

func (c *calendars) get(subject string, hash []byte, now time.Time) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.built[subject]
	if !ok || !now.Before(b.until) || subtle.ConstantTimeCompare(b.hash, hash) != 1 {
		return nil, false
	}
	return b.body, true
}

func (c *calendars) put(subject string, hash, body []byte, now time.Time, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.built) > 5000 {
		for k, b := range c.built {
			if !now.Before(b.until) {
				delete(c.built, k)
			}
		}
	}
	c.built[subject] = builtCalendar{hash: hash, body: body, until: now.Add(ttl)}
}

func (c *calendars) forget(subject string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.built, subject)
}

// forgetAll drops every built calendar, for example after the app set changed.
func (c *calendars) forgetAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.built)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// The additional data of the sealed values binds each to its person and its column.
func addressAD(subject string) string { return "calendar subscription address:" + subject }
func refreshAD(subject string) string { return "calendar subscription refresh token:" + subject }

// subscriptionURL is the address that the person's calendar app fetches.
func (s *Server) subscriptionURL(token string) string {
	return s.cfg.PublicURL + "/calendar/" + token + ".ics"
}

// webcalURL is the same address with the webcal scheme, which opens the calendar app.
func webcalURL(u string) string {
	for _, scheme := range []string{"https://", "http://"} {
		if rest, ok := strings.CutPrefix(u, scheme); ok {
			return "webcal://" + rest
		}
	}
	return u
}

// calendarPage shows the person's subscription address, or the button that creates one.
func (s *Server) calendarPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	lang := s.lang(r)
	q := r.URL.Query()
	data := map[string]any{
		"Lang": lang, "Session": sess, "State": "none",
		"Done":    map[string]string{"created": "calendar.done_created", "stopped": "calendar.done_stopped"}[q.Get("done")],
		"Problem": map[string]string{"failed": "calendar.failed", "offline": "calendar.no_offline", "person": "calendar.wrong_person"}[q.Get("error")],
	}
	sub, err := s.store.Subscription(r.Context(), t.Subject)
	switch {
	case errors.Is(err, store.ErrNotFound):
	case err != nil:
		s.log.Error("reading a calendar subscription failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "calendar.read_failed")
		return
	case sub.Broken():
		data["State"] = "broken"
	default:
		token, err := s.sealer.Open(sub.TokenSealed, addressAD(sub.Subject))
		if err != nil {
			// The portal's client secret has changed since the subscription was made.
			s.log.Warn("a calendar subscription cannot be opened", "subject", sub.Subject)
			data["State"] = "broken"
			break
		}
		u := s.subscriptionURL(string(token))
		data["State"], data["URL"] = "active", u
		// html/template allows only http, https and mailto links; this one is built here from the portal's own
		// address and a base64url token.
		data["Webcal"] = template.URL(webcalURL(u))
		data["Created"] = i18n.DateTime(lang, sub.CreatedAt.In(s.cfg.TimeZone))
		if !sub.LastUsedAt.IsZero() {
			data["LastUsed"] = i18n.DateTime(lang, sub.LastUsedAt.In(s.cfg.TimeZone))
		}
	}
	s.render(w, r, http.StatusOK, "calendar", data)
}

// calendarPost creates a subscription (or a new address for it) or stops it.
func (s *Server) calendarPost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	switch r.PostFormValue("action") {
	case "create":
		s.calendarStart(w, r, t)
	case "stop":
		s.calendarStop(w, r, t)
	default:
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
	}
}

// calendarStart sends the browser to the sign-in service for an offline token, which lets the portal fetch the
// person's events while they are not signed in. The callback finishes it in calendarFinish.
func (s *Server) calendarStart(w http.ResponseWriter, r *http.Request, t *auth.Tokens) {
	p := auth.Pending{State: auth.Token(), Nonce: auth.Token(), Verifier: auth.Token() + auth.Token(), Next: "/calendar",
		Purpose: auth.PurposeCalendar, Subject: t.Subject, Lang: s.lang(r)}
	target, err := s.oidc.AuthCodeURL(r.Context(), p.State, p.Nonce, p.Verifier, offlineScope)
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

// calendarFinish stores the subscription after the sign-in service gave the offline token. The tokens must be
// those of the person who is signed in to the dashboard.
func (s *Server) calendarFinish(w http.ResponseWriter, r *http.Request, p auth.Pending, t *auth.Tokens) {
	ctx := context.WithoutCancel(r.Context())
	var current *auth.Tokens
	if sess, ok := s.session(r); ok {
		current = sess.Tokens()
	}
	if current == nil {
		// The session ended while the person was at the sign-in service.
		s.revoke(ctx, t.RefreshToken)
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape("/calendar"), http.StatusSeeOther)
		return
	}
	if t.Subject != current.Subject || t.Subject != p.Subject {
		s.log.Warn("calendar subscription refused: another person is signed in at the sign-in service", "subject", current.Subject)
		s.revoke(ctx, t.RefreshToken)
		http.Redirect(w, r, "/calendar?error=person", http.StatusSeeOther)
		return
	}
	if !t.HasRole(s.cfg.ClientID) {
		s.revoke(ctx, t.RefreshToken)
		s.errorPage(w, r, http.StatusForbidden, "error.no_access")
		return
	}
	if t.RefreshToken == "" || !t.HasScope(offlineScope) {
		s.log.Warn("calendar subscription: the sign-in service gave no offline token; " +
			"the dashboard's client needs the optional client scope offline_access (keycloak/upgrade.sh)")
		s.revoke(ctx, t.RefreshToken)
		http.Redirect(w, r, "/calendar?error=offline", http.StatusSeeOther)
		return
	}
	lang := p.Lang
	if !i18n.Supported(lang) {
		lang = s.cfg.Language
	}
	token := auth.Token()
	sub := store.Subscription{Subject: t.Subject, TokenHash: hashToken(token), Lang: lang,
		TokenSealed:   s.sealer.Seal([]byte(token), addressAD(t.Subject)),
		RefreshSealed: s.sealer.Seal([]byte(t.RefreshToken), refreshAD(t.Subject))}
	unlock := s.calendars.lock(t.Subject)
	defer unlock()
	old, oldErr := s.store.Subscription(ctx, t.Subject)
	if err := s.store.SaveSubscription(ctx, sub); err != nil {
		s.log.Error("saving a calendar subscription failed", "err", err)
		s.revoke(ctx, t.RefreshToken)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.calendars.forget(t.Subject)
	if oldErr == nil {
		// The old address stops working at once; its offline token is no longer needed either.
		s.revokeSubscription(ctx, old)
	}
	s.log.Info("calendar subscription created", "subject", t.Subject)
	http.Redirect(w, r, "/calendar?done=created", http.StatusSeeOther)
}

// calendarStop removes the subscription and revokes its offline token.
func (s *Server) calendarStop(w http.ResponseWriter, r *http.Request, t *auth.Tokens) {
	ctx := context.WithoutCancel(r.Context())
	unlock := s.calendars.lock(t.Subject)
	defer unlock()
	sub, err := s.store.Subscription(ctx, t.Subject)
	if err == nil {
		err = s.store.DeleteSubscription(ctx, t.Subject)
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.log.Error("removing a calendar subscription failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.calendars.forget(t.Subject)
	if err == nil {
		s.revokeSubscription(ctx, sub)
		s.log.Info("calendar subscription stopped", "subject", t.Subject)
	}
	http.Redirect(w, r, "/calendar?done=stopped", http.StatusSeeOther)
}

// revokeSubscription revokes a stored subscription's offline token, as far as it can be done.
func (s *Server) revokeSubscription(ctx context.Context, sub store.Subscription) {
	if sub.Broken() {
		return // the sign-in service has already refused it
	}
	rt, err := s.sealer.Open(sub.RefreshSealed, refreshAD(sub.Subject))
	if err != nil {
		return
	}
	s.revoke(ctx, string(rt))
}

// revoke revokes a refresh token at the sign-in service. It is best effort: a token that cannot be revoked now
// ends when its offline session expires.
func (s *Server) revoke(ctx context.Context, refreshToken string) {
	if refreshToken == "" {
		return
	}
	if err := s.oidc.Revoke(ctx, refreshToken); err != nil {
		s.log.Warn("revoking an offline token failed", "err", err)
	}
}

// calendarFeed serves a subscription's calendar. The secret in the address is the only credential: no cookies and
// no session. Every failure that concerns the address is a plain 404.
func (s *Server) calendarFeed(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutSuffix(r.PathValue("file"), ".ics")
	if !ok || !calendarToken.MatchString(token) {
		calendarStatus(w, http.StatusNotFound)
		return
	}
	hash := hashToken(token)
	ctx := r.Context()
	// The lookup is by the token's hash, so how long it takes tells nothing about the token.
	sub, err := s.store.SubscriptionByHash(ctx, hash)
	switch {
	case errors.Is(err, store.ErrNotFound):
		calendarStatus(w, http.StatusNotFound)
		return
	case err != nil:
		s.log.Error("reading a calendar subscription failed", "err", err)
		calendarStatus(w, http.StatusServiceUnavailable)
		return
	case subtle.ConstantTimeCompare(sub.TokenHash, hash) != 1 || sub.Broken():
		calendarStatus(w, http.StatusNotFound)
		return
	}
	body, ok := s.calendars.get(sub.Subject, hash, s.now())
	if !ok {
		var status int
		if body, status = s.buildCalendar(ctx, sub.Subject, hash); status != http.StatusOK {
			calendarStatus(w, status)
			return
		}
	}
	if s.now().Sub(sub.LastUsedAt) >= calendarTouchEvery {
		if err := s.store.TouchSubscription(ctx, sub.Subject, hash); err != nil && !errors.Is(err, store.ErrNotFound) {
			s.log.Warn("recording the use of a calendar subscription failed", "err", err)
		}
	}
	h := w.Header()
	h.Set("Content-Type", "text/calendar; charset=utf-8")
	h.Set("Cache-Control", "private, max-age=900")
	h.Set("Content-Disposition", `inline; filename="jsp-it-business-suite.ics"`)
	h.Set("X-Robots-Tag", "noindex")
	_, _ = w.Write(body)
}

func calendarStatus(w http.ResponseWriter, status int) {
	w.Header().Set("Cache-Control", "no-store")
	if status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", "300")
	}
	http.Error(w, http.StatusText(status), status)
}

// buildCalendar refreshes the subscription's offline token and asks the apps for the person's agenda. It returns
// the calendar, or the status to answer with.
func (s *Server) buildCalendar(ctx context.Context, subject string, hash []byte) ([]byte, int) {
	unlock := s.calendars.lock(subject)
	defer unlock()
	if body, ok := s.calendars.get(subject, hash, s.now()); ok {
		return body, http.StatusOK // another request built it meanwhile
	}
	// Once the refresh has started, it must finish and its new token must be stored even if the calendar app
	// hangs up: the sign-in service has already replaced the old token.
	ctx = context.WithoutCancel(ctx)
	sub, err := s.store.SubscriptionByHash(ctx, hash)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, http.StatusNotFound
	case err != nil:
		s.log.Error("reading a calendar subscription failed", "err", err)
		return nil, http.StatusServiceUnavailable
	case sub.Broken():
		return nil, http.StatusNotFound
	}
	rt, err := s.sealer.Open(sub.RefreshSealed, refreshAD(subject))
	if err != nil {
		s.log.Warn("a calendar subscription cannot be opened; has the portal's client secret changed?", "subject", subject)
		s.breakSubscription(ctx, subject, hash)
		return nil, http.StatusNotFound
	}
	rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	t, err := s.oidc.Refresh(rctx, string(rt))
	cancel()
	switch {
	case errors.Is(err, auth.ErrRefused):
		s.log.Info("the sign-in service refused a calendar subscription's offline token", "subject", subject, "err", err)
		s.breakSubscription(ctx, subject, hash)
		return nil, http.StatusNotFound
	case err != nil:
		s.log.Warn("refreshing a calendar subscription's offline token failed", "subject", subject, "err", err)
		return nil, http.StatusServiceUnavailable
	}
	if t.RefreshToken != "" && t.RefreshToken != string(rt) {
		if err := s.store.SaveSubscriptionRefresh(ctx, subject, hash, s.sealer.Seal([]byte(t.RefreshToken), refreshAD(subject))); err != nil {
			s.log.Error("storing a calendar subscription's new offline token failed", "subject", subject, "err", err)
		}
	}
	if t.Subject != subject {
		s.log.Warn("a calendar subscription's offline token belongs to another person", "subject", subject)
		s.breakSubscription(ctx, subject, hash)
		return nil, http.StatusNotFound
	}
	if !t.HasRole(s.cfg.ClientID) {
		s.log.Info("calendar subscription of a person without access to the suite", "subject", subject)
		return nil, http.StatusNotFound
	}
	body, complete := s.calendarBody(ctx, sub.Lang, t)
	ttl := calendarTTL
	if !complete {
		ttl = calendarPartialTTL
	}
	s.calendars.put(subject, hash, body, s.now(), ttl)
	return body, http.StatusOK
}

func (s *Server) breakSubscription(ctx context.Context, subject string, hash []byte) {
	s.calendars.forget(subject)
	if err := s.store.BreakSubscription(ctx, subject, hash); err != nil && !errors.Is(err, store.ErrNotFound) {
		s.log.Error("marking a calendar subscription broken failed", "err", err)
	}
}

// calendarSources are the server apps whose events are in the person's calendar subscription: those the person
// has a role in that are included (in the app set, or turned on by the person).
func (s *Server) calendarSources(ctx context.Context, t *auth.Tokens) []config.Enabled {
	l, _ := s.layoutOf(ctx, t)
	set, _ := s.appSet(ctx)
	var out []config.Enabled
	for _, m := range s.roleModules(t) {
		if l.Included(m.ID, set.Has(m.ID)) {
			out = append(out, m)
		}
	}
	return out
}

// calendarBody asks every calendar source of the person for their agenda at the same time and writes the
// calendar. complete is false when an app did not answer; its events are left out.
func (s *Server) calendarBody(ctx context.Context, lang string, t *auth.Tokens) (body []byte, complete bool) {
	now := s.now()
	today := now.In(s.cfg.TimeZone)
	from := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, s.cfg.TimeZone).AddDate(0, 0, -calendarPastDays)
	to := from.AddDate(0, 0, feed.MaxAgendaDays-1)
	mods := s.calendarSources(ctx, t)
	answers := make([]*feed.AgendaAnswer, len(mods))
	complete = true
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, m := range mods {
		wg.Go(func() {
			a, err := s.agendas.Agenda(ctx, m.InternalURL, m.URL, t.AccessToken, lang, "", from, to)
			switch {
			case errors.Is(err, feed.ErrNotSupported):
			case errors.Is(err, feed.ErrForbidden):
				s.log.Info("calendar: the app did not accept the person's token", "module", m.ID)
			case err != nil:
				s.log.Warn("calendar: agenda failed", "module", m.ID, "err", err)
				mu.Lock()
				complete = false
				mu.Unlock()
			default:
				answers[i] = a
			}
		})
	}
	wg.Wait()
	host := s.cfg.PublicURL
	if u, err := url.Parse(s.cfg.PublicURL); err == nil && u.Hostname() != "" {
		host = u.Hostname()
	}
	c := ical.Calendar{ProdID: calendarProdID, Name: calendarName, TimeZone: s.cfg.TimeZone.String(), Refresh: calendarRefresh, Stamp: now}
	for i, a := range answers {
		if a == nil {
			continue
		}
		for _, it := range a.Items {
			c.Events = append(c.Events, calendarEvent(mods[i].In(lang), it, host))
		}
	}
	return c.Bytes(), complete
}

// calendarEvent turns an agenda item into an event. Its link opens the app through single sign-on.
func calendarEvent(m config.Enabled, it feed.Item, host string) ical.Event {
	e := ical.Event{UID: m.Repo + "." + it.ID + "@" + host, Start: it.Time, AllDay: it.AllDay, Summary: it.Title,
		Description: m.Name, Categories: []string{m.Name}}
	if it.Detail != "" {
		e.Description = it.Detail + "\n" + m.Name
	}
	if it.End != nil {
		e.End = *it.End
	}
	if it.URL != "" {
		e.URL = m.SignInURL(it.URL, "")
	}
	return e
}
