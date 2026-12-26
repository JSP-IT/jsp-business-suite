package web

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/feed"
)

func TestTodayTellsWhatIsOverdueAndComing(t *testing.T) {
	e := newTestEnv(t)
	now := time.Now()
	day := func(n int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day()+n, 0, 0, 0, 0, now.Location())
	}
	item := func(id string, n int, title, tone string) feed.Item {
		return feed.Item{ID: id, Kind: feed.Agenda, AllDay: true, Time: day(n), Title: title, Tone: tone, URL: "https://contracts.example.test/contracts/1"}
	}
	items := []feed.Item{
		item("a", -3, "Irtisanomisen määräaika: Vartiointi", "danger"),
		item("b", -2, "Hoidettu ajallaan", "good"),
		item("c", -2, "Mennyt tapahtuma", "neutral"),
		item("d", 0, "Tämän päivän asia", "warning"),
		item("e", 1, "Toistuva asia", "neutral"),
		item("f", 2, "Toistuva asia", "neutral"),
	}
	for i := range 9 {
		items = append(items, item(fmt.Sprint("x", i), 3, fmt.Sprintf("Tuleva asia %d", i), "neutral"))
	}
	e.agendas.byURL["http://contracts:8080"] = &feed.AgendaAnswer{Contract: 1, Items: items}
	b := e.browser()
	b.signIn("/")
	_, frag := b.get("/feed")
	for _, want := range []string{"Myöhässä tai odottaa (1)", "Irtisanomisen määräaika: Vartiointi", "Tulossa 7 päivän aikana (10)", "Näytä loput 2",
		`href="https://contracts.example.test/auth/oidc/login?next=%2Fcontracts%2F1&amp;lang=fi"`} {
		if !strings.Contains(frag, want) {
			t.Errorf("Today lacks %q:\n%s", want, frag)
		}
	}
	// Today's own items come from the feed, and what is done or over is left out.
	for _, no := range []string{"Hoidettu ajallaan", "Mennyt tapahtuma", "Tämän päivän asia", "ei ole tälle päivälle mitään"} {
		if strings.Contains(frag, no) {
			t.Errorf("Today shows %q", no)
		}
	}
	if n := strings.Count(frag, "Toistuva asia"); n != 1 {
		t.Errorf("a repeating item is shown %d times", n)
	}
	if got := int(e.agendas.to.Sub(e.agendas.from).Hours()/24+0.5) + 1; got != feed.MaxAgendaDays {
		t.Errorf("asked for %d days", got)
	}

	// An app that does not answer is named, once.
	e.agendas.errs["https://documents.example.test"] = feed.ErrUnavailable
	e.feeds.errs["https://documents.example.test"] = feed.ErrUnavailable
	b2 := e.browser()
	b2.signIn("/")
	if _, frag := b2.get("/feed"); !strings.Contains(frag, "Näistä ei saatu tietoja juuri nyt: Document Expiry Tracker</p>") {
		t.Errorf("the missing app is not named once: %s", frag)
	}
}

// TestOnlyMine: the choice keeps the person's own items in every group, says which apps do not tell, and is
// remembered in the browser.
func TestOnlyMine(t *testing.T) {
	e := newTestEnv(t)
	now := time.Now()
	yes, no := true, false
	item := func(id, title string, days int, mine *bool) feed.Item {
		return feed.Item{ID: id, Kind: feed.Agenda, AllDay: true, Title: title, Tone: "danger", Mine: mine,
			Time: time.Date(now.Year(), now.Month(), now.Day()+days, 0, 0, 0, 0, now.Location())}
	}
	e.agendas.byURL["http://contracts:8080"] = &feed.AgendaAnswer{Contract: 1, Items: []feed.Item{
		item("a", "Oma myöhässä", -1, &yes), item("b", "Toisen myöhässä", -1, &no),
		item("c", "Oma tuleva", 2, &yes), item("d", "Toisen tuleva", 2, &no),
	}}
	e.agendas.byURL["https://documents.example.test"] = &feed.AgendaAnswer{Contract: 1, Items: []feed.Item{item("x", "Tieto puuttuu", -1, nil)}}
	e.feeds.byURL["http://contracts:8080"] = &feed.Feed{Contract: 1, Items: []feed.Item{
		item("e", "Oma tänään", 0, &yes), item("f", "Toisen tänään", 0, &no)}}
	own := []string{"Oma myöhässä", "Oma tuleva", "Oma tänään"}
	others := []string{"Toisen myöhässä", "Toisen tuleva", "Toisen tänään", "Tieto puuttuu"}
	check := func(what, page string, mine bool) {
		t.Helper()
		for _, s := range own {
			if !strings.Contains(page, s) {
				t.Errorf("%s lacks %q", what, s)
			}
		}
		for _, s := range others {
			if strings.Contains(page, s) == mine {
				t.Errorf("%s: %q shown: %v", what, s, !mine)
			}
		}
		if strings.Contains(page, "eivät vielä kerro, mikä on omaasi: Document Expiry Tracker") != mine {
			t.Errorf("%s: note about the app that does not tell: %s", what, page)
		}
	}
	b := e.browser()
	b.signIn("/")
	_, page := b.get("/feed")
	check("everything", page, false)
	if !strings.Contains(page, "Myöhässä tai odottaa (3)") {
		t.Errorf("count of everything: %s", page)
	}
	if e.agendas.scope != feed.ScopeAll {
		t.Errorf("Today asked with scope %q", e.agendas.scope)
	}
	_, page = b.get("/feed?mine=1")
	check("only mine", page, true)
	if !strings.Contains(page, "Myöhässä tai odottaa (1)") || !strings.Contains(page, "Tulossa 7 päivän aikana (1)") {
		t.Errorf("counts of only mine: %s", page)
	}
	// Remembered on the next visit, also on the page without JavaScript and in the box on the dashboard.
	_, page = b.get("/feed")
	check("remembered", page, true)
	_, page = b.get("/today")
	check("page", page, true)
	if _, home := b.get("/"); !strings.Contains(home, `type="checkbox" checked name="mine"`) {
		t.Error("the box is not ticked on the dashboard")
	}
	// The form without JavaScript sends 0 and, when ticked, also 1.
	_, page = b.get("/today?mine=0&mine=1")
	check("form ticked", page, true)
	_, page = b.get("/today?mine=0")
	check("form not ticked", page, false)
	_, page = b.get("/feed")
	check("remembered that not", page, false)
	// Another person's browser has its own choice.
	b.get("/feed?mine=1")
	b2 := e.browser()
	b2.signIn("/")
	_, page = b2.get("/feed")
	check("another browser", page, false)
}

