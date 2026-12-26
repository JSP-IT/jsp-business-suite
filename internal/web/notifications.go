package web

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/notify"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// Notices fetches an app's notifications; tests replace it.
type Notices interface {
	Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string, since time.Time) (*notify.Answer, error)
}

// ttlCache keeps values for a short time.
type ttlCache[V any] struct {
	ttl time.Duration
	mu  sync.Mutex
	m   map[string]ttlEntry[V]
}

type ttlEntry[V any] struct {
	v  V
	at time.Time
}

func (c *ttlCache[V]) get(key string) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || c.ttl <= 0 || time.Since(e.at) > c.ttl {
		var zero V
		return zero, false
	}
	return e.v, true
}

func (c *ttlCache[V]) put(key string, v V) {
	if c.ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]ttlEntry[V]{}
	}
	if len(c.m) > 5000 {
		for k, e := range c.m {
			if time.Since(e.at) > c.ttl {
				delete(c.m, k)
			}
		}
	}
	c.m[key] = ttlEntry[V]{v: v, at: time.Now()}
}

func (c *ttlCache[V]) forget(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.m {
		if strings.HasPrefix(k, prefix) {
			delete(c.m, k)
		}
	}
}

// noticeEntry is a notification with the app (module id) it came from.
type noticeEntry struct {
	Module string
	notify.Item
}

// noticeSet is what the apps answered for one person: their notifications, newest first, the kinds each app sends,
// each app's state (ok, unsupported, forbidden or unavailable) and the names of the apps that did not answer.
type noticeSet struct {
	Items   []noticeEntry
	Kinds   map[string][]notify.Kind
	State   map[string]string
	Missing []string
}

// noticeModules are the apps that notify the person: those they have a role in and have not turned off. The app
// set does not matter: notifications are the person's own.
func (s *Server) noticeModules(t *auth.Tokens, p notify.Prefs) []config.Enabled {
	var out []config.Enabled
	for _, m := range s.roleModules(t) {
		if p.AppOn(m.ID) {
			out = append(out, m)
		}
	}
	return out
}

// prefsOf returns a person's notification settings; without any, everything notifies.
func (s *Server) prefsOf(ctx context.Context, subject string) notify.Prefs {
	b, err := s.store.NotificationPrefs(ctx, subject)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.log.Warn("reading notification settings failed", "err", err)
		}
		return notify.Prefs{}
	}
	return notify.ParsePrefs(b).Known(knownIDs())
}

func noticeKey(subject, lang string, mods []config.Enabled) string {
	ids := make([]string, len(mods))
	for i, m := range mods {
		ids[i] = m.ID
	}
	return subject + "|" + lang + "|" + strings.Join(ids, ",")
}

