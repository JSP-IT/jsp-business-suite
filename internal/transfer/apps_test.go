package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestAppsExportAndStatus(t *testing.T) {
	var auth, lang string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, lang = r.Header.Get("Authorization"), r.Header.Get("Accept-Language")
		switch r.URL.Path {
		case "/ok/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"contract-reminder","format":"contract-reminder-suite-export","formatVersion":1,"counts":{"contracts":2},"data":{"contracts":[{"id":1},{"id":2}]}}`)
		case "/other/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"meeting-minutes","format":"x","formatVersion":1}`)
		case "/broken/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"contract-reminder",`)
		case "/forbidden/api/suite/export", "/forbidden/api/suite/import":
			w.WriteHeader(http.StatusForbidden)
		case "/ok/api/suite/import":
			io.WriteString(w, `{"contract":1,"app":"contract-reminder","empty":false,"blocking":{"contracts":3},"demo":true,"accepts":[{"format":"contract-reminder-suite-export","formatVersions":[1]}],"importedFrom":"abc"}`)
		case "/down/api/suite/export":
			w.WriteHeader(http.StatusBadGateway)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	c := &Apps{}
	ctx := context.Background()
	ex, err := c.Export(ctx, ts.URL+"/ok", "contract-reminder", "tok", "fi")
	if err != nil {
		t.Fatal(err)
	}
	if ex.Format != "contract-reminder-suite-export" || ex.FormatVersion != 1 || ex.Counts["contracts"] != 2 || !json.Valid(ex.Document) {
		t.Errorf("export %+v", ex)
	}
	if auth != "Bearer tok" || lang != "fi" {
		t.Errorf("headers %q %q", auth, lang)
	}
	for base, want := range map[string]error{"/other": ErrInvalid, "/broken": ErrInvalid, "/forbidden": ErrForbidden,
		"/old": ErrNotSupported, "/down": ErrUnavailable} {
		if _, err := c.Export(ctx, ts.URL+base, "contract-reminder", "tok", "fi"); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", base, err, want)
		}
	}

	st, err := c.Status(ctx, ts.URL+"/ok", "contract-reminder", "tok", "en")
	if err != nil {
		t.Fatal(err)
	}
	if st.Empty || st.Blocking["contracts"] != 3 || !st.Demo || st.ImportedFrom == nil || *st.ImportedFrom != "abc" {
		t.Errorf("status %+v", st)
	}
	if !st.Accept("contract-reminder-suite-export", 1) || st.Accept("contract-reminder-suite-export", 2) || st.Accept("x", 1) {
		t.Error("accepts")
	}
	if _, err := c.Status(ctx, ts.URL+"/ok", "meeting-minutes", "tok", "en"); !errors.Is(err, ErrInvalid) {
		t.Errorf("status of another app: %v", err)
	}
	if _, err := c.Status(ctx, ts.URL+"/forbidden", "contract-reminder", "tok", "en"); !errors.Is(err, ErrForbidden) {
		t.Errorf("forbidden status: %v", err)
	}
}

