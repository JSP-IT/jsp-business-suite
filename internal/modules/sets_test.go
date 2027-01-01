package modules

import (
	"regexp"
	"slices"
	"testing"
)

// The sets as decided: a change to a set is a change here too.
func TestSetsTable(t *testing.T) {
	want := map[string][]string{
		"office":       {"meetings", "booking", "contracts", "documents", "onboarding", "staff", "timesheet", "mileage", "customers", "quotes", "pricelists", "projects", "invoices", "calendar", "expenses", "cashflow", "csvtoolbox"},
		"trades":       {"customers", "quotes", "pricelists", "projects", "invoices", "contracts", "checklists", "documents", "staff", "timesheet", "mileage", "equipment", "stock", "calendar", "expenses", "cashflow"},
		"cleaning":     {"checklists", "handovers", "customers", "quotes", "pricelists", "invoices", "contracts", "equipment", "documents", "onboarding", "staff", "timesheet", "mileage", "calendar"},
		"retail":       {"stock", "pricelists", "checklists", "handovers", "calendar", "contracts", "onboarding", "staff", "timesheet", "expenses", "cashflow", "csvtoolbox"},
		"hospitality":  {"handovers", "checklists", "stock", "documents", "onboarding", "staff", "timesheet", "calendar", "contracts", "expenses", "cashflow"},
		"care":         {"handovers", "checklists", "documents", "onboarding", "staff", "timesheet", "mileage", "equipment", "meetings", "calendar", "contracts", "expenses"},
		"education":    {"booking", "calendar", "meetings", "equipment", "documents", "onboarding", "staff", "timesheet", "customers", "quotes", "invoices", "contracts"},
		"operations":   {"handovers", "checklists", "equipment", "stock", "documents", "onboarding", "staff", "timesheet", "mileage", "projects", "meetings", "calendar", "contracts"},
		"events":       {"equipment", "customers", "quotes", "pricelists", "projects", "invoices", "calendar", "booking", "checklists", "contracts", "staff", "timesheet", "mileage", "expenses", "cashflow"},
		"associations": {"meetings", "calendar", "booking", "equipment", "checklists", "contracts", "documents", "cashflow", "mileage", "csvtoolbox"},
		AllSet:         nil,
	}
	if len(Sets) != len(want) {
		t.Fatalf("%d sets, want %d", len(Sets), len(want))
	}
	for _, s := range Sets {
		apps, ok := want[s.ID]
		if !ok || !slices.Equal(s.Apps, apps) {
			t.Errorf("%s: %v, want %v", s.ID, s.Apps, apps)
		}
	}
	if Sets[len(Sets)-1].ID != AllSet {
		t.Error("the set of every app is not last")
	}
}

func TestSetsAreValid(t *testing.T) {
	idPattern := regexp.MustCompile(`^[a-z]+$`)
	seen := map[string]bool{}
	for _, s := range Sets {
		if !idPattern.MatchString(s.ID) || seen[s.ID] {
			t.Errorf("set id %q is not valid or is taken", s.ID)
		}
		seen[s.ID] = true
		if s.Name.FI == "" || s.Name.EN == "" || s.Description.FI == "" || s.Description.EN == "" {
			t.Errorf("%s: a name or description is missing", s.ID)
		}
		apps := map[string]bool{}
		for _, id := range s.Apps {
			if _, ok := ByID(id); !ok || apps[id] {
				t.Errorf("%s: unknown or repeated app %q", s.ID, id)
			}
			apps[id] = true
		}
		if s.ID != AllSet && len(s.Apps) == 0 {
			t.Errorf("%s has no apps", s.ID)
		}
	}
}

// Every app belongs to at least one industry set: an app added to the suite needs a decision about its sets.
func TestEveryAppIsInAnIndustrySet(t *testing.T) {
	for _, m := range All {
		if !slices.ContainsFunc(Sets, func(s Set) bool { return s.ID != AllSet && slices.Contains(s.Apps, m.ID) }) {
			t.Errorf("%s is in no industry set", m.ID)
		}
	}
}

func TestSetLookup(t *testing.T) {
	all := SetOf("")
	if all.ID != AllSet || SetOf("no-such-set").ID != AllSet || SetOf("retail").ID != "retail" {
		t.Fatal("SetOf")
	}
	for _, m := range All {
		if !all.Has(m.ID) {
			t.Errorf("the set of every app lacks %s", m.ID)
		}
	}
	retail, ok := SetByID("retail")
	if !ok || !retail.Has("stock") || retail.Has("quotes") {
		t.Errorf("retail: %+v", retail)
	}
	if _, ok := SetByID(""); ok {
		t.Error("an empty id is a set")
	}
	if retail.Name.In("fi") != "Kauppa ja myymälät" || retail.Name.In("en") != "Retail and shops" || retail.Name.In("sv") != "Retail and shops" {
		t.Errorf("names: %+v", retail.Name)
	}
}
