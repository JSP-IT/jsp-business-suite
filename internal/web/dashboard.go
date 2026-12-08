package web

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/layout"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

// Feeds fetches an app's feed; tests replace it.
type Feeds interface {
	Fetch(ctx context.Context, baseURL, publicURL, accessToken, lang string, day time.Time) (*feed.Feed, error)
}

const defaultLayoutKey = "default_layout"

// group is the tiles shown together in one section of the dashboard, in the default order.
type group struct {
	Kind  modules.Kind
	Title string // i18n key
	Tiles []tile
}

func (g group) ids() []string {
	out := make([]string, len(g.Tiles))
	for i, t := range g.Tiles {
		out[i] = t.ID
	}
	return out
}

// groups lists the tiles a person can have on the dashboard, before their layout: the server apps they have a
// role in, the browser tools and the downloads.
func (s *Server) groups(lang string, t *auth.Tokens) []group {
	gs := []group{{Kind: modules.Server, Title: "home.apps"}, {Kind: modules.Browser, Title: "home.browser"}}
	for _, m := range s.cfg.Modules {
		tl := tile{Enabled: m, Description: i18n.T(lang, "desc."+m.ID)}
		switch {
		case m.Kind == modules.Server && t.HasRole(m.Repo):
			gs[0].Tiles = append(gs[0].Tiles, tl)
		case m.Kind == modules.Browser:
			gs[1].Tiles = append(gs[1].Tiles, tl)
		}
	}
	if s.cfg.Downloads {
		d := group{Kind: modules.Download, Title: "home.downloads"}
		for _, m := range modules.All {
			if m.Kind == modules.Download {
				d.Tiles = append(d.Tiles, tile{Enabled: config.Enabled{Module: m, URL: m.ReleasesURL()},
					Description: i18n.T(lang, "desc."+m.ID)})
			}
		}
		gs = append(gs, d)
	}
	return gs
}

func allIDs(gs []group) []string {
	var out []string
	for _, g := range gs {
		out = append(out, g.ids()...)
	}
	return out
}

// knownIDs are the ids a stored layout may name: every module, whether or not this person sees it now.
func knownIDs() []string {
	out := make([]string, len(modules.All))
	for i, m := range modules.All {
		out[i] = m.ID
	}
	return out
}

// layoutOf returns the person's layout, else the suite's default, else the empty layout. custom tells whether
// the person has a layout of their own.
func (s *Server) layoutOf(ctx context.Context, t *auth.Tokens) (l layout.Layout, custom bool) {
	if b, err := s.store.Layout(ctx, t.Subject); err == nil {
		return layout.Parse(b).Clean(knownIDs()), true
	} else if !errors.Is(err, store.ErrNotFound) {
		s.log.Warn("reading a layout failed", "err", err)
	}
	if b, err := s.store.Setting(ctx, defaultLayoutKey); err == nil {
		return layout.Parse(b).Clean(knownIDs()), false
	} else if !errors.Is(err, store.ErrNotFound) {
		s.log.Warn("reading the default layout failed", "err", err)
	}
	return layout.Layout{}, false
}

func (s *Server) hasDefaultLayout(ctx context.Context) bool {
	_, err := s.store.Setting(ctx, defaultLayoutKey)
	return err == nil
}

// arrange puts each group's tiles in the person's order and leaves out hidden ones.
func arrange(gs []group, l layout.Layout) (visible []group, hidden int) {
	for _, g := range gs {
		byID := map[string]tile{}
		for _, t := range g.Tiles {
			byID[t.ID] = t
		}
		out := group{Kind: g.Kind, Title: g.Title}
		for _, id := range l.Arrange(g.ids()) {
			if l.IsHidden(id) {
				hidden++
				continue
			}
			out.Tiles = append(out.Tiles, byID[id])
		}
		visible = append(visible, out)
	}
	return visible, hidden
}

// feedModules are the server apps whose items are in the person's feed.
func (s *Server) feedModules(t *auth.Tokens, l layout.Layout) []config.Enabled {
	var out []config.Enabled
	for _, m := range s.cfg.Modules {
		if m.Kind == modules.Server && t.HasRole(m.Repo) && l.InFeed(m.ID) {
			out = append(out, m)
		}
	}
	return out
}

