package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

// appFact is one line about an app: a question and its answer.
type appFact struct{ Label, Value string }

// appInfo is an app on the page About the apps.
type appInfo struct {
	modules.Module
	Description string
	Facts       []appFact
	DetailsURL  string
}

// appFacts tells in a few lines what a person or an administrator wants to know before taking an app into use. It
// describes the app as it is in the suite, from the registry.
func appFacts(lang string, reg *modules.Registry, p *modules.Profile) []appFact {
	server, offline := "no", "no"
	switch {
	case p.Data == modules.DataServer:
		server = "yes"
	case p.Data == modules.DataBrowser:
		server = "shared"
		if p.Works(modules.Offline) && p.Effective(modules.Offline) == modules.Supported {
			offline = "alone"
		}
	case p.Works(modules.Offline):
		offline = "yes"
	}
	internet := "network"
	if server == "no" {
		internet = "install"
	}
	out, in := reg.PairsOf(p.ID)
	var with []string
	for _, q := range slices.Concat(out, in) {
		other := q.To.In(lang).Name
		if q.To.ID == p.ID {
			other = q.From.In(lang).Name
		}
		if !slices.Contains(with, other) {
			with = append(with, other)
		}
	}
	slices.Sort(with)
	names := strings.Join(with, ", ")
	if names == "" {
		names = i18n.T(lang, "apps.with.none")
	}
	facts := []appFact{
		{i18n.T(lang, "apps.alone"), i18n.T(lang, "apps.alone.yes")},
		{i18n.T(lang, "apps.server"), i18n.T(lang, "apps.server."+server)},
		{i18n.T(lang, "apps.internet"), i18n.T(lang, "apps.internet."+internet)},
		{i18n.T(lang, "apps.offline"), i18n.T(lang, "apps.offline."+offline)},
		{i18n.T(lang, "apps.data"), i18n.T(lang, "apps.data."+p.Data)},
		{i18n.T(lang, "apps.signin"), i18n.T(lang, "apps.signin."+p.SignIn)},
		{i18n.T(lang, "apps.with"), names},
	}
	// The documentation, the releases and their files have the English name.
	if p.In(lang).Name != p.Name {
		facts = append(facts, appFact{i18n.T(lang, "apps.english_name"), p.Name})
	}
	return facts
}

// aboutApp collects what is told about one app.
func aboutApp(lang string, reg *modules.Registry, p *modules.Profile) appInfo {
	return appInfo{Module: p.In(lang), Description: i18n.T(lang, "desc."+p.ID), Facts: appFacts(lang, reg, p),
		DetailsURL: "https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/operating-modes.md#" + strings.ReplaceAll(strings.ToLower(p.Name), " ", "-")}
}

// appsPage tells about every app of the suite, also those that this installation or the person does not have.
func (s *Server) appsPage(w http.ResponseWriter, r *http.Request) {
	sess, _, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	reg, err := modules.Load()
	if err != nil {
		s.log.Error("app registry", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.internal")
		return
	}
	lang := s.lang(r)
	groups := []struct {
		Title string
		Apps  []appInfo
	}{{Title: "home.apps"}, {Title: "home.downloads"}}
	for _, p := range reg.Apps {
		i := 0
		if p.Kind == modules.Download {
			i = 1
		}
		groups[i].Apps = append(groups[i].Apps, aboutApp(lang, reg, p))
	}
	s.render(w, r, http.StatusOK, "apps", map[string]any{"Lang": lang, "Session": sess, "Groups": groups})
}
