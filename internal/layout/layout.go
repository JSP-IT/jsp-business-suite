// Package layout is a person's dashboard layout: the order of the app tiles, the tiles they hide, the apps outside
// the organisation's app set that they turn on and the apps whose items they leave out of the feed. It stores only
// what differs from the default, so an app added to the suite later shows up for everyone, in its place, and in
// the feed, and a change of the app set keeps each person's own choices.
package layout

import (
	"encoding/json"
	"slices"
)

// Layout is stored as JSON.
type Layout struct {
	Order   []string `json:"order,omitempty"`   // module ids in the order the person wants them; others follow
	Hidden  []string `json:"hidden,omitempty"`  // tiles not shown on the dashboard
	Shown   []string `json:"shown,omitempty"`   // apps outside the app set that the person turned on
	FeedOff []string `json:"feedOff,omitempty"` // apps left out of the feed
}

// maxIDs bounds every list, so a stored layout stays small whatever is posted.
const maxIDs = 64

// Parse reads a stored layout. Anything unreadable gives the empty layout.
func Parse(b []byte) Layout {
	var l Layout
	if len(b) == 0 || json.Unmarshal(b, &l) != nil {
		return Layout{}
	}
	return l
}

// JSON returns the layout for storing.
func (l Layout) JSON() []byte {
	b, _ := json.Marshal(l)
	return b
}

// Clean keeps only known ids, once each.
func (l Layout) Clean(known []string) Layout {
	keep := func(ids []string) []string {
		var out []string
		for _, id := range ids {
			if slices.Contains(known, id) && !slices.Contains(out, id) && len(out) < maxIDs {
				out = append(out, id)
			}
		}
		return out
	}
	return Layout{Order: keep(l.Order), Hidden: keep(l.Hidden), Shown: keep(l.Shown), FeedOff: keep(l.FeedOff)}
}

// Arrange returns ids, which are in the default order, in the person's order: the ids the person has placed
// come first in their order, the rest follow in the default order.
func (l Layout) Arrange(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range l.Order {
		if slices.Contains(ids, id) && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// IsHidden tells whether the person has hidden the tile.
func (l Layout) IsHidden(id string) bool { return slices.Contains(l.Hidden, id) }

// Included tells whether the app is on for the person: in the organisation's app set (inSet), or turned on by the
// person. An app that is not included has no tile, no items under Today and no events in the calendar
// subscription; it keeps running, and a direct link to it works.
func (l Layout) Included(id string, inSet bool) bool { return inSet || slices.Contains(l.Shown, id) }

// Visible tells whether the app's tile is on the dashboard: included and not hidden.
func (l Layout) Visible(id string, inSet bool) bool { return l.Included(id, inSet) && !l.IsHidden(id) }

// Show puts a tile on the dashboard. An app outside the app set is remembered as turned on, so it stays on when
// the set changes.
func (l Layout) Show(id string, inSet bool) Layout {
	l.Hidden = set(l.Hidden, id, false)
	if !inSet {
		l.Shown = set(l.Shown, id, true)
	}
	return l
}

// Hide takes a tile off the dashboard, whether or not the app is in the app set.
func (l Layout) Hide(id string) Layout {
	l.Shown = set(l.Shown, id, false)
	l.Hidden = set(l.Hidden, id, true)
	return l
}

// InFeed tells whether the app's items are in the person's feed.
func (l Layout) InFeed(id string) bool { return !slices.Contains(l.FeedOff, id) }

// Move moves id one place up (by -1) or down (by +1) among ids, a group of tiles shown together in their
// default order. The whole arrangement of all is stored, so the order of other groups is kept.
func (l Layout) Move(all, group []string, id string, by int) Layout {
	arranged := l.Arrange(group)
	i := slices.Index(arranged, id)
	j := i + by
	if i < 0 || j < 0 || j >= len(arranged) {
		return l
	}
	arranged[i], arranged[j] = arranged[j], arranged[i]
	// Keep the order of the other groups as it is, then this group's new order.
	order := make([]string, 0, len(all))
	for _, x := range l.Arrange(all) {
		if !slices.Contains(group, x) {
			order = append(order, x)
		}
	}
	l.Order = append(order, arranged...)
	return l
}

// SetHidden shows or hides a tile.
func (l Layout) SetHidden(id string, hidden bool) Layout {
	l.Hidden = set(l.Hidden, id, hidden)
	return l
}

// SetInFeed adds an app to the feed or leaves it out.
func (l Layout) SetInFeed(id string, in bool) Layout {
	l.FeedOff = set(l.FeedOff, id, !in)
	return l
}

func set(ids []string, id string, on bool) []string {
	out := slices.DeleteFunc(slices.Clone(ids), func(x string) bool { return x == id })
	if on {
		out = append(out, id)
	}
	return out
}
