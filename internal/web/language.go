package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

const (
	langCookie = "suite_lang"
	// langChosenCookie marks that the language was chosen while nobody was signed in, so the next sign-in keeps it for
	// the person. Without it, langCookie may be older than the person's choice in another browser or in an app.
	langChosenCookie = "suite_lang_chosen"
)

// lang picks the language: the signed-in person's own choice, which holds in the whole suite, then the browser's.
func (s *Server) lang(r *http.Request) string {
	if sess, ok := s.session(r); ok {
		if t := sess.Tokens(); t != nil {
			if l := s.personLang(r, t.Subject); l != "" {
				return l
			}
		}
	}
	return s.browserLang(r)
}

// browserLang is the language of a browser nobody has signed in with: the cookie, then Accept-Language, then the default.
func (s *Server) browserLang(r *http.Request) string {
	if c, err := r.Cookie(langCookie); err == nil && i18n.Supported(c.Value) {
		return c.Value
	}
	return i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"), s.cfg.Language)
}

// personLang is the language the person has chosen, or "" when they have not.
func (s *Server) personLang(r *http.Request, subject string) string {
	l, err := s.store.Language(r.Context(), subject)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		s.log.Warn("reading a person's language failed", "err", err)
	}
	return l
}

func (s *Server) setLangCookie(w http.ResponseWriter, lang string) {
	http.SetCookie(w, &http.Cookie{Name: langCookie, Value: lang, Path: "/", MaxAge: 365 * 24 * 3600,
		Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode})
}

// language is the switch of the dashboard's pages.
func (s *Server) language(w http.ResponseWriter, r *http.Request) {
	if l := r.URL.Query().Get("lang"); i18n.Supported(l) {
		s.setLangCookie(w, l)
		if sess, ok := s.session(r); !ok {
			s.setCookie(w, langChosenCookie, "1", 3600, http.SameSiteLaxMode)
		} else if t := sess.Tokens(); t != nil {
			if err := s.store.SaveLanguage(r.Context(), t.Subject, l); err != nil {
				s.log.Error("saving a person's language failed", "err", err)
			}
		}
	}
	http.Redirect(w, r, localPath(r.URL.Query().Get("next")), http.StatusSeeOther)
}

// signedInLang brings the person's language and the browser's together when a person has signed in: a choice made on the
// way in, or the first one, is kept for the person; otherwise the browser follows the person.
func (s *Server) signedInLang(w http.ResponseWriter, r *http.Request, subject string) {
	_, err := r.Cookie(langChosenCookie)
	chosen := err == nil
	if chosen {
		s.setCookie(w, langChosenCookie, "", -1, http.SameSiteLaxMode)
	}
	if l := s.personLang(r, subject); l != "" && !chosen {
		s.setLangCookie(w, l)
		return
	}
	if err := s.store.SaveLanguage(r.Context(), subject, s.browserLang(r)); err != nil {
		s.log.Error("saving a person's language failed", "err", err)
	}
}

// suiteBarLanguage keeps the language the person chose in an app, for the dashboard and the other apps.
func (s *Server) suiteBarLanguage(w http.ResponseWriter, r *http.Request) {
	s.cors(w, r)
	w.Header().Set("Cache-Control", "no-store")
	lang := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language"), s.cfg.Language)
	t, ok := s.bearer(w, r, lang)
	if !ok {
		return
	}
	var body struct {
		Language string `json:"language"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || !i18n.Supported(body.Language) {
		apiError(w, http.StatusBadRequest, "invalid_request", i18n.T(lang, "api.language"))
		return
	}
	if err := s.store.SaveLanguage(r.Context(), t.Subject, body.Language); err != nil {
		s.log.Error("saving a person's language failed", "err", err)
		apiError(w, http.StatusInternalServerError, "internal", i18n.T(lang, "error.save_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
