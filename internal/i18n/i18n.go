// Package i18n holds the portal's texts in Finnish and English.
package i18n

import (
	"fmt"
	"strings"
)

// Languages lists the supported languages.
var Languages = []string{"fi", "en"}

// Supported tells whether lang is a supported language.
func Supported(lang string) bool { return lang == "fi" || lang == "en" }

// T returns the text for key in lang, formatted with args. A missing key returns the key itself, which tests
// catch.
func T(lang, key string, args ...any) string {
	m := messages[lang]
	s, ok := m[key]
	if !ok {
		if s, ok = messages["en"][key]; !ok {
			return key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// FromAcceptLanguage picks a supported language from an Accept-Language header, or def.
func FromAcceptLanguage(header, def string) string {
	for _, part := range strings.Split(header, ",") {
		tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		base := strings.SplitN(tag, "-", 2)[0]
		if Supported(base) {
			return base
		}
	}
	return def
}

// Keys lists every key of a language; for tests.
func Keys(lang string) []string {
	out := make([]string, 0, len(messages[lang]))
	for k := range messages[lang] {
		out = append(out, k)
	}
	return out
}

var messages = map[string]map[string]string{
	"en": {
		"suite.name":          "JSP Business Suite",
		"nav.skip":            "Skip to content",
		"nav.signout":         "Sign out",
		"nav.language":        "Language",
		"nav.language.fi":     "Suomi",
		"nav.language.en":     "English",
		"nav.manage_users":    "Manage users",
		"welcome.title":       "Your business apps in one place",
		"welcome.lead":        "Contracts, documents, meetings, bookings, checklists, onboarding and quotes with one sign-in.",
		"welcome.signin":      "Sign in",
		"home.greeting":       "Hello, %s",
		"home.lead":           "Here is what needs attention in your apps.",
		"home.apps":           "Your apps",
		"home.apps.none":      "You do not have access to any app yet. Ask your administrator to add you to a group.",
		"home.browser":        "Browser tools",
		"home.browser.lead":   "These tools keep their data in your browser on this device.",
		"home.downloads":      "Desktop and mobile apps",
		"home.downloads.lead": "Install these on your own computer or phone.",
		"home.open":           "Open",
		"home.open_app":       "Open %s",
		"home.download":       "Download",
		"home.download_app":   "Download %s",
		"home.role":           "Your role: %s",
		"summary.loading":     "Loading…",
		"summary.empty":       "Nothing needs attention.",
		"summary.unavailable": "Numbers are not available right now.",
		"summary.forbidden":   "This app did not accept your sign-in. Open it once, or ask your administrator.",
		"summary.signin":      "Your session has ended. Sign in again to see the numbers.",
		"tone.warning":        "needs attention",
		"tone.danger":         "urgent",
		"tone.good":           "good",
		"error.title":         "Something went wrong",
		"error.back":          "Back to the dashboard",
		"error.signin_failed": "Sign-in did not succeed. Please try again.",
		"error.provider_down": "The sign-in service is not reachable right now. Please try again in a moment.",
		"error.no_access":     "You do not have access to the suite. Ask your administrator to add you to a group.",
		"error.not_found":     "Page not found.",
		"error.bad_request":   "The request was not valid. Reload the page and try again.",
		"error.retry":         "Try again",
		"desc.checklists":     "Recurring routines with schedules, assignments and completion history.",
		"desc.meetings":       "Meeting minutes, decisions and action items.",
		"desc.booking":        "Meeting rooms, desks and shared resources.",
		"desc.contracts":      "Contract deadlines, notice periods and renewals.",
		"desc.documents":      "Certificates, permits, inspections and insurance that expire.",
		"desc.onboarding":     "Onboarding plans, tasks and confirmations for new employees.",
		"desc.quotes":         "Quotations with margins, discounts and VAT.",
		"desc.calendar":       "The business year on a planning wheel and calendar.",
		"desc.pricelists":     "Branded product and service price lists.",
		"desc.expenses":       "Business expenses, operating costs and break-even analysis.",
		"desc.csvtoolbox":     "Clean, merge and convert CSV files and Excel workbooks.",
		"desc.stock":          "Stock counts with barcode scanning, also offline.",
	},
	"fi": {
		"suite.name":          "JSP Business Suite",
		"nav.skip":            "Siirry sisältöön",
		"nav.signout":         "Kirjaudu ulos",
		"nav.language":        "Kieli",
		"nav.language.fi":     "Suomi",
		"nav.language.en":     "English",
		"nav.manage_users":    "Käyttäjien hallinta",
		"welcome.title":       "Yrityksesi sovellukset yhdessä paikassa",
		"welcome.lead":        "Sopimukset, dokumentit, kokoukset, varaukset, tarkistuslistat, perehdytys ja tarjoukset yhdellä kirjautumisella.",
		"welcome.signin":      "Kirjaudu sisään",
		"home.greeting":       "Hei, %s",
		"home.lead":           "Tässä on, mikä sovelluksissasi vaatii huomiota.",
		"home.apps":           "Sovelluksesi",
		"home.apps.none":      "Sinulla ei vielä ole pääsyä yhteenkään sovellukseen. Pyydä ylläpitäjää lisäämään sinut ryhmään.",
		"home.browser":        "Selaintyökalut",
		"home.browser.lead":   "Nämä työkalut säilyttävät tietonsa tämän laitteen selaimessa.",
		"home.downloads":      "Työpöytä- ja mobiilisovellukset",
		"home.downloads.lead": "Asenna nämä omalle tietokoneellesi tai puhelimeesi.",
		"home.open":           "Avaa",
		"home.open_app":       "Avaa %s",
		"home.download":       "Lataa",
		"home.download_app":   "Lataa %s",
		"home.role":           "Roolisi: %s",
		"summary.loading":     "Ladataan…",
		"summary.empty":       "Ei huomioitavaa.",
		"summary.unavailable": "Lukuja ei juuri nyt saada.",
		"summary.forbidden":   "Sovellus ei hyväksynyt kirjautumistasi. Avaa se kerran tai kysy ylläpitäjältä.",
		"summary.signin":      "Istuntosi on päättynyt. Kirjaudu uudelleen nähdäksesi luvut.",
		"tone.warning":        "vaatii huomiota",
		"tone.danger":         "kiireellinen",
		"tone.good":           "hyvä",
		"error.title":         "Jokin meni vikaan",
		"error.back":          "Takaisin etusivulle",
		"error.signin_failed": "Kirjautuminen ei onnistunut. Yritä uudelleen.",
		"error.provider_down": "Kirjautumispalveluun ei juuri nyt saada yhteyttä. Yritä hetken päästä uudelleen.",
		"error.no_access":     "Sinulla ei ole pääsyä palveluun. Pyydä ylläpitäjää lisäämään sinut ryhmään.",
		"error.not_found":     "Sivua ei löytynyt.",
		"error.bad_request":   "Pyyntö ei ollut kelvollinen. Lataa sivu uudelleen ja yritä uudestaan.",
		"error.retry":         "Yritä uudelleen",
		"desc.checklists":     "Toistuvat rutiinit aikataulujen, vastuiden ja suoritushistorian kanssa.",
		"desc.meetings":       "Kokouspöytäkirjat, päätökset ja toimenpiteet.",
		"desc.booking":        "Neuvotteluhuoneet, työpisteet ja yhteiset resurssit.",
		"desc.contracts":      "Sopimusten määräajat, irtisanomisajat ja jatkot.",
		"desc.documents":      "Vanhenevat todistukset, luvat, tarkastukset ja vakuutukset.",
		"desc.onboarding":     "Uusien työntekijöiden perehdytyssuunnitelmat, tehtävät ja kuittaukset.",
		"desc.quotes":         "Tarjoukset katteineen, alennuksineen ja arvonlisäveroineen.",
		"desc.calendar":       "Yrityksen vuosi vuosikellona ja kalenterina.",
		"desc.pricelists":     "Brändätyt tuote- ja palveluhinnastot.",
		"desc.expenses":       "Yrityksen kulut, käyttökustannukset ja kannattavuusraja.",
		"desc.csvtoolbox":     "CSV-tiedostojen ja Excel-työkirjojen siivous, yhdistäminen ja muunnos.",
		"desc.stock":          "Inventaario viivakoodilukijalla, myös ilman verkkoyhteyttä.",
	},
}