// collectNotices asks the apps at the same time, with the person's own access token, and merges their answers. A
// complete answer is kept for a short time, also for the suite bars.
func (s *Server) collectNotices(ctx context.Context, t *auth.Tokens, lang string, mods []config.Enabled) noticeSet {
	key := noticeKey(t.Subject, lang, mods)
	if v, ok := s.noticeCache.get(key); ok {
		return v
	}
	type answer struct {
		m   config.Enabled
		a   *notify.Answer
		err error
	}
	since := s.now().Add(-notify.Window)
	answers := make([]answer, len(mods))
	var wg sync.WaitGroup
	for i, m := range mods {
		wg.Go(func() {
			a, err := s.notices.Fetch(ctx, m.InternalURL, m.URL, t.AccessToken, lang, since)
			answers[i] = answer{m: m, a: a, err: err}
		})
	}
	wg.Wait()
	v := noticeSet{Kinds: map[string][]notify.Kind{}, State: map[string]string{}}
	for _, a := range answers {
		switch {
		case errors.Is(a.err, notify.ErrNotSupported):
			v.State[a.m.ID] = "unsupported"
		case errors.Is(a.err, notify.ErrForbidden):
			v.State[a.m.ID] = "forbidden"
		case a.err != nil:
			s.log.Warn("notifications failed", "module", a.m.ID, "err", a.err)
			v.State[a.m.ID] = "unavailable"
			v.Missing = append(v.Missing, a.m.In(lang).Name)
		default:
			v.State[a.m.ID] = "ok"
			v.Kinds[a.m.ID] = a.a.Kinds
			for _, it := range a.a.Items {
				// Whole seconds, as the marks keep them.
				it.Time = it.Time.UTC().Truncate(time.Second)
				v.Items = append(v.Items, noticeEntry{Module: a.m.ID, Item: it})
			}
		}
	}
	slices.SortStableFunc(v.Items, func(a, b noticeEntry) int {
		if c := b.Time.Compare(a.Time); c != 0 {
			return c
		}
		if c := strings.Compare(a.Module, b.Module); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	if len(v.Missing) == 0 {
		s.noticeCache.put(key, v)
	}
	return v
}

// noticeRow is one notification ready for the page.
type noticeRow struct {
	noticeEntry
	Name, Monogram, Link, When, Tone string

	Read bool
}

// noticeView is the person's notifications after their settings and marks.
type noticeView struct {
	Rows    []noticeRow
	Unread  int
	Missing []string
}

// markApplies tells whether a mark still applies to an item: an item whose time is later than when it was marked is
// new again.
func markApplies(mk store.NotificationMark, ok bool, e noticeEntry) bool {
	return ok && !e.Time.After(mk.ItemTime)
}

// applyMarks leaves out what the person turned off or dismissed and tells what is unread.
func (s *Server) applyMarks(set noticeSet, prefs notify.Prefs, marks map[string]store.NotificationMark, lang string) noticeView {
	v := noticeView{Missing: set.Missing}
	for _, e := range set.Items {
		if !prefs.Allows(e.Module, e.Kind) {
			continue
		}
		mk, ok := marks[e.Module+"|"+e.ID]
		cur := markApplies(mk, ok, e)
		if cur && !mk.DismissedAt.IsZero() {
			continue
		}
		m, _ := s.cfg.Module(e.Module)
		row := noticeRow{noticeEntry: e, Name: m.In(lang).Name, Monogram: m.Monogram, Read: cur && !mk.ReadAt.IsZero(),
			When: i18n.DateTime(lang, e.Time.In(s.cfg.TimeZone)), Tone: toneOf(e.Severity)}
		if e.URL != "" {
			row.Link = "/notifications/open?" + url.Values{"app": {e.Module}, "id": {e.ID}}.Encode()
		}
		if !row.Read {
			v.Unread++
		}
		v.Rows = append(v.Rows, row)
	}
	return v
}

// toneOf is the dashboard's tone of a severity.
func toneOf(severity string) string {
	switch severity {
	case notify.Warning, notify.Danger:
		return severity
	}
	return "neutral"
}

// personNotices asks the apps (or the cache) and applies the person's settings and marks.
func (s *Server) personNotices(ctx context.Context, t *auth.Tokens, lang string) (noticeView, noticeSet, error) {
	prefs := s.prefsOf(ctx, t.Subject)
	set := s.collectNotices(ctx, t, lang, s.noticeModules(t, prefs))
	marks, err := s.store.NotificationMarks(ctx, t.Subject)
	if err != nil {
		return noticeView{}, set, err
	}
	return s.applyMarks(set, prefs, marks, lang), set, nil
}

// cachedUnread is the number of unread notifications when the dashboard has the apps' answers at hand, without
// asking the apps.
func (s *Server) cachedUnread(ctx context.Context, t *auth.Tokens, lang string) (int, bool) {
	prefs := s.prefsOf(ctx, t.Subject)
	set, ok := s.noticeCache.get(noticeKey(t.Subject, lang, s.noticeModules(t, prefs)))
	if !ok {
		return 0, false
	}
	marks, err := s.store.NotificationMarks(ctx, t.Subject)
	if err != nil {
		return 0, false
	}
	return s.applyMarks(set, prefs, marks, lang).Unread, true
}

// markNotices marks the items named by keys (module|id) read, and dismissed when dismiss is set. With keys nil it
// marks every item the person sees as read.
func (s *Server) markNotices(ctx context.Context, t *auth.Tokens, set noticeSet, keys map[string]bool, dismiss bool) error {
	prefs := s.prefsOf(ctx, t.Subject)
	marks, err := s.store.NotificationMarks(ctx, t.Subject)
	if err != nil {
		return err
	}
	now := s.now().UTC().Truncate(time.Second)
	var out []store.NotificationMark
	for _, e := range set.Items {
		key := e.Module + "|" + e.ID
		if keys != nil && !keys[key] || keys == nil && !prefs.Allows(e.Module, e.Kind) {
			continue
		}
		mk, ok := marks[key]
		if !markApplies(mk, ok, e) {
			mk = store.NotificationMark{Module: e.Module, ItemID: e.ID}
		}
		mk.ItemTime = e.Time
		if mk.ReadAt.IsZero() {
			mk.ReadAt = now
		}
		if dismiss && mk.DismissedAt.IsZero() {
			mk.DismissedAt = now
		}
		out = append(out, mk)
	}
	if len(out) == 0 {
		return nil
	}
	return s.store.SaveNotificationMarks(ctx, t.Subject, t.Email, out)
}

// noticeDone are the notices after an action on the notifications page, by the done parameter.
var noticeDone = map[string]string{
	"read-all": "notify.done_read_all",
	"saved":    "notify.done_saved",
}

// notificationsPage is the notification panel: what the apps want the person to know.
func (s *Server) notificationsPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	lang := s.lang(r)
	v, _, err := s.personNotices(r.Context(), t, lang)
	if err != nil {
		s.log.Error("reading notification marks failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "notify.read_failed")
		return
	}
	s.render(w, r, http.StatusOK, "notifications", map[string]any{
		"Lang": lang, "Session": sess, "View": v, "Done": noticeDone[r.URL.Query().Get("done")], "OnNotifications": true,
	})
}

// notificationsPost marks one notification read or dismissed, or every notification read.
func (s *Server) notificationsPost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	ctx := r.Context()
	_, set, err := s.personNotices(ctx, t, s.lang(r))
	if err == nil {
		key := map[string]bool{r.PostFormValue("app") + "|" + r.PostFormValue("id"): true}
		switch r.PostFormValue("action") {
		case "read-all":
			err = s.markNotices(ctx, t, set, nil, false)
		case "read":
			err = s.markNotices(ctx, t, set, key, false)
		case "dismiss":
			err = s.markNotices(ctx, t, set, key, true)
		default:
			s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
			return
		}
	}
	if err != nil {
		s.log.Error("saving notification marks failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	target := "/notifications"
	if r.PostFormValue("action") == "read-all" {
		target += "?done=read-all"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// notificationOpen marks a notification read and opens it in its app through the app's single sign-on. The address
// comes from the app's answer, never from the request.
func (s *Server) notificationOpen(w http.ResponseWriter, r *http.Request) {
	_, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	key := q.Get("app") + "|" + q.Get("id")
	_, set, err := s.personNotices(ctx, t, s.lang(r))
	if err == nil {
		for _, e := range set.Items {
			if e.Module+"|"+e.ID != key || e.URL == "" {
				continue
			}
			m, ok := s.cfg.Module(e.Module)
			if !ok {
				break
			}
			if err := s.markNotices(ctx, t, set, map[string]bool{key: true}, false); err != nil {
				s.log.Warn("saving a notification mark failed", "err", err)
			}
			http.Redirect(w, r, m.SignInURL(e.URL, s.lang(r)), http.StatusSeeOther)
			return
		}
	}
	http.Redirect(w, r, "/notifications", http.StatusSeeOther)
}

// unreadText is the bell's count in words, for screen readers.
func unreadText(lang string, n int) string {
	if n == 0 {
		return i18n.T(lang, "notify.none_unread")
	}
	return i18n.T(lang, "notify.unread_count", n)
}

// notificationsCount is the bell's number for the dashboard's own pages, which load it after the page has appeared.
func (s *Server) notificationsCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	lang := s.lang(r)
	sess, ok := s.session(r)
	var t *auth.Tokens
	if ok {
		t = s.tokens(r.Context(), sess)
	}
	if t == nil {
		apiError(w, http.StatusUnauthorized, "unauthorized", i18n.T(lang, "api.signin"))
		return
	}
	v, _, err := s.personNotices(r.Context(), t, lang)
	if err != nil {
		s.log.Error("reading notification marks failed", "err", err)
		apiError(w, http.StatusInternalServerError, "internal", i18n.T(lang, "notify.read_failed"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unread": v.Unread, "text": unreadText(lang, v.Unread)})
}

// settingsKind is one kind of notification on the settings page.
type settingsKind struct {
	ID    string
	Label string
	On    bool
}

// settingsApp is one app on the settings page.
type settingsApp struct {
	config.Enabled
	On    bool
	State string // ok, unsupported, forbidden or unavailable
	Kinds []settingsKind
}

// notifySettingsPage lets the person choose the apps and kinds that notify them.
func (s *Server) notifySettingsPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	ctx, lang := r.Context(), s.lang(r)
	prefs := s.prefsOf(ctx, t.Subject)
	// Every app the person has a role in, also the ones turned off, so that their kinds can be shown.
	mods := s.roleModules(t)
	set := s.collectNotices(ctx, t, lang, mods)
	var apps []settingsApp
	for _, m := range mods {
		a := settingsApp{Enabled: m.In(lang), On: prefs.AppOn(m.ID), State: set.State[m.ID]}
		for _, k := range set.Kinds[m.ID] {
			a.Kinds = append(a.Kinds, settingsKind{ID: k.ID, Label: k.Label, On: prefs.KindOn(m.ID, k.ID)})
		}
		apps = append(apps, a)
	}
	s.render(w, r, http.StatusOK, "notify_settings", map[string]any{
		"Lang": lang, "Session": sess, "Apps": apps, "Done": noticeDone[r.URL.Query().Get("done")], "OnNotifications": true,
	})
}

// notifySettingsPost saves the settings. The kinds of an app that could not be shown keep their earlier setting.
func (s *Server) notifySettingsPost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	ctx := r.Context()
	old := s.prefsOf(ctx, t.Subject)
	checkedApps := r.PostForm["app"]
	checkedKinds := r.PostForm["kind"]
	next := notify.Prefs{KindsOff: map[string][]string{}}
	roles := map[string]bool{}
	for _, m := range s.roleModules(t) {
		roles[m.ID] = true
		if !slices.Contains(checkedApps, m.ID) {
			next.AppsOff = append(next.AppsOff, m.ID)
		}
	}
	// Apps the person no longer has a role in keep their setting, for when the role comes back.
	for _, id := range old.AppsOff {
		if !roles[id] {
			next.AppsOff = append(next.AppsOff, id)
		}
	}
	for id, kinds := range old.KindsOff {
		next.KindsOff[id] = slices.Clone(kinds)
	}
	for _, shown := range r.PostForm["shown"] {
		id, kind, ok := strings.Cut(shown, ":")
		if !ok || !roles[id] {
			continue
		}
		off := slices.DeleteFunc(next.KindsOff[id], func(k string) bool { return k == kind })
		if !slices.Contains(checkedKinds, shown) {
			off = append(off, kind)
		}
		next.KindsOff[id] = off
	}
	if err := s.store.SaveNotificationPrefs(ctx, t.Subject, t.Email, next.Known(knownIDs()).JSON()); err != nil {
		s.log.Error("saving notification settings failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.noticeCache.forget(t.Subject + "|")
	http.Redirect(w, r, "/notifications/settings?done=saved", http.StatusSeeOther)
}

// writeJSON answers with a JSON document.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// apiError answers as the JSP-IT interoperability standard says: a stable code and a translated message.
func apiError(w http.ResponseWriter, status int, code, message string) {
	if status == http.StatusUnauthorized {
		v := `Bearer realm="suite"`
		if code == "invalid_token" {
			v += `, error="invalid_token"`
		}
		w.Header().Set("WWW-Authenticate", v)
	}
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

// barOrigin returns the request's Origin when it is one of the suite's own apps, which may call the suite bar
// endpoint from a browser; otherwise "".
func (s *Server) barOrigin(r *http.Request) string {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return ""
	}
	for _, m := range s.serverModules() {
		if u, err := url.Parse(m.URL); err == nil && strings.EqualFold(u.Scheme+"://"+u.Host, origin) {
			return origin
		}
	}
	return ""
}

// cors adds the CORS headers for the suite's own apps. Cookies are never part of these requests: the apps send the
// person's access token.
func (s *Server) cors(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Add("Vary", "Origin")
	if origin := s.barOrigin(r); origin != "" {
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT")
		h.Set("Access-Control-Allow-Headers", "Authorization, Accept-Language, Content-Type")
		h.Set("Access-Control-Max-Age", "600")
	}
}

func (s *Server) suiteBarPreflight(w http.ResponseWriter, r *http.Request) {
	s.cors(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// bearer checks the access token an app sends for the person: valid for the dashboard, and the person has a role in
// it. It answers the request itself when not.
func (s *Server) bearer(w http.ResponseWriter, r *http.Request, lang string) (*auth.Tokens, bool) {
	scheme, raw, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	raw = strings.TrimSpace(raw)
	if !strings.EqualFold(scheme, "Bearer") || raw == "" {
		apiError(w, http.StatusUnauthorized, "unauthorized", i18n.T(lang, "api.unauthorized"))
		return nil, false
	}
	t, err := s.oidc.VerifyAccess(r.Context(), raw)
	switch {
	case errors.Is(err, auth.ErrNoProvider):
		s.log.Warn("suite bar: the sign-in service is not reachable", "err", err)
		apiError(w, http.StatusServiceUnavailable, "unavailable", i18n.T(lang, "api.unavailable"))
		return nil, false
	case err != nil:
		s.log.Info("suite bar: token refused", "err", err)
		apiError(w, http.StatusUnauthorized, "invalid_token", i18n.T(lang, "api.unauthorized"))
		return nil, false
	case !t.HasRole(s.cfg.ClientID):
		apiError(w, http.StatusForbidden, "forbidden", i18n.T(lang, "api.forbidden"))
		return nil, false
	}
	return t, true
}

// barMessage is an administrators' message in the suite bar's answer.
type barMessage struct {
	ID       int64     `json:"id"`
	Severity string    `json:"severity"`
	Text     string    `json:"text"`
	Link     *string   `json:"link"`
	Ends     time.Time `json:"ends"`
}

// suiteBar answers an app's suite bar: the person's number of unread notifications and the messages they have not
// dismissed. The dashboard asks the apps with the token the app sent, which is the person's own.
func (s *Server) suiteBar(w http.ResponseWriter, r *http.Request) {
	s.cors(w, r)
	w.Header().Set("Cache-Control", "no-store")
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"), s.cfg.Language)
	t, ok := s.bearer(w, r, lang)
	if !ok {
		return
	}
	ctx := r.Context()
	v, _, err := s.personNotices(ctx, t, lang)
	if err != nil {
		s.log.Error("suite bar: reading notification marks failed", "err", err)
		apiError(w, http.StatusInternalServerError, "internal", i18n.T(lang, "notify.read_failed"))
		return
	}
	msgs, err := s.store.ActiveMessages(ctx, t.Subject, s.now())
	if err != nil {
		s.log.Error("suite bar: reading messages failed", "err", err)
		apiError(w, http.StatusInternalServerError, "internal", i18n.T(lang, "notify.read_failed"))
		return
	}
	out := []barMessage{}
	for _, m := range msgs {
		bm := barMessage{ID: m.ID, Severity: m.Severity, Text: m.Text(lang), Ends: m.Ends.UTC()}
		if m.Link != "" {
			bm.Link = &m.Link
		}
		out = append(out, bm)
	}
	answer := map[string]any{
		"contract": 1, "unread": v.Unread, "unreadText": unreadText(lang, v.Unread), "complete": len(v.Missing) == 0,
		"panelUrl": s.cfg.PublicURL + "/notifications", "messages": out,
	}
	if l := s.personLang(r, t.Subject); l != "" {
		answer["language"] = l
	}
	writeJSON(w, http.StatusOK, answer)
}

// suiteBarDismiss records that the person dismissed a message in an app's suite bar.
func (s *Server) suiteBarDismiss(w http.ResponseWriter, r *http.Request) {
	s.cors(w, r)
	w.Header().Set("Cache-Control", "no-store")
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"), s.cfg.Language)
	t, ok := s.bearer(w, r, lang)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.store.DismissMessage(r.Context(), id, t.Subject, t.Email)
	}
	switch {
	case errors.Is(err, store.ErrNotFound) || errors.Is(err, strconv.ErrSyntax) || errors.Is(err, strconv.ErrRange):
		apiError(w, http.StatusNotFound, "not_found", i18n.T(lang, "api.message_not_found"))
	case err != nil:
		s.log.Error("suite bar: saving a dismissal failed", "err", err)
		apiError(w, http.StatusInternalServerError, "internal", i18n.T(lang, "error.save_failed"))
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
