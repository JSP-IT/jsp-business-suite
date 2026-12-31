package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/JSP-IT/jsp-business-suite/internal/modules"
)

var symbols = map[modules.Status]string{
	modules.Supported: "✅", modules.Partial: "🟡", modules.NotSupported: "–", modules.NotApplicable: "n/a", modules.Next: "🔜",
	modules.Planned: "🗓️", modules.NotVerified: "❔",
}

var statusNames = map[modules.Status]string{
	modules.Supported: "Supported", modules.Partial: "Partially supported", modules.NotSupported: "Not supported",
	modules.NotApplicable: "Not applicable", modules.Next: "In the next version", modules.Planned: "Planned", modules.NotVerified: "Not verified",
}

var modeNames = map[modules.Mode]string{
	modules.Standalone: "Standalone", modules.ServerMode: "Server", modules.Local: "Local", modules.Offline: "Offline",
	modules.Isolated: "Isolated", modules.Headless: "Headless", modules.Suite: "Suite",
}

type table struct{ strings.Builder }

func newTable(head ...string) *table {
	t := &table{}
	t.row(head...)
	for range head {
		t.WriteString("| --- ")
	}
	t.WriteString("|\n")
	return t
}

func (t *table) row(cells ...string) {
	for _, c := range cells {
		t.WriteString("| " + strings.ReplaceAll(strings.ReplaceAll(c, "\n", " "), "|", `\|`) + " ")
	}
	t.WriteString("|\n")
}

func repoLink(m modules.Module) string { return "[" + m.Name + "](" + m.RepoURL() + ")" }

func names(ids []string) string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		m, _ := modules.ByID(id)
		out = append(out, m.Name)
	}
	return strings.Join(out, ", ")
}

func bullets(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, "; ")
}

func code(items []string) string {
	out := make([]string, 0, len(items))
	for _, i := range items {
		out = append(out, "`"+i+"`")
	}
	return strings.Join(out, ", ")
}

func sourceLinks(items []string) string {
	out := make([]string, 0, len(items))
	for _, i := range items {
		repo, path, _ := strings.Cut(i, ":")
		out = append(out, fmt.Sprintf("[%s: %s](https://github.com/JSP-IT/%s/blob/main/%s)", repo, path[strings.LastIndex(path, "/")+1:], repo, path))
	}
	return strings.Join(out, ", ")
}

// matrix is the compatibility table of the operating modes.
func matrix(r *modules.Registry) string {
	t := &table{}
	t.WriteString("| Application | Standalone | Server | Local | Offline | Isolated | Headless | Suite |\n| --- | :-: | :-: | :-: | :-: | :-: | :-: | :-: |\n")
	seen := map[modules.Status]bool{}
	for _, p := range r.Apps {
		cells := []string{repoLink(p.Module)}
		for _, m := range modules.Modes {
			s := p.Effective(m)
			seen[s] = true
			cells = append(cells, symbols[s])
		}
		t.row(cells...)
	}
	t.WriteString("\n")
	var legend []string
	for _, s := range []modules.Status{modules.Supported, modules.Partial, modules.Next, modules.NotSupported, modules.NotApplicable, modules.Planned, modules.NotVerified} {
		if seen[s] {
			legend = append(legend, symbols[s]+" "+strings.ToLower(statusNames[s][:1])+statusNames[s][1:])
		}
	}
	t.WriteString(strings.Join(legend, " · ") + "\n")
	return t.String()
}

// versions tells which released versions the table was checked against.
func versions(r *modules.Registry) string {
	t := newTable("Application", "Checked version", "Checked on", "Comes with the next version")
	for _, p := range r.Apps {
		var next []string
		for _, m := range modules.Modes {
			if p.Effective(m) == modules.Next {
				next = append(next, modeNames[m]+" ("+p.Modes[m].Since+")")
			}
		}
		t.row(p.Name, fmt.Sprintf("[%s](%s/releases/tag/v%s)", p.Verified, p.RepoURL(), p.Verified), p.VerifiedOn, strings.Join(next, ", "))
	}
	return t.String()
}

