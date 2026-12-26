package modules

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The registry tells, for every app in All, in which operating modes it works, which records it owns and how it is
// connected to the others. The dashboard shows a part of it, and scripts/appdocs writes the public tables from it.
//
//go:embed registry
var registryFS embed.FS

// Mode is an operating mode or a deployment characteristic of docs/operating-modes.md.
type Mode string

// The modes, in the order of the compatibility table.
const (
	Standalone Mode = "standalone"
	ServerMode Mode = "server"
	Local      Mode = "local"
	Offline    Mode = "offline"
	Isolated   Mode = "isolated"
	Headless   Mode = "headless"
	Suite      Mode = "suite"
)

// Modes lists every mode in the order of the compatibility table.
var Modes = []Mode{Standalone, ServerMode, Local, Offline, Isolated, Headless, Suite}

// Status tells how far something is supported.
type Status string

// The statuses. NotSupported is a decision or a lack, NotApplicable something that the app's kind has no use for.
const (
	Supported     Status = "supported"
	Partial       Status = "partial"
	NotSupported  Status = "not_supported"
	NotApplicable Status = "not_applicable"
	Planned       Status = "planned"
	NotVerified   Status = "not_verified"
	// Next is not written in the registry: it is what Effective gives for something that is made but not released.
	Next Status = "next"
)

var statuses = []Status{Supported, Partial, NotSupported, NotApplicable, Planned, NotVerified}

// Support is an app's answer to one mode.
type Support struct {
	Status Status   `json:"status"`
	Since  string   `json:"since,omitempty"` // the first version that has it, when it is newer than the first release
	Note   string   `json:"note"`
	Tests  []string `json:"tests,omitempty"` // paths in the app's repository
}

// Where an app keeps its data.
const (
	DataServer  = "server"            // in the app's own database on the server
	DataBrowser = "browser_or_server" // in the person's browser, or with server mode on the server
	DataDevice  = "device"            // on the person's own computer or phone
	DataNone    = "none"              // nothing but settings: the app works on the person's files
)

// How an app takes part in the shared sign-in.
const (
	SignInShared     = "shared"      // own accounts, the shared sign-in, or both
	SignInServerMode = "server_mode" // only in server mode; local mode has no accounts
	SignInConnection = "connection"  // only for the connection to another app
	SignInNone       = "none"
)

// What an app gives the dashboard.
var dashboardParts = []string{"sign_in", "summary", "feed", "agenda", "notifications", "suite_bar", "demo", "transfer", "download"}

// Case tells what happens in one situation, such as a missing connection.
type Case struct {
	When string `json:"when"`
	Then string `json:"then"`
}

// Profile is an app's entry in the registry.
type Profile struct {
	ID          string            `json:"id"`
	Verified    string            `json:"verified"`   // the released version that the entry was checked against
	VerifiedOn  string            `json:"checked_on"` // the day of the check
	Stack       string            `json:"stack"`
	Platforms   string            `json:"platforms"`
	Install     string            `json:"install"` // how to install it without the suite
	DefaultMode string            `json:"default_mode"`
	Modes       map[Mode]*Support `json:"modes"`
	Data        string            `json:"data"`
	SignIn      string            `json:"sign_in_kind"`
	Internet    string            `json:"internet"`
	Network     string            `json:"network"`
	Accounts    string            `json:"accounts"`
	Storage     string            `json:"storage"`
	Owns        []string          `json:"owns"`
	References  []string          `json:"references,omitempty"`
	Outbound    []string          `json:"outbound,omitempty"`
	Sync        string            `json:"sync"`
	Backup      string            `json:"backup"`
	Settings    []string          `json:"settings,omitempty"`
	Files       []string          `json:"files,omitempty"`
	Limits      []string          `json:"limits"`
	Situations  []Case            `json:"situations"`
	Dashboard   []string          `json:"dashboard"`
	// NoIntegrations says why the app is connected to no other app. Exactly the apps without one have it.
	NoIntegrations string `json:"no_integrations,omitempty"`

	Module `json:"-"`
}

