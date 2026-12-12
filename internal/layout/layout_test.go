package layout

import (
	"slices"
	"testing"
)

var all = []string{"checklists", "meetings", "booking", "calendar", "pricelists"}
var servers = []string{"checklists", "meetings", "booking"}

func TestArrangeKeepsNewAppsInDefaultOrder(t *testing.T) {
	l := Layout{Order: []string{"booking", "checklists"}}
	got := l.Arrange(servers)
	if want := []string{"booking", "checklists", "meetings"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := (Layout{}).Arrange(servers); !slices.Equal(got, servers) {
		t.Fatalf("empty layout changed the order: %v", got)
	}
}

func TestMoveWithinGroup(t *testing.T) {
	l := Layout{}.Move(all, servers, "booking", -1)
	if got, want := l.Arrange(servers), []string{"checklists", "booking", "meetings"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	l = l.Move(all, servers, "booking", -1)
	if got, want := l.Arrange(servers), []string{"booking", "checklists", "meetings"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// Already first: nothing changes.
	if l2 := l.Move(all, servers, "booking", -1); !slices.Equal(l2.Arrange(servers), l.Arrange(servers)) {
		t.Fatal("moving the first tile up changed the order")
	}
	// Another group keeps its order.
	browser := []string{"calendar", "pricelists"}
	l = l.Move(all, browser, "pricelists", -1)
	if got, want := l.Arrange(browser), []string{"pricelists", "calendar"}; !slices.Equal(got, want) {
		t.Fatalf("browser: got %v, want %v", got, want)
	}
	if got, want := l.Arrange(servers), []string{"booking", "checklists", "meetings"}; !slices.Equal(got, want) {
		t.Fatalf("servers changed: got %v, want %v", got, want)
	}
}

func TestHiddenAndFeed(t *testing.T) {
	l := Layout{}.SetHidden("meetings", true).SetInFeed("booking", false)
	if !l.IsHidden("meetings") || l.IsHidden("booking") {
		t.Fatal("hidden")
	}
	if l.InFeed("booking") || !l.InFeed("meetings") {
		t.Fatal("feed")
	}
	l = l.SetHidden("meetings", false).SetHidden("meetings", false).SetInFeed("booking", true)
	if l.IsHidden("meetings") || !l.InFeed("booking") || len(l.Hidden) != 0 || len(l.FeedOff) != 0 {
		t.Fatalf("not reset: %+v", l)
	}
}

// The app set decides what is on by default; the person's own changes win, and they survive a change of the set.
func TestAppSet(t *testing.T) {
	inSet := map[string]bool{"checklists": true, "meetings": true}
	var l Layout
	if !l.Visible("checklists", inSet["checklists"]) || l.Visible("booking", inSet["booking"]) || l.Included("booking", false) {
		t.Fatal("the default does not follow the set")
	}
	// Turning on an app outside the set, and hiding one inside it.
	l = l.Show("booking", false).Hide("meetings")
	if !l.Visible("booking", false) || !l.Included("booking", false) || l.Visible("meetings", true) || !l.Included("meetings", true) {
		t.Fatalf("own changes: %+v", l)
	}
	// Another set: booking is now in it and meetings is not. Both choices are kept.
	if !l.Visible("booking", true) || l.Visible("meetings", false) {
		t.Fatalf("after a change of the set: %+v", l)
	}
	// Showing an app of the set again needs no entry in Shown; hiding one that was turned on forgets it.
	l = l.Show("meetings", true)
	if slices.Contains(l.Shown, "meetings") || !l.Visible("meetings", true) {
		t.Fatalf("show inside the set: %+v", l)
	}
	l = l.Hide("booking")
	if slices.Contains(l.Shown, "booking") || l.Visible("booking", false) || l.Visible("booking", true) {
		t.Fatalf("hide an app that was turned on: %+v", l)
	}
	l = l.Show("booking", false).Show("booking", false)
	if !slices.Equal(l.Shown, []string{"booking"}) || len(l.Hidden) != 0 {
		t.Fatalf("show twice: %+v", l)
	}
}

func TestParseAndClean(t *testing.T) {
	l := Parse([]byte(`{"order":["booking","nope","booking"],"hidden":["x","meetings"],"shown":["calendar","y","calendar"],"feedOff":["checklists"]}`)).Clean(all)
	if !slices.Equal(l.Order, []string{"booking"}) || !slices.Equal(l.Hidden, []string{"meetings"}) ||
		!slices.Equal(l.Shown, []string{"calendar"}) || !slices.Equal(l.FeedOff, []string{"checklists"}) {
		t.Fatalf("got %+v", l)
	}
	if string((Layout{}).JSON()) != `{}` {
		t.Errorf("empty layout: %s", (Layout{}).JSON())
	}
	if got := Parse([]byte("not json")); len(got.Order)+len(got.Hidden)+len(got.FeedOff) != 0 {
		t.Fatalf("bad JSON gave %+v", got)
	}
	if got := Parse(l.JSON()); !slices.Equal(got.Order, l.Order) {
		t.Fatalf("round trip: %+v", got)
	}
}
