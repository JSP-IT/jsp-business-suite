package modules

import "slices"

// AllSet is the id of the set that has every app. It is also what an installation without a chosen set uses.
const AllSet = "all"

// Text is a text in the dashboard's two languages.
type Text struct {
	FI, EN string
}

// In returns the text in lang: Finnish for "fi", English otherwise.
func (t Text) In(lang string) string {
	if lang == "fi" {
		return t.FI
	}
	return t.EN
}

// Set is an industry app set: the apps that fit a field of business. An organisation's set decides which apps are
// on by default on everyone's dashboard. It is a default, not a lock: apps outside it keep running and anyone can
// turn them on for themselves.
type Set struct {
	ID          string
	Name        Text
	Description Text
	Apps        []string // module ids; the AllSet has none listed and means every app
}

// Has tells whether the module is in the set.
func (s Set) Has(moduleID string) bool {
	return s.ID == AllSet || slices.Contains(s.Apps, moduleID)
}

// Sets lists the industry app sets in the order they are offered, with the set of every app last.
//
// When an app joins the suite, decide here in the same change which sets it belongs to (or add a new industry),
// and update TestSetsTable and the sets in docs/integration.md and the README.
var Sets = []Set{
	{ID: "office",
		Name:        Text{FI: "Toimisto- ja asiantuntijapalvelut", EN: "Office and professional services"},
		Description: Text{FI: "Konsultointi, tilitoimistot, IT-palvelut ja toimistot.", EN: "Consulting, accounting, IT and agencies."},
		Apps:        []string{"meetings", "booking", "contracts", "documents", "onboarding", "staff", "timesheet", "mileage", "customers", "quotes", "pricelists", "projects", "invoices", "calendar", "expenses", "cashflow", "csvtoolbox"}},
	{ID: "trades",
		Name:        Text{FI: "Rakentaminen, asennus ja urakointi", EN: "Construction, installation and trades"},
		Description: Text{FI: "Rakennusliikkeet, sähkö-, LVI- ja asennusyritykset sekä muut urakoitsijat.", EN: "Builders, electricians, plumbers, installers and other contractors."},
		Apps:        []string{"customers", "quotes", "pricelists", "projects", "invoices", "contracts", "checklists", "documents", "staff", "timesheet", "mileage", "equipment", "stock", "calendar", "expenses", "cashflow"}},
	{ID: "cleaning",
		Name:        Text{FI: "Siivous ja kiinteistöhuolto", EN: "Cleaning and property maintenance"},
		Description: Text{FI: "Siivousyritykset, kiinteistöhuolto ja pihatyöt.", EN: "Cleaning companies, property maintenance and grounds work."},
		Apps:        []string{"checklists", "handovers", "customers", "quotes", "pricelists", "invoices", "contracts", "equipment", "documents", "onboarding", "staff", "timesheet", "mileage", "calendar"}},
	{ID: "retail",
		Name:        Text{FI: "Kauppa ja myymälät", EN: "Retail and shops"},
		Description: Text{FI: "Kaupat, myymälät ja kioskit.", EN: "Shops, stores and kiosks."},
		Apps:        []string{"stock", "pricelists", "checklists", "handovers", "calendar", "contracts", "onboarding", "staff", "timesheet", "expenses", "cashflow", "csvtoolbox"}},
	{ID: "hospitality",
		Name:        Text{FI: "Ravintolat, kahvilat ja majoitus", EN: "Restaurants, cafés and accommodation"},
		Description: Text{FI: "Ravintolat, kahvilat, hotellit ja muut majoitusliikkeet.", EN: "Restaurants, cafés, hotels and other accommodation."},
		Apps:        []string{"handovers", "checklists", "stock", "documents", "onboarding", "staff", "timesheet", "calendar", "contracts", "expenses", "cashflow"}},
	{ID: "care",
		Name:        Text{FI: "Hoiva, terveys ja hyvinvointi", EN: "Care, health and wellbeing"},
		Description: Text{FI: "Klinikat, hoivakodit sekä kauneus- ja terapiapalvelut.", EN: "Clinics, care homes, beauty and therapy."},
		Apps:        []string{"handovers", "checklists", "documents", "onboarding", "staff", "timesheet", "mileage", "equipment", "meetings", "calendar", "contracts", "expenses"}},
	{ID: "education",
		Name:        Text{FI: "Koulutus ja valmennus", EN: "Education and training"},
		Description: Text{FI: "Koulutusyritykset, kurssit, valmentajat ja opistot.", EN: "Training companies, courses, coaches and schools."},
		Apps:        []string{"booking", "calendar", "meetings", "equipment", "documents", "onboarding", "staff", "timesheet", "customers", "quotes", "invoices", "contracts"}},
	{ID: "operations",
		Name:        Text{FI: "Kunnossapito, valmistus ja logistiikka", EN: "Maintenance, manufacturing and logistics"},
		Description: Text{FI: "Huolto ja kunnossapito, tuotanto, varastot ja kuljetus.", EN: "Maintenance and service, production, warehouses and transport."},
		Apps:        []string{"handovers", "checklists", "equipment", "stock", "documents", "onboarding", "staff", "timesheet", "mileage", "projects", "meetings", "calendar", "contracts"}},
	{ID: "events",
		Name:        Text{FI: "Tapahtumat, media ja vuokraus", EN: "Events, media and rental"},
		Description: Text{FI: "Tapahtumajärjestäjät, tuotantoyhtiöt ja vuokraamot.", EN: "Event organisers, production companies and rental businesses."},
		Apps:        []string{"equipment", "customers", "quotes", "pricelists", "projects", "invoices", "calendar", "booking", "checklists", "contracts", "staff", "timesheet", "mileage", "expenses", "cashflow"}},
	{ID: "associations",
		Name:        Text{FI: "Yhdistykset ja seurat", EN: "Associations and clubs"},
		Description: Text{FI: "Yhdistykset, urheiluseurat ja muut vapaaehtoisten järjestöt.", EN: "Associations, sports clubs and other volunteer organisations."},
		Apps:        []string{"meetings", "calendar", "booking", "equipment", "checklists", "contracts", "documents", "cashflow", "mileage", "csvtoolbox"}},
	{ID: AllSet,
		Name:        Text{FI: "Kaikki sovellukset", EN: "All apps"},
		Description: Text{FI: "Jokainen suiten sovellus. Valitse tämä, jos mikään ala ei sovi tai haluat nähdä kaiken.", EN: "Every app of the suite. Choose this if no field fits or you want to see everything."}},
}

// SetByID finds a set.
func SetByID(id string) (Set, bool) {
	for _, s := range Sets {
		if s.ID == id {
			return s, true
		}
	}
	return Set{}, false
}

// SetOf returns the set with the id, or the set of every app for an empty or unknown id: an installation that has
// not chosen a set, or one whose set was later removed from the suite, shows every app.
func SetOf(id string) Set {
	if s, ok := SetByID(id); ok {
		return s
	}
	s, _ := SetByID(AllSet)
	return s
}
