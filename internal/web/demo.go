package web

import (
	"context"
	"crypto/subtle"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/demo"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// Demos sends the example data requests of the integration contract to the apps.
type Demos interface {
	Do(ctx context.Context, method, baseURL, accessToken, lang, tz string) (demo.Status, error)
	Link(ctx context.Context, baseURL, accessToken string, links map[string]string) error
}

// demoRow is one app on the example data page.
type demoRow struct {
	config.Enabled
	State string // present, absent, unsupported, forbidden or unavailable
	Items int
	// Records are the addresses of the app's example records that other apps refer to.
	Records map[string]string
}

// roleModules are the server apps the person has a role in, in the suite's order.
func (s *Server) roleModules(t *auth.Tokens) []config.Enabled {
	var out []config.Enabled
	for _, m := range s.cfg.Modules {
		if m.Kind == modules.Server && t.HasRole(m.Repo) {
			out = append(out, m)
		}
	}
	return out
}

// demoAll sends one request to each of the apps at the same time.
func (s *Server) demoAll(ctx context.Context, method string, mods []config.Enabled, t *auth.Tokens, lang string) []demoRow {
	rows := make([]demoRow, len(mods))
	var wg sync.WaitGroup
	for i, m := range mods {
		wg.Go(func() {
			st, err := s.demos.Do(ctx, method, m.InternalURL, t.AccessToken, lang, s.cfg.TimeZone.String())
			row := demoRow{Enabled: m.In(lang), Items: st.Items, Records: st.RecordsOf(m.URL)}
			switch {
			case err == nil && st.Present:
				row.State = "present"
			case err == nil:
				row.State = "absent"
			case errors.Is(err, demo.ErrNotSupported):
				row.State = "unsupported"
			case errors.Is(err, demo.ErrForbidden):
				row.State = "forbidden"
			default:
				s.log.Warn("example data request failed", "module", m.ID, "method", method, "err", err)
				row.State = "unavailable"
			}
			rows[i] = row
		})
	}
	wg.Wait()
	return rows
}

// demoAdmin returns the session and tokens of a suite administrator, or answers the request itself.
func (s *Server) demoAdmin(w http.ResponseWriter, r *http.Request) (*auth.Session, *auth.Tokens, bool) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return nil, nil, false
	}
	if !t.HasRoleNamed(s.cfg.ClientID, "admin") {
		s.errorPage(w, r, http.StatusForbidden, "demo.admins_only")
		return nil, nil, false
	}
	return sess, t, true
}

// demoPage shows whether each app has example data, with buttons to add and remove it.
func (s *Server) demoPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.demoAdmin(w, r)
	if !ok {
		return
	}
	lang := s.lang(r)
	rows := s.demoAll(r.Context(), demo.Get, s.roleModules(t), t, lang)
	q := r.URL.Query()
	var failed []string
	for _, id := range strings.Split(q.Get("failed"), ",") {
		for _, row := range rows {
			if row.ID == id {
				failed = append(failed, row.Name)
			}
		}
	}
	done := map[string]string{"added": "demo.done_added", "removed": "demo.done_removed"}[q.Get("done")]
	s.render(w, r, http.StatusOK, "demo", map[string]any{
		"Lang": lang, "Session": sess, "Rows": rows, "Done": done, "Failed": strings.Join(failed, ", "),
		"Any": slices.ContainsFunc(rows, func(r demoRow) bool { return r.State == "present" }),
	})
}

// demoPost adds or removes the example data in every app the administrator has a role in.
func (s *Server) demoPost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.demoAdmin(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	method, done := "", ""
	switch r.PostFormValue("action") {
	case "add":
		method, done = demo.Add, "added"
	case "remove":
		method, done = demo.Remove, "removed"
	default:
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	// Ask first which apps have the example data endpoint: an older app version would refuse the request in
	// another way, which is not a failure; the page says that the version has no example data.
	lang := s.lang(r)
	var mods []config.Enabled
	var failed []string
	for _, row := range s.demoAll(r.Context(), demo.Get, s.roleModules(t), t, lang) {
		switch row.State {
		case "present", "absent":
			mods = append(mods, row.Enabled)
		case "forbidden", "unavailable":
			failed = append(failed, row.ID)
		}
	}
	rows := s.demoAll(r.Context(), method, mods, t, lang)
	for _, row := range rows {
		if row.State != "present" && row.State != "absent" {
			failed = append(failed, row.ID)
		}
	}
	if method == demo.Add {
		s.linkDemos(r.Context(), rows, t)
	}
	slices.SortFunc(failed, func(a, b string) int { return s.moduleIndex(a) - s.moduleIndex(b) })
	// Every person's numbers, day, notifications and calendar may have changed.
	s.cache.Forget("")
	s.feedCache.forget("")
	s.noticeCache.forget("")
	s.calendars.forgetAll()
	q := url.Values{"done": {done}}
	if len(failed) > 0 {
		q.Set("failed", strings.Join(failed, ","))
	}
	http.Redirect(w, r, "/demo?"+q.Encode(), http.StatusSeeOther)
}

// linkDemos tells the apps the addresses of each other's example records, so that an example draft of Contract
// Reminder opens the quotation it was made from. Only now does every app have its records, so this is a second round.
// The links are an extra: an app that does not take them, or fails, shows its records without them.
func (s *Server) linkDemos(ctx context.Context, rows []demoRow, t *auth.Tokens) {
	links := map[string]string{}
	for _, row := range rows {
		maps.Copy(links, row.Records)
	}
	if len(links) == 0 {
		return
	}
	var wg sync.WaitGroup
	for _, row := range rows {
		if row.State != "present" {
			continue
		}
		wg.Go(func() {
			err := s.demos.Link(ctx, row.InternalURL, t.AccessToken, links)
			if err != nil && !errors.Is(err, demo.ErrNotSupported) {
				s.log.Warn("example data links failed", "module", row.ID, "err", err)
			}
		})
	}
	wg.Wait()
}

// moduleIndex is the place of an app in the suite's order.
func (s *Server) moduleIndex(id string) int {
	return slices.IndexFunc(s.cfg.Modules, func(m config.Enabled) bool { return m.ID == id })
}