// modesByApp is a section for every app.
func modesByApp(r *modules.Registry) string {
	var b strings.Builder
	for _, p := range r.Apps {
		fmt.Fprintf(&b, "### %s\n\n[JSP-IT/%s](%s), checked in version %s. Made with: %s.\n\n", p.Name, p.Repo, p.RepoURL(), p.Verified, p.Stack)
		m := newTable("Mode", "Support", "In this app")
		for _, mode := range modules.Modes {
			s := p.Modes[mode]
			e := p.Effective(mode)
			support := symbols[e] + " " + statusNames[e]
			if e == modules.Next {
				support += " (" + s.Since + ")"
			}
			m.row(modeNames[mode], support, s.Note)
		}
		b.WriteString(m.String() + "\n")
		f := newTable("", "")
		for _, kv := range [][2]string{
			{"Default mode", p.DefaultMode}, {"Runs on", p.Platforms}, {"Installed alone", p.Install}, {"Internet", p.Internet}, {"Local network", p.Network},
			{"Sign-in", p.Accounts}, {"Where the data is", p.Storage}, {"Owns", bullets(p.Owns)}, {"Refers to", bullets(p.References)},
			{"Connections out", bullets(p.Outbound)}, {"Synchronization", p.Sync}, {"Backup and restore", p.Backup},
			{"Optional connections", integrationNames(r, p.ID)}, {"Settings", code(p.Settings)}, {"Limitations", bullets(p.Limits)}, {"Tests", testList(p)},
		} {
			if kv[1] != "" {
				f.row("**"+kv[0]+"**", kv[1])
			}
		}
		b.WriteString(f.String() + "\n")
		s := newTable("When", "What happens")
		for _, c := range p.Situations {
			s.row(c.When, c.Then)
		}
		b.WriteString(s.String() + "\n")
	}
	return b.String()
}

func testList(p *modules.Profile) string {
	var out []string
	for _, m := range modules.Modes {
		if s := p.Modes[m]; len(s.Tests) > 0 {
			var l []string
			for _, t := range s.Tests {
				l = append(l, fmt.Sprintf("[%s](%s/blob/main/%s)", t[strings.LastIndex(t, "/")+1:], p.RepoURL(), t))
			}
			out = append(out, modeNames[m]+": "+strings.Join(l, ", "))
		}
	}
	return strings.Join(out, ". ")
}

func integrationNames(r *modules.Registry, id string) string {
	out, in := r.PairsOf(id)
	var n []string
	for _, p := range slices.Concat(out, in) {
		if l := fmt.Sprintf("[%s](app-connections.md#%s)", p.Integration.Name, slugOf(p.Integration.Name)); !slices.Contains(n, l) {
			n = append(n, l)
		}
	}
	if len(n) == 0 {
		return "none"
	}
	return strings.Join(n, ", ")
}

