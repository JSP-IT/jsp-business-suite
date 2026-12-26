package web

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/JSP-IT/jsp-business-suite/internal/config"
	"github.com/JSP-IT/jsp-business-suite/internal/feed"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
)

const (
	overdueDays = 84 // how far back Today looks for open items; with today and the coming week the longest range apps answer
	comingDays  = 7
	shownRows   = 8 // rows of a group that are shown at once; the rest open from a line
)

// rowGroup is a group of Today whose rows are not of this day.
type rowGroup struct {
	Rows, More []feedRow
	Count      int
}

func groupOf(rows []feedRow) rowGroup {
	n := min(len(rows), shownRows)
	return rowGroup{Rows: rows[:n], More: rows[n:], Count: len(rows)}
}

// aroundToday asks the apps for the person's items before and after today: what is overdue and what is coming. An
// app marks an earlier item that still waits for something with the tone warning or danger; what is done or over is
// left out. A repeating item is shown once, at its next time.
func (s *Server) aroundToday(ctx context.Context, mods []config.Enabled, token, lang string, now time.Time) (overdue, coming []feedRow, missing []string) {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := start.AddDate(0, 0, 1)
	answers := make([]*feed.AgendaAnswer, len(mods))
	errs := make([]error, len(mods))
	var wg sync.WaitGroup
	for i, m := range mods {
		wg.Go(func() {
			answers[i], errs[i] = s.agendas.Agenda(ctx, m.InternalURL, m.URL, token, lang, feed.ScopeAll, start.AddDate(0, 0, -overdueDays), start.AddDate(0, 0, comingDays))
		})
	}
	wg.Wait()
	for i, m := range mods {
		if err := errs[i]; err != nil {
			if !errors.Is(err, feed.ErrNotSupported) {
				if !errors.Is(err, feed.ErrForbidden) {
					s.log.Warn("agenda failed", "module", m.ID, "err", err)
				}
				missing = append(missing, m.In(lang).Name)
			}
			continue
		}
		seen := map[string]bool{}
		items := slices.Clone(answers[i].Items)
		slices.SortStableFunc(items, func(a, b feed.Item) int { return a.Time.Compare(b.Time) })
		for _, it := range items {
			r := feedRow{Entry: feed.Entry{Module: m.ID, Item: it}, Name: m.In(lang).Name, Monogram: m.Monogram, Clock: i18n.ShortDate(lang, it.Time.In(now.Location()))}
			if it.URL != "" {
				r.Link = m.SignInURL(it.URL, lang)
			}
			switch {
			case it.Time.Before(start) && (it.Tone == "warning" || it.Tone == "danger"):
				overdue = append(overdue, r)
			case !it.Time.Before(tomorrow) && !seen[it.Title]:
				seen[it.Title] = true
				if !it.AllDay {
					r.Clock += " " + i18n.Clock(lang, it.Time.In(now.Location()))
				}
				coming = append(coming, r)
			}
		}
	}
	// The latest overdue item and the nearest coming one first.
	slices.SortStableFunc(overdue, func(a, b feedRow) int { return b.Time.Compare(a.Time) })
	slices.SortStableFunc(coming, func(a, b feedRow) int { return a.Time.Compare(b.Time) })
	return overdue, coming, missing
}

// mineCookie remembers the person's choice "Only mine" of Today in this browser.
const mineCookie = "suite_today_mine"

// onlyMine tells whether Today shows only the person's own items: the choice in the address (mine=1 or mine=0, the last
// one counts), which is remembered, or else the remembered one.
func (s *Server) onlyMine(w http.ResponseWriter, r *http.Request) bool {
	if v := r.URL.Query()["mine"]; len(v) > 0 {
		mine := v[len(v)-1] == "1"
		c := &http.Cookie{Name: mineCookie, Value: "1", Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode}
		if !mine {
			c.Value, c.MaxAge = "", -1
		}
		http.SetCookie(w, c)
		return mine
	}
	c, err := r.Cookie(mineCookie)
	return err == nil && c.Value == "1"
}

// show prepares the merged items for the page: all of them, or only the person's own. The cached view stays as it is.
func (v feedView) show(mine bool) feedView {
	late, next := v.Late, v.Next
	if mine {
		untold := map[string]bool{}
		own := func(rows []feedRow) []feedRow {
			var out []feedRow
			for _, r := range rows {
				switch {
				case r.Mine == nil:
					if !untold[r.Name] {
						untold[r.Name] = true
						v.Untold = append(v.Untold, r.Name)
					}
				case *r.Mine:
					out = append(out, r)
				}
			}
			return out
		}
		v.Untold, v.OnlyMine = nil, true
		late, next = own(late), own(next)
		v.AllDay, v.Timed, v.Activity = own(v.AllDay), own(v.Timed), own(v.Activity)
		v.Count = len(v.AllDay) + len(v.Timed) + len(v.Activity)
	}
	v.Overdue, v.Coming, v.Happened = groupOf(late), groupOf(next), groupOf(v.Activity)
	return v
}
