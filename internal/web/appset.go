package web

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// setChoice is one industry app set in the radio group of the first-run step and the layout editor.
type setChoice struct {
	ID, Name, Description string
	Apps                  string // the names of the set's apps in this installation
	Checked               bool
}

// setChoices lists the sets in lang, with current checked. Each set names the apps it has in this installation.
func (s *Server) setChoices(lang string, current modules.Set) []setChoice {
	out := make([]setChoice, 0, len(modules.Sets))
	for _, set := range modules.Sets {
		c := setChoice{ID: set.ID, Name: set.Name.In(lang), Description: set.Description.In(lang), Checked: set.ID == current.ID}
		if set.ID != modules.AllSet {
			var names []string
			for _, m := range modules.All {
				if set.Has(m.ID) && s.available(m) {
					names = append(names, m.In(lang).Name)
				}
			}
			c.Apps = strings.Join(names, ", ")
		}
		out = append(out, c)
	}
	return out
}

// available tells whether the dashboard can show the module in this installation.
func (s *Server) available(m modules.Module) bool {
	if m.Kind == modules.Download {
		return s.cfg.Downloads
	}
	_, ok := s.cfg.Module(m.ID)
	return ok
}

// setupPage is the first-run step "What does your business do?", which an administrator gets once while the
// organisation's app set has never been chosen. It can be opened again later; the layout editor has the same
// choice.
func (s *Server) setupPage(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if !t.HasRoleNamed(s.cfg.ClientID, "admin") {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	lang := s.lang(r)
	set, _ := s.appSet(r.Context())
	s.render(w, r, http.StatusOK, "setup", map[string]any{
		"Lang": lang, "Session": sess, "SetChoices": s.setChoices(lang, set),
	})
}

// appSetSave stores the organisation's app set. Administrators only, with the session's CSRF token. The forms of
// the first-run step and the layout editor post it (browsers without JavaScript have no PUT); PUT answers 204.
// "Skip" on the first-run step stores the set of every app, so the step is not shown again.
func (s *Server) appSetSave(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	csrf := r.PostFormValue("csrf")
	if csrf == "" {
		csrf = r.Header.Get("X-CSRF-Token")
	}
	if subtle.ConstantTimeCompare([]byte(csrf), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	if !t.HasRoleNamed(s.cfg.ClientID, "admin") {
		s.errorPage(w, r, http.StatusForbidden, "appset.admins_only")
		return
	}
	id := r.PostFormValue("set")
	if r.PostFormValue("action") == "skip" {
		id = modules.AllSet
	}
	if _, ok := modules.SetByID(id); !ok {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	if err := s.store.SaveSetting(r.Context(), appSetKey, []byte(id)); err != nil {
		s.log.Error("saving the app set failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.log.Info("app set chosen", "set", id, "subject", t.Subject)
	// Everyone's Today and calendar may now ask other apps.
	s.feedCache.forget("")
	s.calendars.forgetAll()
	if r.Method == http.MethodPut {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	target := "/"
	if r.PostFormValue("from") == "customize" {
		target = "/customize?done=set-saved"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