// Integration is one kind of connection between apps. Every app in From can use every app in To, unless Except names
// the pair.
type Integration struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	From        []string `json:"from"`             // the apps that start it
	To          []string `json:"to"`               // the apps that answer, or take the file
	Except      []string `json:"except,omitempty"` // "from>to" pairs that do not exist
	Kinds       []string `json:"kinds"`
	DataFlow    string   `json:"data_flow"` // "to_provider", "to_initiator" or "both"
	Mark        string   `json:"mark"`      // the word in the table of who uses whom
	Entities    string   `json:"entities"`
	Benefit     string   `json:"benefit"` // for a customer, without technical words
	Example     string   `json:"example"`
	Owner       string   `json:"owner"`
	Method      string   `json:"method"`
	Auth        string   `json:"auth"`
	Roles       string   `json:"roles"`
	Trigger     string   `json:"trigger"`
	Failure     string   `json:"failure"`
	Duplicates  string   `json:"duplicates"`
	Network     string   `json:"network"`
	Isolated    string   `json:"isolated"`
	OfflineNote string   `json:"offline"`
	Settings    string   `json:"settings"`
	Status      Status   `json:"status"`
	Contract    string   `json:"contract"` // where it is described: a file in docs/ or an app's page
	Sources     []string `json:"sources"`  // repository:path
	Tests       []string `json:"tests"`    // repository:path
	Journeys    []string `json:"journeys,omitempty"`
}

// Kinds of integrations, with their names in docs/app-connections.md.
var Kinds = map[string]string{
	"lookup":     "Read-only lookup",
	"submission": "Data submission",
	"file":       "Explicit import/export",
	"snapshot":   "Historical snapshot",
	"workflow":   "Workflow integration",
	"status":     "Status lookup",
}

// Pair is a connection between two apps.
type Pair struct {
	From, To Module
	*Integration
}

// Registry is the checked content of the registry.
type Registry struct {
	Apps         []*Profile // in the order of All
	Integrations []*Integration
}

// Load reads and checks the registry once.
var Load = sync.OnceValues(func() (*Registry, error) {
	r, err := read()
	if err != nil {
		return nil, err
	}
	if problems := r.Check(); len(problems) > 0 {
		return nil, fmt.Errorf("app registry:\n%s", strings.Join(problems, "\n"))
	}
	return r, nil
})

func decode(name string, v any) error {
	b, err := registryFS.ReadFile("registry/" + name)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("%s: more than one value", name)
	}
	return nil
}

func read() (*Registry, error) {
	r := &Registry{}
	files, err := registryFS.ReadDir("registry/apps")
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		p := &Profile{}
		if err := decode("apps/"+f.Name(), p); err != nil {
			return nil, err
		}
		if p.ID+".json" != f.Name() {
			return nil, fmt.Errorf("apps/%s has the id %q", f.Name(), p.ID)
		}
		m, ok := ByID(p.ID)
		if !ok {
			return nil, fmt.Errorf("apps/%s: no such app in modules.go", f.Name())
		}
		p.Module = m
		r.Apps = append(r.Apps, p)
	}
	index := func(p *Profile) int { return slices.IndexFunc(All, func(m Module) bool { return m.ID == p.ID }) }
	slices.SortFunc(r.Apps, func(a, b *Profile) int { return index(a) - index(b) })
	return r, decode("integrations.json", &r.Integrations)
}

// App finds an app's entry.
func (r *Registry) App(id string) (*Profile, bool) {
	i := slices.IndexFunc(r.Apps, func(p *Profile) bool { return p.ID == id })
	if i < 0 {
		return nil, false
	}
	return r.Apps[i], true
}

// Pairs lists every connection between two apps, in the order of the integrations and the apps.
func (r *Registry) Pairs() []Pair {
	var out []Pair
	for _, in := range r.Integrations {
		for _, f := range in.From {
			for _, t := range in.To {
				if f == t || slices.Contains(in.Except, f+">"+t) {
					continue
				}
				from, _ := ByID(f)
				to, _ := ByID(t)
				out = append(out, Pair{from, to, in})
			}
		}
	}
	return out
}