// The apps that joined in 0.6.0 answer with their own ids, formats and kinds of records.
func TestAppsOf060(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/equipment/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"equipment-checkout","format":"equipment-checkout-suite-export","formatVersion":1,`+
				`"counts":{"categories":4,"equipment":12,"borrowers":5,"loans":9,"reminderDeliveries":2,"auditEvents":40},"data":{}}`)
		case "/equipment/api/suite/import":
			io.WriteString(w, `{"contract":1,"app":"equipment-checkout","empty":false,"blocking":{"loans":3},"demo":false,`+
				`"accepts":[{"format":"equipment-checkout-suite-export","formatVersions":[1]}],"importedFrom":null}`)
		case "/handovers/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"handover-log","format":"handover-log-suite-export","formatVersion":1,`+
				`"counts":{"teams":3,"workAreas":6,"templates":2,"handovers":14,"followUps":8,"amendments":2,"auditEntries":60},"data":{}}`)
		case "/handovers/api/suite/import":
			io.WriteString(w, `{"contract":1,"app":"handover-log","empty":true,"blocking":{},"demo":true,`+
				`"accepts":[{"format":"handover-log-suite-export","formatVersions":[1]}],"importedFrom":null}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	c := &Apps{}
	ctx := context.Background()
	eq, err := c.Export(ctx, ts.URL+"/equipment", "equipment-checkout", "tok", "fi")
	if err != nil || eq.Format != "equipment-checkout-suite-export" || eq.Counts["loans"] != 9 || eq.Counts["auditEvents"] != 40 {
		t.Errorf("equipment export %+v %v", eq, err)
	}
	if st, err := c.Status(ctx, ts.URL+"/equipment", "equipment-checkout", "tok", "fi"); err != nil || st.Empty || st.Blocking["loans"] != 3 ||
		!st.Accept("equipment-checkout-suite-export", 1) || st.ImportedFrom != nil {
		t.Errorf("equipment status %+v %v", st, err)
	}
	hl, err := c.Export(ctx, ts.URL+"/handovers", "handover-log", "tok", "en")
	if err != nil || hl.Format != "handover-log-suite-export" || hl.Counts["handovers"] != 14 || hl.Counts["followUps"] != 8 {
		t.Errorf("handover export %+v %v", hl, err)
	}
	if st, err := c.Status(ctx, ts.URL+"/handovers", "handover-log", "tok", "en"); err != nil || !st.Empty || !st.Demo ||
		len(st.Blocking) != 0 || !st.Accept("handover-log-suite-export", 1) {
		t.Errorf("handover status %+v %v", st, err)
	}
	// An answer of one app is never taken for the other's.
	if _, err := c.Export(ctx, ts.URL+"/equipment", "handover-log", "tok", "fi"); !errors.Is(err, ErrInvalid) {
		t.Errorf("equipment's export as handover-log's: %v", err)
	}
}

// Cashflow Planner, a server app since 0.8.0, answers with its own id, format and kinds of records.
func TestCashflowPlanner(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/suite/export":
			io.WriteString(w, `{"contract":1,"app":"cashflow-planner","format":"cashflow-planner-suite-export","formatVersion":1,"appVersion":"0.2.0",`+
				`"users":[],"counts":{"categories":11,"scenarios":4,"items":18,"actuals":41},"data":{"format":"cashflow-planner-backup","formatVersion":1}}`)
		case "/api/suite/import":
			io.WriteString(w, `{"contract":1,"app":"cashflow-planner","empty":false,"blocking":{"items":18,"actuals":41,"scenarios":3},"demo":true,`+
				`"accepts":[{"format":"cashflow-planner-suite-export","formatVersions":[1]}],"importedFrom":null}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	c := &Apps{}
	ctx := context.Background()
	cf, err := c.Export(ctx, ts.URL, "cashflow-planner", "tok", "fi")
	if err != nil || cf.Format != "cashflow-planner-suite-export" || cf.Counts["items"] != 18 || cf.Counts["actuals"] != 41 {
		t.Errorf("cashflow export %+v %v", cf, err)
	}
	if st, err := c.Status(ctx, ts.URL, "cashflow-planner", "tok", "fi"); err != nil || st.Empty || !st.Demo || st.Blocking["scenarios"] != 3 ||
		!st.Accept("cashflow-planner-suite-export", 1) || st.Accept("cashflow-planner-suite-export", 2) {
		t.Errorf("cashflow status %+v %v", st, err)
	}
	if _, err := c.Export(ctx, ts.URL, "price-list-builder", "tok", "fi"); !errors.Is(err, ErrInvalid) {
		t.Errorf("Cashflow Planner's export as Price List Builder's: %v", err)
	}
}

