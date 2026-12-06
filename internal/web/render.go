package web

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"

	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
)

var pageNames = []string{"welcome", "home", "error"}

func (s *Server) parseTemplates() error {
	funcs := template.FuncMap{
		"t": i18n.T,
		"version": func() string {
			return s.version
		},
		"organization": func() string {
			return s.cfg.Organization
		},
	}
	s.pages = map[string]*template.Template{}
	for _, name := range pageNames {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html")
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
