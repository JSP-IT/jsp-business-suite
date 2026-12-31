// Package modules lists the JSP-IT apps the suite knows about.
package modules

// Kind tells how a module is used.
type Kind int

const (
	// Server modules run in the suite, sign people in through Keycloak and report a summary.
	Server Kind = iota
	// Download modules are desktop or mobile apps that people install themselves.
	Download
)

// Module describes one app.
type Module struct {
	ID        string // short id, also the host name prefix and the settings prefix (in upper case)
	Repo      string // GitHub repository under JSP-IT, and the Keycloak client id of server modules
	Name      string // the name in English, also in the documentation
	NameFi    string // the name in Finnish, as the app calls itself
	Monogram  string // two letters for the tile
	Kind      Kind
	Platforms string // for downloads, e.g. "Windows, macOS, Linux"
	// TestSigned tells that an earlier release had an APK signed with a test key, which later ones cannot replace.
	TestSigned bool
}

// In gives the module with its name in lang ("fi" or "en"). People see each app by one name: the one that the app calls
// itself in the same language.
func (m Module) In(lang string) Module {
	if lang == "fi" && m.NameFi != "" {
		m.Name = m.NameFi
	}
	return m
}

// IsServer tells whether the module signs people in through Keycloak and answers the suite endpoints.
func (m Module) IsServer() bool { return m.Kind == Server }

// RepoURL is the module's repository on GitHub.
func (m Module) RepoURL() string { return "https://github.com/JSP-IT/" + m.Repo }

// ReleasesURL is the page that has the module's latest downloads.
func (m Module) ReleasesURL() string { return m.RepoURL() + "/releases/latest" }

// EnvPrefix is the prefix of the module's settings, e.g. CONTRACTS for CONTRACTS_URL.
func (m Module) EnvPrefix() string {
	b := []byte(m.ID)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

// All lists every module in the order the dashboard shows them.
var All = []Module{
	{ID: "checklists", Repo: "business-checklists", Name: "Business Checklists", NameFi: "Tarkistuslistat", Monogram: "BC", Kind: Server},
	{ID: "meetings", Repo: "meeting-minutes", Name: "Meeting Minutes", NameFi: "Kokousmuistio", Monogram: "MM", Kind: Server},
	{ID: "booking", Repo: "office-booking", Name: "Office Booking", NameFi: "Tilavaraus", Monogram: "OB", Kind: Server},
	{ID: "contracts", Repo: "contract-reminder", Name: "Contract Reminder", NameFi: "Sopimusmuistuttaja", Monogram: "CR", Kind: Server},
	{ID: "documents", Repo: "document-expiry-tracker", Name: "Document Expiry Tracker", NameFi: "Asiakirjaseuranta", Monogram: "DE", Kind: Server},
	{ID: "onboarding", Repo: "employee-onboarding", Name: "Employee Onboarding", NameFi: "Perehdytys", Monogram: "EO", Kind: Server},
	{ID: "quotes", Repo: "quotation-calculator", Name: "Quotation Calculator", NameFi: "Tarjouslaskuri", Monogram: "QC", Kind: Server},
	{ID: "calendar", Repo: "business-calendar", Name: "Business Calendar", NameFi: "Vuosikello", Monogram: "CA", Kind: Server},
	{ID: "pricelists", Repo: "price-list-builder", Name: "Price List Builder", NameFi: "Hinnastotyökalu", Monogram: "PL", Kind: Server},
	{ID: "equipment", Repo: "equipment-checkout", Name: "Equipment Checkout", NameFi: "Lainausrekisteri", Monogram: "EQ", Kind: Server},
	{ID: "handovers", Repo: "handover-log", Name: "Handover Log", NameFi: "Vuoronvaihto", Monogram: "HL", Kind: Server},
	{ID: "cashflow", Repo: "cashflow-planner", Name: "Cashflow Planner", NameFi: "Kassavirtasuunnittelu", Monogram: "CF", Kind: Server},
	{ID: "staff", Repo: "staff-manager", Name: "Staff Manager", NameFi: "Henkilöstö", Monogram: "SM", Kind: Server},
	{ID: "timesheet", Repo: "timesheet", Name: "Timesheet", NameFi: "Tuntikirjaus", Monogram: "TS", Kind: Server},
	{ID: "customers", Repo: "customer-management", Name: "Customer Management", NameFi: "Asiakkuudenhallinta", Monogram: "CM", Kind: Server},
	{ID: "projects", Repo: "project-management", Name: "Project Management", NameFi: "Projektinhallinta", Monogram: "PM", Kind: Server},
	{ID: "invoices", Repo: "invoicing", Name: "Invoicing", NameFi: "Laskutus", Monogram: "IN", Kind: Server},
	{ID: "expenses", Repo: "expense-calculator", Name: "Expense Calculator", NameFi: "Kululaskuri", Monogram: "EC", Kind: Download, Platforms: "Windows, macOS, Linux"},
	{ID: "csvtoolbox", Repo: "csv-excel-toolbox", Name: "CSV and Excel Toolbox", NameFi: "CSV- ja Excel-työkalut", Monogram: "CX", Kind: Download, Platforms: "Windows, macOS, Linux"},
	{ID: "stock", Repo: "stock-counter", Name: "Stock Counter", NameFi: "Inventaariolaskuri", Monogram: "SC", Kind: Download, Platforms: "Android", TestSigned: true},
	{ID: "mileage", Repo: "mileage-tracker", Name: "Mileage Tracker", NameFi: "Ajopäiväkirja", Monogram: "MT", Kind: Download, Platforms: "Windows, macOS, Linux, Android"},
}

// ByID finds a module.
func ByID(id string) (Module, bool) {
	for _, m := range All {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}
