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
	Name      string // product name, the same in every language
	Monogram  string // two letters for the tile
	Kind      Kind
	Platforms string // for downloads, e.g. "Windows, macOS, Linux"
	// TestSigned tells that an earlier release had an APK signed with a test key, which later ones cannot replace.
	TestSigned bool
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
	{ID: "checklists", Repo: "business-checklists", Name: "Business Checklists", Monogram: "BC", Kind: Server},
	{ID: "meetings", Repo: "meeting-minutes", Name: "Meeting Minutes", Monogram: "MM", Kind: Server},
	{ID: "booking", Repo: "office-booking", Name: "Office Booking", Monogram: "OB", Kind: Server},
	{ID: "contracts", Repo: "contract-reminder", Name: "Contract Reminder", Monogram: "CR", Kind: Server},
	{ID: "documents", Repo: "document-expiry-tracker", Name: "Document Expiry Tracker", Monogram: "DE", Kind: Server},
	{ID: "onboarding", Repo: "employee-onboarding", Name: "Employee Onboarding", Monogram: "EO", Kind: Server},
	{ID: "quotes", Repo: "quotation-calculator", Name: "Quotation Calculator", Monogram: "QC", Kind: Server},
	{ID: "calendar", Repo: "business-calendar", Name: "Business Calendar", Monogram: "CA", Kind: Server},
	{ID: "pricelists", Repo: "price-list-builder", Name: "Price List Builder", Monogram: "PL", Kind: Server},
	{ID: "equipment", Repo: "equipment-checkout", Name: "Equipment Checkout", Monogram: "EQ", Kind: Server},
	{ID: "handovers", Repo: "handover-log", Name: "Handover Log", Monogram: "HL", Kind: Server},
	{ID: "cashflow", Repo: "cashflow-planner", Name: "Cashflow Planner", Monogram: "CF", Kind: Server},
	{ID: "staff", Repo: "staff-manager", Name: "JSP-StaffManager", Monogram: "SM", Kind: Server},
	{ID: "timesheet", Repo: "timesheet", Name: "JSP-Timesheet", Monogram: "TS", Kind: Server},
	{ID: "expenses", Repo: "expense-calculator", Name: "Expense Calculator", Monogram: "EC", Kind: Download, Platforms: "Windows, macOS, Linux"},
	{ID: "csvtoolbox", Repo: "csv-excel-toolbox", Name: "CSV Excel Toolbox", Monogram: "CX", Kind: Download, Platforms: "Windows, macOS, Linux"},
	{ID: "stock", Repo: "stock-counter", Name: "Stock Counter", Monogram: "SC", Kind: Download, Platforms: "Android", TestSigned: true},
	{ID: "mileage", Repo: "mileage-tracker", Name: "JSP-MileageTracker", Monogram: "MT", Kind: Download, Platforms: "Windows, macOS, Linux, Android"},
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