// TestTodayMeansTheSameAsTheCard: whatever number of open items an app gives, Today has as many rows for it.
func TestTodayMeansTheSameAsTheCard(t *testing.T) {
	for _, n := range []int{0, 1, 8, 9, 60} {
		e := newTestEnv(t)
		now := time.Now()
		var items []feed.Item
		for i := range n {
			items = append(items, feed.Item{ID: fmt.Sprint("late:", i), Kind: feed.Agenda, AllDay: true, Title: fmt.Sprintf("Myöhässä oleva %d.", i), Tone: "danger",
				Time: time.Date(now.Year(), now.Month(), now.Day()-1-i, 0, 0, 0, 0, now.Location())})
		}
		e.agendas.byURL["http://contracts:8080"] = &feed.AgendaAnswer{Contract: 1, Items: items}
		b := e.browser()
		b.signIn("/")
		_, page := b.get("/feed")
		if got := strings.Count(page, `<li class="feed-item`); got != n {
			t.Errorf("%d overdue items gave %d rows", n, got)
		}
		if n == 0 != strings.Contains(page, "ei ole tälle päivälle mitään") {
			t.Errorf("%d items: wrong note about an empty day", n)
		}
		if n > 0 && !strings.Contains(page, fmt.Sprintf("Myöhässä tai odottaa (%d)", n)) {
			t.Errorf("%d items: the heading does not tell the number", n)
		}
	}
}

// TestLongGroupsOpenFromALine: nothing is left out of a long group; the rows after the first ones open from a line.
func TestLongGroupsOpenFromALine(t *testing.T) {
	e := newTestEnv(t)
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var day []feed.Item
	for i := range 12 {
		day = append(day, feed.Item{ID: fmt.Sprint("due:", i), Kind: feed.Agenda, AllDay: true, Time: start, Title: fmt.Sprintf("Erääntyy %d.", i)},
			feed.Item{ID: fmt.Sprint("done:", i), Kind: feed.Activity, Time: start.Add(time.Duration(i) * time.Second), Title: fmt.Sprintf("Tapahtui %d.", i)})
	}
	e.feeds.byURL["http://contracts:8080"] = &feed.Feed{Contract: 1, Items: day}
	b := e.browser()
	b.signIn("/")
	_, page := b.get("/feed")
	open, more, found := strings.Cut(page, "Näytä loput 4")
	if !found {
		t.Fatalf("no line for the rest: %s", page)
	}
	// What is due today is always in sight; only what has happened is shortened.
	if n := strings.Count(open, "Erääntyy "); n != 12 {
		t.Errorf("%d of 12 due items are in sight", n)
	}
	if a, b := strings.Count(open, "Tapahtui "), strings.Count(more, "Tapahtui "); a != 8 || b != 4 {
		t.Errorf("happened: %d in sight and %d behind the line", a, b)
	}
}

// TestOnlyMineWithNothing: when everything belongs to others, the page says so and does not claim that the apps have
// nothing for the day.
func TestOnlyMineWithNothing(t *testing.T) {
	e := newTestEnv(t)
	now, no := time.Now(), false
	e.agendas.byURL["http://contracts:8080"] = &feed.AgendaAnswer{Contract: 1, Items: []feed.Item{{ID: "a", Kind: feed.Agenda, AllDay: true,
		Title: "Toisen asia", Tone: "danger", Mine: &no, Time: time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())}}}
	b := e.browser()
	b.signIn("/")
	if _, page := b.get("/feed?mine=1"); strings.Contains(page, "Toisen asia") || !strings.Contains(page, "mitään omaa") || strings.Contains(page, "ei ole tälle päivälle mitään") {
		t.Errorf("only mine with nothing: %s", page)
	}
}

// TestAssetsFollowTheirContent: a changed script or style has a new address, so a browser cannot use its old copy with
// a new page.
func TestAssetsFollowTheirContent(t *testing.T) {
	e := newTestEnv(t)
	b := e.browser()
	b.signIn("/")
	_, page := b.get("/")
	seen := map[string]bool{}
	for _, name := range []string{"app.css", "app.js"} {
		address, err := asset(name)
		if err != nil {
			t.Fatal(err)
		}
		_, mark, _ := strings.Cut(address, "?v=")
		if len(mark) != 12 || seen[mark] || !strings.Contains(page, `"`+address+`"`) {
			t.Errorf("%s: address %q is not on the page or not its own", name, address)
		}
		seen[mark] = true
		if resp, body := b.get(address); resp.StatusCode != 200 || len(body) < 1000 {
			t.Errorf("%s: %d", address, resp.StatusCode)
		}
	}
	if _, err := asset("missing.js"); err == nil {
		t.Error("a missing file got an address")
	}
}