// PairsOf lists the connections that the app starts, and those that others start to it.
func (r *Registry) PairsOf(id string) (out, in []Pair) {
	for _, p := range r.Pairs() {
		switch id {
		case p.From.ID:
			out = append(out, p)
		case p.To.ID:
			in = append(in, p)
		}
	}
	return out, in
}

// Effective is the status of a mode in the released version: something made after it is Next.
func (p *Profile) Effective(m Mode) Status {
	s := p.Modes[m]
	if s == nil {
		return NotVerified
	}
	if s.Since != "" && (s.Status == Supported || s.Status == Partial) && newer(s.Since, p.Verified) {
		return Next
	}
	return s.Status
}

// Works tells whether the released version has the mode, fully or in part.
func (p *Profile) Works(m Mode) bool {
	s := p.Effective(m)
	return s == Supported || s == Partial
}

// newer tells whether version a is later than b. Both are checked to be of the form 1.2.3.
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(x), len(y)) {
		n, _ := strconv.Atoi(x[i])
		m, _ := strconv.Atoi(y[i])
		if n != m {
			return n > m
		}
	}
	return false
}

var (
	versionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	dayPattern     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	sourcePattern  = regexp.MustCompile(`^([a-z0-9-]+):[A-Za-z0-9_./*()-]+$`)
)

// Check returns what is missing or contradictory in the registry. A new app in All fails here until its operating modes,
// the ownership of its data and its integrations have been assessed.
func (r *Registry) Check() []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	for _, m := range All {
		if _, ok := r.App(m.ID); !ok {
			add("%s: no assessment; add internal/modules/registry/apps/%s.json (docs/new-app-checklist.md)", m.Repo, m.ID)
		}
	}
	owners := map[string]string{}
	for _, p := range r.Apps {
		p.check(func(format string, args ...any) { add("%s: "+format, append([]any{p.Repo}, args...)...) })
		for _, e := range p.Owns {
			if o, taken := owners[strings.ToLower(e)]; taken {
				add("%s and %s both own %q: every record has one owner", o, p.Repo, e)
			}
			owners[strings.ToLower(e)] = p.Repo
		}
		from, to := r.PairsOf(p.ID)
		if n := len(from) + len(to); (n == 0) != (p.NoIntegrations != "") {
			add("%s: %d connections to other apps, but no_integrations is %q", p.Repo, n, p.NoIntegrations)
		}
	}
	ids := map[string]bool{}
	pairs := map[string]bool{}
	for _, in := range r.Integrations {
		if ids[in.ID] {
			add("integration %s is there twice", in.ID)
		}
		ids[in.ID] = true
		in.check(func(format string, args ...any) { add("integration %s: "+format, append([]any{in.ID}, args...)...) })
	}
	for _, p := range r.Pairs() {
		key := p.From.ID + ">" + p.To.ID + " " + p.Mark
		if pairs[key] {
			add("integration %s: %s is there twice", p.ID, key)
		}
		pairs[key] = true
	}
	return out
}