// signedIn returns the session and fresh tokens, or sends the browser to sign in.
func (s *Server) signedIn(w http.ResponseWriter, r *http.Request) (*auth.Session, *auth.Tokens, bool) {
	sess, ok := s.session(r)
	if !ok {
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
		return nil, nil, false
	}
	t := s.tokens(r.Context(), sess)
	if t == nil {
		s.sessions.Delete(sess.ID)
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
		return nil, nil, false
	}
	return sess, t, true
}

// doneMessages are the notices after a customize action, by the done parameter.
var doneMessages = map[string]string{
	"reset":           "customize.done_reset",
	"default-saved":   "customize.done_default_saved",
	"default-cleared": "customize.done_default_cleared",
}

// customizeRow is one tile on the customize page.
type customizeRow struct {
	tile
	Hidden, InFeed, CanFeed, First, Last bool
}

type customizeGroup struct {
	Title string
	Rows  []customizeRow
}

func (s *Server) customize(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	lang := s.lang(r)
	l, custom := s.layoutOf(r.Context(), t)
	var view []customizeGroup
	for _, g := range s.groups(lang, t) {
		if len(g.Tiles) == 0 {
			continue
		}
		byID := map[string]tile{}
		for _, tl := range g.Tiles {
			byID[tl.ID] = tl
		}
		cg := customizeGroup{Title: g.Title}
		ids := l.Arrange(g.ids())
		for i, id := range ids {
			cg.Rows = append(cg.Rows, customizeRow{tile: byID[id], Hidden: l.IsHidden(id), InFeed: l.InFeed(id),
				CanFeed: g.Kind == modules.Server, First: i == 0, Last: i == len(ids)-1})
		}
		view = append(view, cg)
	}
	s.render(w, r, http.StatusOK, "customize", map[string]any{
		"Lang": lang, "Session": sess, "Groups": view, "Custom": custom,
		"IsAdmin": t.HasRoleNamed(s.cfg.ClientID, "admin"), "HasDefault": s.hasDefaultLayout(r.Context()),
		"Done": doneMessages[r.URL.Query().Get("done")],
	})
}

func (s *Server) customizePost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	ctx := r.Context()
	gs := s.groups(s.lang(r), t)
	id := r.PostFormValue("module")
	var g *group
	for i := range gs {
		if slices.Contains(gs[i].ids(), id) {
			g = &gs[i]
		}
	}
	l, _ := s.layoutOf(ctx, t)
	admin := t.HasRoleNamed(s.cfg.ClientID, "admin")
	var err error
	done, anchor := "", ""
	switch action := r.PostFormValue("action"); {
	case action == "reset":
		err, done = s.store.DeleteLayout(ctx, t.Subject), "reset"
	case action == "save-default" && admin:
		err, done = s.store.SaveSetting(ctx, defaultLayoutKey, l.JSON()), "default-saved"
	case action == "clear-default" && admin:
		err, done = s.store.DeleteSetting(ctx, defaultLayoutKey), "default-cleared"
	case g == nil:
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	default:
		switch action {
		case "up":
			l = l.Move(allIDs(gs), g.ids(), id, -1)
		case "down":
			l = l.Move(allIDs(gs), g.ids(), id, +1)
		case "hide":
			l = l.SetHidden(id, true)
		case "show":
			l = l.SetHidden(id, false)
		case "feed-on", "feed-off":
			if g.Kind != modules.Server {
				s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
				return
			}
			l = l.SetInFeed(id, action == "feed-on")
		default:
			s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
			return
		}
		err = s.store.SaveLayout(ctx, t.Subject, t.Email, l.Clean(knownIDs()).JSON())
		anchor = "#row-" + id
	}
	if err != nil {
		s.log.Error("saving the layout failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.feedCache.forget(sess.ID + "|")
	target := "/customize"
	if done != "" {
		target += "?done=" + done
	}
	http.Redirect(w, r, target+anchor, http.StatusSeeOther)
}

// feedRow is one feed entry ready for the page.
type feedRow struct {
	feed.Entry
	Name, Monogram, Link, Clock, EndClock string
}

type feedView struct {
	AllDay, Timed, Activity []feedRow
	Missing                 []string // names of apps whose feed is not available now
	Count                   int
}

// feedCache keeps a person's merged feed for a short time.
type feedCache struct {
	ttl time.Duration
	mu  sync.Mutex
	m   map[string]feedCacheEntry
}

type feedCacheEntry struct {
	v  feedView
	at time.Time
}

func (c *feedCache) get(key string) (feedView, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || c.ttl <= 0 || time.Since(e.at) > c.ttl {
		return feedView{}, false
	}
	return e.v, true
}

func (c *feedCache) put(key string, v feedView) {
	if c.ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]feedCacheEntry{}
	}
	if len(c.m) > 5000 {
		for k, e := range c.m {
			if time.Since(e.at) > c.ttl {
				delete(c.m, k)
			}
		}
	}
	c.m[key] = feedCacheEntry{v: v, at: time.Now()}
}