func TestAppsImport(t *testing.T) {
	var got map[string]json.RawMessage
	answer, status := "", http.StatusOK
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request %s %q", r.Method, r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	defer ts.Close()
	c := &Apps{}
	ctx := context.Background()
	doc := json.RawMessage(`{"contract":1,"app":"contract-reminder","data":{"n":"ä"}}`)
	rewrites := []Rewrite{{From: "https://a.old", To: "https://a.new"}}

	answer = `{"contract":1,"app":"contract-reminder","imported":{"contracts":2},"users":{"matched":1,"created":3}}`
	res, err := c.Import(ctx, ts.URL, "contract-reminder", "tok", "fi", "id-1", doc, rewrites)
	if err != nil {
		t.Fatal(err)
	}
	if res.Imported["contracts"] != 2 || res.Users.Matched != 1 || res.Users.Created != 3 {
		t.Errorf("result %+v", res)
	}
	if string(got["contract"]) != "1" || string(got["exportId"]) != `"id-1"` || string(got["document"]) != string(doc) ||
		string(got["urlRewrites"]) != `[{"from":"https://a.old","to":"https://a.new"}]` {
		t.Errorf("body %v", got)
	}
	if _, err := c.Import(ctx, ts.URL, "contract-reminder", "tok", "fi", "id-1", doc, nil); err != nil || string(got["urlRewrites"]) != "[]" {
		t.Errorf("no rewrites: %v %s", err, got["urlRewrites"])
	}

	status, answer = http.StatusConflict, `{"error":"not_empty","blocking":{"contracts":4}}`
	_, err = c.Import(ctx, ts.URL, "contract-reminder", "tok", "fi", "id-1", doc, nil)
	var ne *NotEmptyError
	if !errors.As(err, &ne) || ne.Blocking["contracts"] != 4 {
		t.Errorf("not empty: %v", err)
	}
	status, answer = http.StatusBadRequest, `{"error":"invalid_document","detail":"contract 3 refers to partner 9, which is not in the document"}`
	_, err = c.Import(ctx, ts.URL, "contract-reminder", "tok", "fi", "id-1", doc, nil)
	var re *RejectedError
	if !errors.As(err, &re) || re.Code != "invalid_document" || re.Detail == "" {
		t.Errorf("rejected: %v", err)
	}
	status, answer = http.StatusRequestEntityTooLarge, ""
	if _, err := c.Import(ctx, ts.URL, "contract-reminder", "tok", "fi", "id-1", doc, nil); !errors.Is(err, ErrAppTooLarge) {
		t.Errorf("too large: %v", err)
	}
}

func TestRewrites(t *testing.T) {
	src := Source{PortalURL: "https://old.example", Apps: map[string]string{
		"contract-reminder":  "https://contracts.old.example/",
		"meeting-minutes":    "https://meetings.same.example",
		"business-calendar":  "https://calendar.old.example",
		"price-list-builder": "https://pricelists.old.example",
	}}
	here := map[string]string{
		"contract-reminder": "https://contracts.new.example",
		"meeting-minutes":   "https://meetings.same.example",
		"business-calendar": "https://calendar.new.example",
		// price-list-builder is not in use here: nothing to rewrite to.
	}
	got := Rewrites(src, "https://new.example", here)
	want := []Rewrite{
		{From: "https://contracts.old.example", To: "https://contracts.new.example"},
		{From: "https://calendar.old.example", To: "https://calendar.new.example"},
		{From: "https://old.example", To: "https://new.example"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("rewrites\n%v\nwant\n%v", got, want)
	}
	// The apps of 0.6.0 move like the others.
	src.Apps["equipment-checkout"] = "https://equipment.old.example"
	src.Apps["handover-log"] = "https://handovers.old.example"
	here["equipment-checkout"] = "https://equipment.new.example"
	here["handover-log"] = "https://handovers.new.example"
	got = Rewrites(src, "https://new.example", here)
	if len(got) != 5 || !slices.Contains(got, Rewrite{From: "https://equipment.old.example", To: "https://equipment.new.example"}) ||
		!slices.Contains(got, Rewrite{From: "https://handovers.old.example", To: "https://handovers.new.example"}) ||
		got[len(got)-1].From != "https://old.example" {
		t.Errorf("rewrites with the apps of 0.6.0: %v", got)
	}
	if got := Rewrites(Source{PortalURL: "https://x.example"}, "https://x.example", nil); len(got) != 0 {
		t.Errorf("same installation: %v", got)
	}
}
