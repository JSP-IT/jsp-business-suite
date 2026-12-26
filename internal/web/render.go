package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
)

var pageNames = []string{"welcome", "home", "error", "customize", "setup", "today", "demo", "calendar", "transfer", "transfer_check",
	"transfer_result", "notifications", "notify_settings", "messages", "downloads", "apps"}

// asset is the address of a static file. It has a mark of the file's content, so a browser never runs an old script or
// style with a new page, whatever it has kept.
func asset(name string) (string, error) {
	b, err := staticFS.ReadFile("static/" + name)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return "/static/" + name + "?v=" + hex.EncodeToString(sum[:6]), nil
}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"t":     i18n.T,
		"asset": asset,
		"version": func() string {
			return s.version
		},
		"organization": func() string {
			return s.cfg.Organization
		},
		"join": strings.Join,
		// dict passes several values to a sub-template: dict "Lang" $.Lang "Row" .
		"dict": func(kv ...any) (map[string]any, error) {
			if len(kv)%2 != 0 {
				return nil, errors.New("dict needs pairs")
			}
			m := make(map[string]any, len(kv)/2)
			for i := 0; i < len(kv); i += 2 {
				k, ok := kv[i].(string)
				if !ok {
					return nil, errors.New("dict keys are strings")
				}
				m[k] = kv[i+1]
			}
			return m, nil
		},
	}
	s.pages = map[string]*template.Template{}
	for _, name := range pageNames {
		// Every page can show the feed (the "today" page does) and the choice of the app set (the first-run step and
		// the layout editor do), and the facts about an app (the page about the apps and the download page do).
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html",
			"templates/feed.html", "templates/appset.html", "templates/appfacts.html")
		if err != nil {
			return fmt.Errorf("template %s: %w", name, err)
		}
		s.pages[name] = t
	}
	t, err := template.New("summary.html").Funcs(funcs).ParseFS(templateFS, "templates/summary.html")
	if err != nil {
		return fmt.Errorf("template summary: %w", err)
	}
	s.pages["summary"] = t
	if t, err = template.New("feed.html").Funcs(funcs).ParseFS(templateFS, "templates/feed.html"); err != nil {
		return fmt.Errorf("template feed: %w", err)
	}
	s.pages["feed"] = t
	return nil
}

// render writes a page. The page is rendered to a buffer first, so a template error gives a clean 500.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, name string, data map[string]any) {
	t, ok := s.pages[name]
	if !ok {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if _, ok := data["Lang"]; !ok {
		data["Lang"] = s.lang(r)
	}
	data["Path"] = r.URL.RequestURI()
	if sess, ok := data["Session"].(*auth.Session); ok && sess != nil {
		// The top bar's bell and the administrators' messages.
		s.chrome(r, sess, data)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		s.log.Error("render failed", "page", name, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, status int, key string) {
	s.render(w, r, status, "error", map[string]any{"Message": key, "Status": status})
}