func (c *feedCache) forget(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.m {
		if strings.HasPrefix(k, prefix) {
			delete(c.m, k)
		}
	}
}

// today asks every app in the person's feed at the same time and merges the answers.
func (s *Server) today(ctx context.Context, sess *auth.Session, t *auth.Tokens, lang string) feedView {
	day := time.Now().In(s.cfg.TimeZone)
	l, _ := s.layoutOf(ctx, t)
	mods := s.feedModules(t, l)
	ids := make([]string, len(mods))
	for i, m := range mods {
		ids[i] = m.ID
	}
	key := sess.ID + "|" + lang + "|" + day.Format(time.DateOnly) + "|" + strings.Join(ids, ",")
	if v, ok := s.feedCache.get(key); ok {
		return v
	}
	type answer struct {
		m   config.Enabled
		f   *feed.Feed
		err error
	}
	answers := make([]answer, len(mods))
	var wg sync.WaitGroup
	for i, m := range mods {
		wg.Go(func() {
			f, err := s.feeds.Fetch(ctx, m.InternalURL, m.URL, t.AccessToken, lang, day)
			answers[i] = answer{m: m, f: f, err: err}
		})
	}
	wg.Wait()
	var entries []feed.Entry
	byID := map[string]config.Enabled{}
	var v feedView
	for _, a := range answers {
		byID[a.m.ID] = a.m
		switch {
		case errors.Is(a.err, feed.ErrNotSupported):
		case a.err != nil:
			if !errors.Is(a.err, feed.ErrForbidden) {
				s.log.Warn("feed failed", "module", a.m.ID, "err", a.err)
			}
			v.Missing = append(v.Missing, a.m.Name)
		default:
			for _, it := range a.f.Items {
				entries = append(entries, feed.Entry{Module: a.m.ID, Item: it})
			}
		}
	}
	d := feed.Merge(entries)
	row := func(e feed.Entry) feedRow {
		m := byID[e.Module]
		r := feedRow{Entry: e, Name: m.Name, Monogram: m.Monogram}
		if e.URL != "" {
			r.Link = m.SignInURL(e.URL)
		}
		if !e.AllDay {
			r.Clock = i18n.Clock(lang, e.Time)
			if e.End != nil {
				r.EndClock = i18n.Clock(lang, *e.End)
			}
		}
		return r
	}
	for _, e := range d.AllDay {
		v.AllDay = append(v.AllDay, row(e))
	}
	for _, e := range d.Timed {
		v.Timed = append(v.Timed, row(e))
	}
	for _, e := range d.Activity {
		v.Activity = append(v.Activity, row(e))
	}
	v.Count = d.Len()
	if len(v.Missing) == 0 {
		s.feedCache.put(key, v)
	}
	return v
}

// feedFragment is the "Today" feed that the dashboard loads after the page has appeared.
func (s *Server) feedFragment(w http.ResponseWriter, r *http.Request) {
	lang := s.lang(r)
	w.Header().Set("Cache-Control", "no-store")
	data := map[string]any{"Lang": lang}
	sess, ok := s.session(r)
	var t *auth.Tokens
	if ok {
		t = s.tokens(r.Context(), sess)
	}
	if t == nil {
		data["Message"] = "summary.signin"
	} else {
		data["Feed"] = s.today(r.Context(), sess, t, lang)
	}
	s.render(w, r, http.StatusOK, "feed", data)
}

// todayPage shows the feed as a page of its own, for browsers without JavaScript.
func (s *Server) todayPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	lang := s.lang(r)
	s.render(w, r, http.StatusOK, "today", map[string]any{
		"Lang": lang, "Session": sess, "Feed": s.today(r.Context(), sess, t, lang),
		"Today": i18n.Date(lang, time.Now().In(s.cfg.TimeZone)),
	})
}
