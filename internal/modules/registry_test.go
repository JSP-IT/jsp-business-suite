package modules

import (
	"slices"
	"strings"
	"testing"
)

func TestRegistryIsComplete(t *testing.T) {
	r, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Apps) != len(All) {
		t.Errorf("%d apps in the registry, %d in All", len(r.Apps), len(All))
	}
	for i, p := range r.Apps {
		if p.ID != All[i].ID {
			t.Errorf("app %d is %s, want %s", i, p.ID, All[i].ID)
		}
	}
}

// The check finds what a careless change would leave out.
func TestCheckFindsMistakes(t *testing.T) {
	for want, spoil := range map[string]func(*Registry){
		"price-list-builder: no assessment": func(r *Registry) {
			r.Apps = slices.DeleteFunc(r.Apps, func(p *Profile) bool { return p.ID == "pricelists" })
		},
		"business-checklists: the mode isolated has not been":   func(r *Registry) { delete(r.Apps[0].Modes, Isolated) },
		"business-checklists: owns nothing":                     func(r *Registry) { r.Apps[0].Owns = nil },
		`business-checklists and meeting-minutes both own`:      func(r *Registry) { r.Apps[1].Owns = append(r.Apps[1].Owns, r.Apps[0].Owns[0]) },
		"business-checklists: every app works alone":            func(r *Registry) { r.Apps[0].Modes[Standalone].Status = NotSupported },
		"business-checklists: an app with a server is assessed": func(r *Registry) { r.Apps[0].Modes[Isolated].Status = NotApplicable },
		`business-checklists: data "device" does not fit`:       func(r *Registry) { r.Apps[0].Data = DataDevice },
		"supported without a test":                              func(r *Registry) { r.Apps[0].Modes[ServerMode].Tests = nil },
		"business-checklists: 7 connections":                    func(r *Registry) { r.Apps[0].NoIntegrations = "none" },
		"integration tasks is there twice":                      func(r *Registry) { r.Integrations = append(r.Integrations, r.Integrations[0]) },
		`integration tasks: data_flow ""`:                       func(r *Registry) { r.Integrations[0].DataFlow = "" },
		"integration tasks: owner is empty":                     func(r *Registry) { r.Integrations[0].Owner = "" },
		`integration tasks: unknown app "crm"`:                  func(r *Registry) { r.Integrations[0].To = append(r.Integrations[0].To, "crm") },
		"customer-management":                                   func(r *Registry) { r.Integrations[0].Tests = []string{"customer-management:test/a.ts"} },
	} {
		r, err := read()
		if err != nil {
			t.Fatal(err)
		}
		spoil(r)
		if got := strings.Join(r.Check(), "\n"); !strings.Contains(got, want) {
			t.Errorf("want %q in:\n%s", want, got)
		}
	}
}

// What is made but not released is not shown as supported.
func TestEffective(t *testing.T) {
	p := &Profile{Verified: "0.8.3", Modes: map[Mode]*Support{
		Isolated: {Status: Supported, Since: "0.9.0"}, Headless: {Status: Supported, Since: "0.8.3"}, Local: {Status: NotSupported},
	}}
	if p.Effective(Isolated) != Next || p.Works(Isolated) || !p.Works(Headless) || p.Effective(Local) != NotSupported || p.Effective(Offline) != NotVerified {
		t.Errorf("isolated %s, headless %s, local %s, offline %s", p.Effective(Isolated), p.Effective(Headless), p.Effective(Local), p.Effective(Offline))
	}
	p.Verified = "0.10.0"
	if !p.Works(Isolated) {
		t.Error("released, but not shown")
	}
}