func slugOf(heading string) string {
	return strings.ReplaceAll(slugDrop.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
}

// owners is the table of who owns what.
func owners(r *modules.Registry) string {
	t := newTable("Record", "Owner", "Where it is stored")
	stores := map[string]string{modules.DataServer: "On the server", modules.DataBrowser: "In the browser, or on the server in server mode", modules.DataDevice: "On the device"}
	for _, p := range r.Apps {
		for _, e := range p.Owns {
			t.row(e, repoLink(p.Module), stores[p.Data])
		}
	}
	return t.String()
}

// status of a connection for the public.
func status(in *modules.Integration) string { return symbols[in.Status] + " " + statusNames[in.Status] }

// benefits is the table for customers.
func benefits(r *modules.Registry) string {
	t := newTable("Application", "Works with", "Business benefit", "Status")
	for _, in := range r.Integrations {
		to := in.To
		label := names(to)
		if len(to) > 4 {
			label = "most of the other apps"
		}
		if slices.Contains(in.Kinds, "file") {
			label += " (file)"
		}
		if in.ID == "customer-lookup" {
			label = names(to)
		}
		t.row(names(in.From), label, in.Benefit, status(in))
	}
	return t.String()
}

var arrows = map[string]string{"to_provider": "→", "to_initiator": "←", "both": "⇄"}

var columns = []struct {
	title string
	ids   []string
}{
	{"Tasks and meetings", []string{"checklists", "onboarding", "booking", "meetings", "calendar", "staff"}},
	{"Customers, sales and money", []string{"customers", "quotes", "contracts", "invoices", "pricelists", "cashflow", "expenses"}},
	{"Projects, hours and journeys", []string{"projects", "timesheet", "mileage"}},
	{"Documents, equipment, stock and shifts", []string{"documents", "equipment", "stock", "handovers"}},
}

// whoUsesWhom is one table for each group of apps that are used.
func whoUsesWhom(r *modules.Registry) string {
	var b strings.Builder
	pairs := r.Pairs()
	placed := map[string]bool{}
	for _, c := range columns {
		fmt.Fprintf(&b, "#### %s\n\n| Uses ↓ / is used → ", c.title)
		for _, id := range c.ids {
			m, _ := modules.ByID(id)
			fmt.Fprintf(&b, "| %s ", m.Name)
			placed[id] = true
		}
		b.WriteString("|\n| --- " + strings.Repeat("| :-: ", len(c.ids)) + "|\n")
		for _, p := range r.Apps {
			cells, any := []string{}, false
			for _, id := range c.ids {
				var marks []string
				for _, q := range pairs {
					if q.From.ID == p.ID && q.To.ID == id {
						marks = append(marks, q.Mark+" "+arrows[q.DataFlow])
					}
				}
				any = any || len(marks) > 0
				cells = append(cells, strings.Join(marks, "<br>"))
			}
			if any {
				fmt.Fprintf(&b, "| **%s** | %s |\n", p.Name, strings.Join(cells, " | "))
			}
		}
		b.WriteString("\n")
	}
	for _, p := range pairs {
		if !placed[p.To.ID] {
			// A table without the app would hide the connection; the check of the documents stops here.
			fmt.Fprintf(&b, "**%s has no column in scripts/appdocs/tables.go**\n", p.To.Name)
		}
	}
	return b.String()
}

var partNames = map[string]string{
	"sign_in": "shared sign-in", "summary": "figures", "feed": "today", "agenda": "calendar", "notifications": "notifications", "suite_bar": "bell in the app",
	"demo": "example data", "transfer": "moving to another server", "download": "download page",
}

// allApps lists every app with its connections in both directions, files and part of the dashboard.
func allApps(r *modules.Registry) string {
	t := newTable("Application", "Uses", "Is used by", "Files", "In the dashboard")
	for _, p := range r.Apps {
		out, in := r.PairsOf(p.ID)
		var parts []string
		for _, d := range p.Dashboard {
			parts = append(parts, partNames[d])
		}
		t.row(repoLink(p.Module), partners(out, true), partners(in, false), bullets(p.Files), strings.Join(parts, ", "))
	}
	return t.String()
}

func partners(pairs []modules.Pair, to bool) string {
	var out []string
	for _, p := range pairs {
		n := p.From.Name
		if to {
			n = p.To.Name
		}
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return "–"
	}
	return strings.Join(out, ", ")
}

// technical has a row for every connection. The app that asks is not always the one that sends the data.
func technical(r *modules.Registry) string {
	t := newTable("Initiating app", "Data source", "Data destination", "Method", "Purpose", "Status")
	for _, in := range r.Integrations {
		from, to := names(in.From), names(in.To)
		src, dst := from, to
		switch in.DataFlow {
		case "to_initiator":
			src, dst = to, from
		case "both":
			dst = to + "; the answer or status back"
		}
		t.row(from, src, dst, in.Method, fmt.Sprintf("[%s](#%s)", in.Name, slugOf(in.Name)), status(in))
	}
	return t.String()
}

// details is a section for every integration.
func details(r *modules.Registry) string {
	var b strings.Builder
	for _, in := range r.Integrations {
		var kinds []string
		for _, k := range in.Kinds {
			kinds = append(kinds, modules.Kinds[k])
		}
		contract := "[integration contract](" + in.Contract + ")"
		if repo, anchor, ok := strings.Cut(in.Contract, "#"); ok && !strings.HasSuffix(repo, ".md") {
			contract = fmt.Sprintf("[README of %s](https://github.com/JSP-IT/%s#%s)", repo, repo, anchor)
		}
		fmt.Fprintf(&b, "### %s\n\n%s\n\n*Example:* %s\n\n", in.Name, in.Benefit, in.Example)
		t := newTable("", "")
		direction := map[string]string{"to_provider": "From the initiating app to the other", "to_initiator": "From the other app to the initiating app", "both": "To the other app, and an answer or status back when asked"}[in.DataFlow]
		for _, kv := range [][2]string{
			{"Identifier", "`" + in.ID + "`"}, {"Initiating app", names(in.From)}, {"Other app", names(in.To)}, {"Type", strings.Join(kinds, ", ")},
			{"Data", in.Entities}, {"Direction of the data", direction}, {"Owner", in.Owner}, {"Method", in.Method + " (" + contract + ")"}, {"Sign-in", in.Auth}, {"Roles", in.Roles},
			{"Started by", in.Trigger}, {"If it fails", in.Failure}, {"Duplicates", in.Duplicates}, {"Network", in.Network}, {"Isolated mode", in.Isolated},
			{"Without a connection", in.OfflineNote}, {"Settings", in.Settings}, {"Code", sourceLinks(in.Sources)}, {"Tests", sourceLinks(in.Tests)}, {"Journeys", code(in.Journeys)},
		} {
			if kv[1] != "" {
				t.row("**"+kv[0]+"**", kv[1])
			}
		}
		b.WriteString(t.String() + "\n")
	}
	return b.String()
}

// connectionsByApp is a section for every app, also for those that are connected to none.
func connectionsByApp(r *modules.Registry) string {
	var b strings.Builder
	for _, p := range r.Apps {
		fmt.Fprintf(&b, "### %s\n\n", p.Name)
		out, in := r.PairsOf(p.ID)
		if len(out)+len(in) == 0 {
			fmt.Fprintf(&b, "**No connections to other apps.** %s\n\n", p.NoIntegrations)
		} else {
			b.WriteString("Every connection is optional, and the app works without the others.\n\n")
		}
		list := func(title string, pairs []modules.Pair, to bool) {
			if len(pairs) == 0 {
				return
			}
			fmt.Fprintf(&b, "**%s**\n\n", title)
			var done []string
			for _, q := range pairs {
				if slices.Contains(done, q.ID) {
					continue
				}
				done = append(done, q.ID)
				var same []modules.Pair
				for _, s := range pairs {
					if s.ID == q.ID {
						same = append(same, s)
					}
				}
				fmt.Fprintf(&b, "- [%s](#%s), with %s. %s\n", q.Integration.Name, slugOf(q.Integration.Name), partners(same, to), q.Entities)
			}
			b.WriteString("\n")
		}
		list("Uses", out, true)
		list("Is used", in, false)
		t := newTable("", "")
		other := ""
		isolated := ""
		for _, c := range p.Situations {
			switch c.When {
			case "Another app is away":
				other = c.Then
			case "Isolated mode is turned on":
				isolated = c.Then
			}
		}
		if len(out)+len(in) == 0 {
			isolated = ""
		}
		for _, kv := range [][2]string{
			{"Owns", bullets(p.Owns)}, {"Files", bullets(p.Files)}, {"When another app is away", other}, {"In isolated mode", isolated}, {"Synchronization", p.Sync},
		} {
			if kv[1] != "" {
				t.row("**"+kv[0]+"**", kv[1])
			}
		}
		b.WriteString(t.String() + "\n")
	}
	return b.String()
}
