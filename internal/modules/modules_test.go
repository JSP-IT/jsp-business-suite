package modules

import (
	"regexp"
	"testing"
)

func TestModulesAreDistinct(t *testing.T) {
	// The id is a host name, a CSS class and, in upper case, the prefix of the settings.
	idPattern := regexp.MustCompile(`^[a-z]+$`)
	ids, repos, monograms := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, m := range All {
		if !idPattern.MatchString(m.ID) || len(m.Monogram) != 2 || m.Name == "" || m.Repo == "" {
			t.Errorf("module %+v", m)
		}
		if ids[m.ID] || repos[m.Repo] || monograms[m.Monogram] {
			t.Errorf("%s: id, repository or monogram is taken", m.ID)
		}
		ids[m.ID], repos[m.Repo], monograms[m.Monogram] = true, true, true
		if (m.Kind == Download) != (m.Platforms != "") {
			t.Errorf("%s: platforms belong to the downloads only", m.ID)
		}
		if m.IsServer() == (m.Kind != Server) {
			t.Errorf("%s: kind %d", m.ID, m.Kind)
		}
	}
}

func TestAppsOf060(t *testing.T) {
	for id, want := range map[string]Module{
		"equipment": {ID: "equipment", Repo: "equipment-checkout", Name: "Equipment Checkout", Monogram: "EQ", Kind: Server},
		"handovers": {ID: "handovers", Repo: "handover-log", Name: "Handover Log", Monogram: "HL", Kind: Server},
		// A browser app in 0.6.0 and 0.7.0, a server app (server mode) since 0.8.0.
		"cashflow": {ID: "cashflow", Repo: "cashflow-planner", Name: "Cashflow Planner", Monogram: "CF", Kind: Server},
	} {
		if m, ok := ByID(id); !ok || m != want {
			t.Errorf("%s: %+v", id, m)
		}
	}
	if m, _ := ByID("equipment"); m.EnvPrefix() != "EQUIPMENT" || m.RepoURL() != "https://github.com/JSP-IT/equipment-checkout" {
		t.Errorf("equipment: %q %q", m.EnvPrefix(), m.RepoURL())
	}
}
