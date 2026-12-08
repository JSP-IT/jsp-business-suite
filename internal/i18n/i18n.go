// Package i18n holds the portal's texts in Finnish and English.
package i18n

import (
	"fmt"
	"strings"
	"time"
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

var (
	weekdays = map[string][7]string{
		"en": {"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		"fi": {"sunnuntai", "maanantai", "tiistai", "keskiviikko", "torstai", "perjantai", "lauantai"},
	}
	months = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September",
		"October", "November", "December"}
)

// Date writes a day the way people say it: "maanantai 7.12." or "Monday 7 December".
func Date(lang string, t time.Time) string {
	if lang == "fi" {
		return fmt.Sprintf("%s %d.%d.", weekdays["fi"][t.Weekday()], t.Day(), int(t.Month()))
	}
	return fmt.Sprintf("%s %d %s", weekdays["en"][t.Weekday()], t.Day(), months[t.Month()-1])
}

// Clock writes a time of day: "9.30" in Finnish, "09:30" in English.
func Clock(lang string, t time.Time) string {
	if lang == "fi" {
		return fmt.Sprintf("%d.%02d", t.Hour(), t.Minute())
	}
	return t.Format("15:04")
}

// DateTime writes a moment with its year: "7.12.2026 klo 9.30" or "7 December 2026 at 09:30".
func DateTime(lang string, t time.Time) string {
	if lang == "fi" {
		return fmt.Sprintf("%d.%d.%d klo %s", t.Day(), int(t.Month()), t.Year(), Clock(lang, t))
	}
	return fmt.Sprintf("%d %s %d at %s", t.Day(), months[t.Month()-1], t.Year(), Clock(lang, t))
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
		"suite.name":                     "JSP-IT Business Suite",
		"nav.skip":                       "Skip to content",
		"nav.signout":                    "Sign out",
		"nav.language":                   "Language",
		"nav.language.fi":                "Suomi",
		"nav.language.en":                "English",
		"nav.manage_users":               "Manage users",
		"welcome.title":                  "Your business apps in one place",
		"welcome.lead":                   "Contracts, documents, meetings, bookings, checklists, onboarding and quotes with one sign-in.",
		"welcome.signin":                 "Sign in",
		"home.greeting":                  "Hello, %s",
		"home.lead":                      "Here is what needs attention in your apps.",
		"home.apps":                      "Your apps",
		"home.apps.none":                 "You do not have access to any app yet. Ask your administrator to add you to a group.",
		"home.downloads":                 "Desktop and mobile apps",
		"home.downloads.lead":            "Install these on your own computer or phone.",
		"home.open":                      "Open",
		"home.open_app":                  "Open %s",
		"home.download":                  "Download",
		"home.download_app":              "Download %s",
		"home.role":                      "Your role: %s",
		"summary.loading":                "Loading…",
		"summary.empty":                  "Nothing needs attention.",
		"summary.unavailable":            "Numbers are not available right now.",
		"summary.forbidden":              "This app did not accept your sign-in. Open it once, or ask your administrator.",
		"summary.signin":                 "Your session has ended. Sign in again to see the numbers.",
		"tone.warning":                   "needs attention",
		"tone.danger":                    "urgent",
		"tone.good":                      "good",
		"error.title":                    "Something went wrong",
		"error.back":                     "Back to the dashboard",
		"error.signin_failed":            "Sign-in did not succeed. Please try again.",
		"error.provider_down":            "The sign-in service is not reachable right now. Please try again in a moment.",
		"error.no_access":                "You do not have access to the suite. Ask your administrator to add you to a group.",
		"error.not_found":                "Page not found.",
		"error.bad_request":              "The request was not valid. Reload the page and try again.",
		"error.retry":                    "Try again",
		"desc.checklists":                "Recurring routines with schedules, assignments and completion history.",
		"desc.meetings":                  "Meeting minutes, decisions and action items.",
		"desc.booking":                   "Meeting rooms, desks and shared resources.",
		"desc.contracts":                 "Contract deadlines, notice periods and renewals.",
		"desc.documents":                 "Certificates, permits, inspections and insurance that expire.",
		"desc.onboarding":                "Onboarding plans, tasks and confirmations for new employees.",
		"desc.quotes":                    "Quotations with margins, discounts and VAT.",
		"desc.calendar":                  "The business year on a planning wheel and calendar.",
		"desc.pricelists":                "Branded product and service price lists.",
		"desc.expenses":                  "Business expenses, operating costs and break-even analysis.",
		"desc.csvtoolbox":                "Clean, merge and convert CSV files and Excel workbooks.",
		"desc.stock":                     "Stock counts with barcode scanning, also offline.",
		"home.feed":                      "Today",
		"home.feed.open":                 "Show today's items",
		"home.customize":                 "Customize",
		"home.hidden":                    "Hidden tiles: %d.",
		"home.apps.all_hidden":           "You have hidden all your apps.",
		"feed.allday":                    "All day",
		"feed.timed":                     "Schedule",
		"feed.activity":                  "Happened today",
		"feed.empty":                     "Nothing on your day in the apps.",
		"feed.missing":                   "Not available right now: %s",
		"customize.title":                "Customize your dashboard",
		"customize.lead":                 "Choose the order of the tiles, hide the ones you do not use and choose which apps show their items under Today. Changes are saved at once and follow you to every device.",
		"customize.up":                   "Up",
		"customize.down":                 "Down",
		"customize.up_app":               "Move %s up",
		"customize.down_app":             "Move %s down",
		"customize.hide":                 "Hide",
		"customize.show":                 "Show",
		"customize.hide_app":             "Hide %s",
		"customize.show_app":             "Show %s",
		"customize.hidden":               "Hidden",
		"customize.feed_on":              "Show under Today",
		"customize.feed_off":             "Leave out of Today",
		"customize.in_feed":              "Under Today",
		"customize.reset":                "Restore the default layout",
		"customize.done":                 "Done",
		"customize.admin":                "For administrators",
		"customize.admin.lead":           "Make your layout the default for everyone who has not customized their own dashboard.",
		"customize.save_default":         "Use my layout as the default",
		"customize.clear_default":        "Remove the default layout",
		"customize.done_reset":           "Your dashboard uses the default layout again.",
		"customize.done_default_saved":   "Your layout is now the default for everyone.",
		"customize.done_default_cleared": "The default layout was removed.",
		"error.save_failed":              "Saving did not succeed. Please try again.",
		"home.demo":                      "Example data",
		"demo.title":                     "Example data",
		"demo.lead":                      "Fill the apps with realistic example data to try the suite, and remove it when you no longer need it. Example data is marked in every app: removing it never touches your own data, and no app sends email about it.",
		"demo.add":                       "Add example data to the apps",
		"demo.remove":                    "Remove example data",
		"demo.note":                      "Adding again replaces the earlier example data. Dates are counted from today, so the dashboard and Today show something at once. You need the administrator role in each app.",
		"demo.state_present":             "Example data: %d records",
		"demo.state_absent":              "No example data",
		"demo.state_unsupported":         "This version of the app has no example data.",
		"demo.state_forbidden":           "You are not an administrator of this app.",
		"demo.state_unavailable":         "Not reachable right now.",
		"demo.done_added":                "Example data was added.",
		"demo.done_removed":              "Example data was removed.",
		"demo.failed":                    "Not done in these apps: %s",
		"demo.admins_only":               "Only suite administrators can manage example data.",
		"home.calendar":                  "Calendar subscription",
		"calendar.title":                 "Calendar subscription",
		"calendar.lead":                  "Subscribe once in Outlook, Google Calendar or Apple Calendar and see your deadlines, meetings, bookings and tasks from every app in your own calendar. The calendar is read-only and is updated a few times an hour.",
		"calendar.private":               "The address is private: anyone who has it sees your events. Do not share it. If it gets into the wrong hands, create a new address.",
		"calendar.none":                  "You do not have a calendar subscription yet.",
		"calendar.create":                "Create my subscription address",
		"calendar.create_note":           "Creating the address takes you to the sign-in service once. This lets the dashboard fetch your events for your calendar also when you are not signed in. The events are always fetched with your own permissions.",
		"calendar.address":               "Your subscription address",
		"calendar.copy":                  "Copy",
		"calendar.copied":                "Copied",
		"calendar.add":                   "Add to calendar",
		"calendar.add_note":              "The Add to calendar button opens your calendar app directly on devices that support it, for example on a Mac or an iPhone. Elsewhere, copy the address and add it as described below.",
		"calendar.howto":                 "How to subscribe",
		"calendar.howto_outlook":         "Outlook: in the calendar, choose Add calendar → Subscribe from web, paste the address and choose Import.",
		"calendar.howto_google":          "Google Calendar on a computer: next to Other calendars, choose + → From URL, paste the address and choose Add calendar. Google updates subscribed calendars less often, sometimes only a few times a day.",
		"calendar.howto_apple":           "Apple Calendar: on a Mac, choose File → New Calendar Subscription; on an iPhone or iPad, open Settings → Apps → Calendar → Calendar Accounts → Add Account → Other → Add Subscribed Calendar. Paste the address.",
		"calendar.created":               "Created %s.",
		"calendar.last_used":             "Your calendar last fetched the events %s.",
		"calendar.never_used":            "Your calendar has not fetched the events yet.",
		"calendar.manage":                "Manage the subscription",
		"calendar.renew":                 "Create a new address",
		"calendar.renew_note":            "A new address replaces this one, which stops working at once: subscribe again with the new address.",
		"calendar.stop":                  "Stop the subscription",
		"calendar.stop_note":             "Stopping the subscription removes the address. Remove the calendar from your calendar app too.",
		"calendar.broken":                "Your calendar subscription has stopped working because the sign-in service no longer accepts it. This happens, for example, when your account is disabled, the subscription is revoked in the sign-in service or your calendar has not fetched it for a long time. Create a new address and subscribe again with it.",
		"calendar.done_created":          "Your subscription address is ready. Add it to your calendar.",
		"calendar.done_stopped":          "The subscription was stopped and its address no longer works.",
		"calendar.failed":                "Creating the address did not succeed. Please try again.",
		"calendar.no_offline":            "The sign-in service did not allow a calendar subscription. Ask your administrator to update the suite's Keycloak settings (keycloak/upgrade.sh).",
		"calendar.wrong_person":          "Another person was signed in at the sign-in service. Sign out, sign in as yourself and try again.",
		"calendar.read_failed":           "The calendar subscription could not be read right now. Please try again.",
	},
	"fi": {
		"suite.name":                     "JSP-IT Business Suite",
		"nav.skip":                       "Siirry sisältöön",
		"nav.signout":                    "Kirjaudu ulos",
		"nav.language":                   "Kieli",
		"nav.language.fi":                "Suomi",
		"nav.language.en":                "English",
		"nav.manage_users":               "Käyttäjien hallinta",
		"welcome.title":                  "Yrityksesi sovellukset yhdessä paikassa",
		"welcome.lead":                   "Sopimukset, asiakirjat, kokoukset, varaukset, tarkistuslistat, perehdytys ja tarjoukset yhdellä kirjautumisella.",
		"welcome.signin":                 "Kirjaudu sisään",
		"home.greeting":                  "Hei, %s",
		"home.lead":                      "Tästä näet, mitkä asiat sovelluksissasi vaativat huomiota.",
		"home.apps":                      "Sovelluksesi",
		"home.apps.none":                 "Sinulla ei vielä ole pääsyä yhteenkään sovellukseen. Pyydä ylläpitäjää lisäämään sinut ryhmään.",
		"home.downloads":                 "Työpöytä- ja mobiilisovellukset",
		"home.downloads.lead":            "Asenna nämä omalle tietokoneellesi tai puhelimeesi.",
		"home.open":                      "Avaa",
		"home.open_app":                  "Avaa %s",
		"home.download":                  "Lataa",
		"home.download_app":              "Lataa %s",
		"home.role":                      "Roolisi: %s",
		"summary.loading":                "Ladataan…",
		"summary.empty":                  "Ei huomioitavaa.",
		"summary.unavailable":            "Lukuja ei saatu juuri nyt.",
		"summary.forbidden":              "Sovellus ei hyväksynyt kirjautumistasi. Avaa sovellus kerran tai ota yhteyttä ylläpitäjään.",
		"summary.signin":                 "Istuntosi on päättynyt. Kirjaudu uudelleen, niin näet luvut.",
		"tone.warning":                   "vaatii huomiota",
		"tone.danger":                    "kiireellinen",
		"tone.good":                      "kunnossa",
		"error.title":                    "Jokin meni vikaan",
		"error.back":                     "Takaisin etusivulle",
		"error.signin_failed":            "Kirjautuminen ei onnistunut. Yritä uudelleen.",
		"error.provider_down":            "Kirjautumispalveluun ei juuri nyt saada yhteyttä. Yritä hetken päästä uudelleen.",
		"error.no_access":                "Sinulla ei ole pääsyä palveluun. Pyydä ylläpitäjää lisäämään sinut ryhmään.",
		"error.not_found":                "Sivua ei löytynyt.",
		"error.bad_request":              "Pyyntö oli virheellinen. Päivitä sivu ja yritä uudelleen.",
		"error.retry":                    "Yritä uudelleen",
		"desc.checklists":                "Toistuvat rutiinit aikatauluineen, vastuineen ja suoritushistorioineen.",
		"desc.meetings":                  "Kokouspöytäkirjat, päätökset ja toimenpiteet.",
		"desc.booking":                   "Neuvotteluhuoneet, työpisteet ja yhteiset resurssit.",
		"desc.contracts":                 "Sopimusten määräajat, irtisanomisajat ja jatkokaudet.",
		"desc.documents":                 "Vanhenevat todistukset, luvat, tarkastukset ja vakuutukset.",
		"desc.onboarding":                "Uusien työntekijöiden perehdytyssuunnitelmat, tehtävät ja kuittaukset.",
		"desc.quotes":                    "Tarjoukset katteineen, alennuksineen ja arvonlisäveroineen.",
		"desc.calendar":                  "Yrityksen vuosi vuosikellona ja kalenterina, määräaikoineen ja vastuineen.",
		"desc.pricelists":                "Brändätyt tuote- ja palveluhinnastot.",
		"desc.expenses":                  "Yrityksen kulut, käyttökustannukset ja kannattavuusraja.",
		"desc.csvtoolbox":                "CSV-tiedostojen ja Excel-työkirjojen siistiminen, yhdistäminen ja muuntaminen.",
		"desc.stock":                     "Varaston inventointi viivakoodinlukijalla, myös ilman verkkoyhteyttä.",
		"home.feed":                      "Tänään",
		"home.feed.open":                 "Näytä päivän tapahtumat",
		"home.customize":                 "Muokkaa",
		"home.hidden":                    "Piilotettuja ruutuja: %d.",
		"home.apps.all_hidden":           "Olet piilottanut kaikki sovelluksesi.",
		"feed.allday":                    "Koko päivä",
		"feed.timed":                     "Aikataulu",
		"feed.activity":                  "Tänään tapahtunut",
		"feed.empty":                     "Sovelluksissasi ei ole tälle päivälle mitään.",
		"feed.missing":                   "Näistä ei saatu tietoja juuri nyt: %s",
		"customize.title":                "Muokkaa etusivua",
		"customize.lead":                 "Valitse ruutujen järjestys, piilota ne, joita et käytä, ja valitse, minkä sovellusten asiat näkyvät Tänään-osiossa. Muutokset tallentuvat heti ja näkyvät kaikilla laitteillasi.",
		"customize.up":                   "Ylös",
		"customize.down":                 "Alas",
		"customize.up_app":               "Siirrä %s ylös",
		"customize.down_app":             "Siirrä %s alas",
		"customize.hide":                 "Piilota",
		"customize.show":                 "Näytä",
		"customize.hide_app":             "Piilota %s",
		"customize.show_app":             "Näytä %s",
		"customize.hidden":               "Piilotettu",
		"customize.feed_on":              "Näytä Tänään-osiossa",
		"customize.feed_off":             "Jätä pois Tänään-osiosta",
		"customize.in_feed":              "Tänään-osiossa",
		"customize.reset":                "Palauta oletusnäkymä",
		"customize.done":                 "Valmis",
		"customize.admin":                "Ylläpitäjälle",
		"customize.admin.lead":           "Tee näkymästäsi oletus kaikille, jotka eivät ole muokanneet omaa etusivuaan.",
		"customize.save_default":         "Aseta näkymäni oletukseksi",
		"customize.clear_default":        "Poista oletusnäkymä",
		"customize.done_reset":           "Etusivusi käyttää taas oletusnäkymää.",
		"customize.done_default_saved":   "Näkymäsi on nyt kaikkien oletusnäkymä.",
		"customize.done_default_cleared": "Oletusnäkymä poistettiin.",
		"error.save_failed":              "Tallennus ei onnistunut. Yritä uudelleen.",
		"home.demo":                      "Esimerkkiaineisto",
		"demo.title":                     "Esimerkkiaineisto",
		"demo.lead":                      "Täytä sovellukset realistisella esimerkkiaineistolla suiten kokeilua varten ja poista se, kun et enää tarvitse sitä. Esimerkkiaineisto merkitään jokaisessa sovelluksessa, joten sen poistaminen ei koske omiin tietoihisi, eikä mikään sovellus lähetä siitä sähköposteja.",
		"demo.add":                       "Lisää esimerkkiaineisto sovelluksiin",
		"demo.remove":                    "Poista esimerkkiaineisto",
		"demo.note":                      "Uusi lisäys korvaa aiemman esimerkkiaineiston. Päivämäärät lasketaan tästä päivästä, joten etusivulla ja Tänään-osiossa näkyy heti jotain. Tarvitset ylläpitäjän roolin jokaisessa sovelluksessa.",
		"demo.state_present":             "Esimerkkiaineistoa: %d tietuetta",
		"demo.state_absent":              "Ei esimerkkiaineistoa",
		"demo.state_unsupported":         "Tämä sovellusversio ei tue esimerkkiaineistoa.",
		"demo.state_forbidden":           "Et ole tämän sovelluksen ylläpitäjä.",
		"demo.state_unavailable":         "Ei tavoitettavissa juuri nyt.",
		"demo.done_added":                "Esimerkkiaineisto lisättiin.",
		"demo.done_removed":              "Esimerkkiaineisto poistettiin.",
		"demo.failed":                    "Näissä sovelluksissa toiminto ei onnistunut: %s",
		"demo.admins_only":               "Vain suiten ylläpitäjät voivat hallita esimerkkiaineistoa.",
		"home.calendar":                  "Kalenteritilaus",
		"calendar.title":                 "Kalenteritilaus",
		"calendar.lead":                  "Tilaa kalenteri kerran Outlookiin, Google-kalenteriin tai Applen Kalenteriin, niin näet kaikkien sovellusten määräajat, kokoukset, varaukset ja tehtävät omassa kalenterissasi. Kalenteria voi vain lukea, ja se päivittyy muutaman kerran tunnissa.",
		"calendar.private":               "Osoite on henkilökohtainen: kuka tahansa, jolla se on, näkee tapahtumasi. Älä jaa sitä muille. Jos osoite päätyy vääriin käsiin, luo uusi osoite.",
		"calendar.none":                  "Sinulla ei ole vielä kalenteritilausta.",
		"calendar.create":                "Luo tilausosoitteeni",
		"calendar.create_note":           "Osoitetta luotaessa käyt kerran kirjautumispalvelussa. Näin etusivu voi hakea tapahtumasi kalenteriisi silloinkin, kun et ole kirjautuneena. Tapahtumat haetaan aina omilla käyttöoikeuksillasi.",
		"calendar.address":               "Tilausosoitteesi",
		"calendar.copy":                  "Kopioi",
		"calendar.copied":                "Kopioitu",
		"calendar.add":                   "Lisää kalenteriin",
		"calendar.add_note":              "Lisää kalenteriin -painike avaa kalenterisovelluksen suoraan laitteissa, jotka tukevat sitä, esimerkiksi Macissa tai iPhonessa. Muualla kopioi osoite ja lisää se alla olevien ohjeiden mukaan.",
		"calendar.howto":                 "Näin tilaat kalenterin",
		"calendar.howto_outlook":         "Outlook: valitse kalenterissa Lisää kalenteri → Tilaa verkosta, liitä osoite ja valitse Tuo.",
		"calendar.howto_google":          "Google-kalenteri tietokoneella: valitse Muut kalenterit -kohdan vierestä + → URL-osoitteesta, liitä osoite ja valitse Lisää kalenteri. Google päivittää tilatut kalenterit harvemmin, joskus vain muutaman kerran päivässä.",
		"calendar.howto_apple":           "Applen Kalenteri: valitse Macissa Arkisto → Uusi kalenteritilaus. Avaa iPhonessa tai iPadissa Asetukset → Apit → Kalenteri → Kalenteritilit → Lisää tili → Muu → Lisää tilattu kalenteri. Liitä osoite.",
		"calendar.created":               "Luotu %s.",
		"calendar.last_used":             "Kalenterisi haki tapahtumat viimeksi %s.",
		"calendar.never_used":            "Kalenterisi ei ole vielä hakenut tapahtumia.",
		"calendar.manage":                "Tilauksen hallinta",
		"calendar.renew":                 "Luo uusi osoite",
		"calendar.renew_note":            "Uusi osoite korvaa nykyisen, joka lakkaa toimimasta heti. Tilaa kalenteri sen jälkeen uudella osoitteella.",
		"calendar.stop":                  "Lopeta tilaus",
		"calendar.stop_note":             "Kun lopetat tilauksen, osoite poistetaan käytöstä. Poista kalenteri myös kalenterisovelluksestasi.",
		"calendar.broken":                "Kalenteritilauksesi on lakannut toimimasta, koska kirjautumispalvelu ei enää hyväksy sitä. Näin käy esimerkiksi, jos käyttäjätilisi poistetaan käytöstä, tilaus perutaan kirjautumispalvelussa tai kalenterisi ei ole hakenut sitä pitkään aikaan. Luo uusi osoite ja tilaa kalenteri sillä uudelleen.",
		"calendar.done_created":          "Tilausosoitteesi on valmis. Lisää se kalenteriisi.",
		"calendar.done_stopped":          "Tilaus lopetettiin, eikä sen osoite enää toimi.",
		"calendar.failed":                "Osoitteen luominen ei onnistunut. Yritä uudelleen.",
		"calendar.no_offline":            "Kirjautumispalvelu ei sallinut kalenteritilausta. Pyydä ylläpitäjää päivittämään suiten Keycloak-asetukset (keycloak/upgrade.sh).",
		"calendar.wrong_person":          "Kirjautumispalvelussa oli kirjautuneena toinen henkilö. Kirjaudu ulos, kirjaudu omilla tunnuksillasi ja yritä uudelleen.",
		"calendar.read_failed":           "Kalenteritilausta ei saatu luettua juuri nyt. Yritä uudelleen.",
	},
}