func (p *Profile) check(add func(string, ...any)) {
	for name, v := range map[string]string{"stack": p.Stack, "platforms": p.Platforms, "install": p.Install, "default_mode": p.DefaultMode,
		"internet": p.Internet, "network": p.Network, "accounts": p.Accounts, "storage": p.Storage, "sync": p.Sync, "backup": p.Backup} {
		if strings.TrimSpace(v) == "" {
			add("%s is empty", name)
		}
	}
	if !versionPattern.MatchString(p.Verified) || !dayPattern.MatchString(p.VerifiedOn) {
		add("verified %q and checked_on %q must be a version and a day", p.Verified, p.VerifiedOn)
	}
	if len(p.Limits) == 0 || len(p.Situations) == 0 {
		add("limits and situations are needed")
	}
	if len(p.Owns) == 0 && p.Data != DataNone {
		add("owns nothing, although it keeps data")
	}
	for _, m := range Modes {
		s := p.Modes[m]
		switch {
		case s == nil:
			add("the mode %s has not been assessed", m)
		case !slices.Contains(statuses, s.Status):
			add("the mode %s has the unknown status %q", m, s.Status)
		case s.Note == "":
			add("the mode %s has no reason or note", m)
		case s.Since != "" && !versionPattern.MatchString(s.Since):
			add("the mode %s is said to be since %q", m, s.Since)
		case s.Status == Supported && len(s.Tests) == 0:
			add("the mode %s is said to be supported without a test; use not_verified or partial", m)
		}
	}
	if len(p.Modes) > len(Modes) {
		add("%d modes, although there are %d", len(p.Modes), len(Modes))
	}
	if len(p.Modes) < len(Modes) {
		return
	}
	is := func(m Mode, s ...Status) bool { return slices.Contains(s, p.Modes[m].Status) }
	if !is(Standalone, Supported) {
		add("every app works alone, without the suite")
	}
	if !is(Suite, Supported, Partial) {
		add("an app of the suite has some place in it")
	}
	server, local, offline := is(ServerMode, Supported, Partial), is(Local, Supported, Partial), is(Offline, Supported, Partial)
	if !server && !local && !offline {
		add("works in none of server, local and offline")
	}
	if server && is(Isolated, NotApplicable) {
		add("an app with a server is assessed for isolated mode")
	}
	if !server && !is(Isolated, NotApplicable) {
		add("isolated mode is for apps with a server")
	}
	want := map[string]bool{DataServer: server && !local && !offline, DataBrowser: local, DataDevice: offline, DataNone: offline}
	if ok, known := want[p.Data]; !known || !ok {
		add("data %q does not fit the modes", p.Data)
	}
	if !slices.Contains([]string{SignInShared, SignInServerMode, SignInConnection, SignInNone}, p.SignIn) {
		add("sign_in_kind %q", p.SignIn)
	}
	for _, d := range p.Dashboard {
		if !slices.Contains(dashboardParts, d) {
			add("dashboard part %q", d)
		}
	}
	if len(p.Dashboard) == 0 || slices.Contains(p.Dashboard, "download") != (p.Kind == Download) {
		add("dashboard %v does not fit an app of its kind", p.Dashboard)
	}
}

func (in *Integration) check(add func(string, ...any)) {
	for name, v := range map[string]string{"id": in.ID, "name": in.Name, "mark": in.Mark, "entities": in.Entities, "benefit": in.Benefit, "example": in.Example,
		"owner": in.Owner, "method": in.Method, "auth": in.Auth, "roles": in.Roles, "trigger": in.Trigger, "failure": in.Failure,
		"duplicates": in.Duplicates, "network": in.Network, "isolated": in.Isolated, "offline": in.OfflineNote, "settings": in.Settings, "contract": in.Contract} {
		if strings.TrimSpace(v) == "" {
			add("%s is empty", name)
		}
	}
	if !slices.Contains([]string{"to_provider", "to_initiator", "both"}, in.DataFlow) {
		add("data_flow %q", in.DataFlow)
	}
	if !slices.Contains(statuses, in.Status) {
		add("status %q", in.Status)
	}
	if len(in.Kinds) == 0 {
		add("no kind")
	}
	for _, k := range in.Kinds {
		if Kinds[k] == "" {
			add("unknown kind %q", k)
		}
	}
	if len(in.From) == 0 || len(in.To) == 0 {
		add("both ends are needed")
	}
	for _, id := range slices.Concat(in.From, in.To) {
		if _, ok := ByID(id); !ok {
			add("unknown app %q", id)
		}
	}
	for _, e := range in.Except {
		f, t, ok := strings.Cut(e, ">")
		if !ok || !slices.Contains(in.From, f) || !slices.Contains(in.To, t) {
			add("except %q names no pair of it", e)
		}
	}
	if len(in.Sources) == 0 || in.Status == Supported && len(in.Tests) == 0 {
		add("sources are needed, and tests for a supported integration")
	}
	for _, s := range slices.Concat(in.Sources, in.Tests) {
		m := sourcePattern.FindStringSubmatch(s)
		if m == nil || !slices.ContainsFunc(All, func(a Module) bool { return a.Repo == m[1] }) {
			add("source or test %q is not repository:path of an app", s)
		}
	}
}
