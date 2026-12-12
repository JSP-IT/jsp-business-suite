package web

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JSP-IT/jsp-business-suite/internal/auth"
	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/store"
)

const (
	// maxMessageText is the longest text of a message in one language, in characters.
	maxMessageText = 500
	// maxMessageLink is the longest link of a message.
	maxMessageLink = 500
	// maxMessageDays is the longest time window of a message.
	maxMessageDays = 366
	// localInput is the format of the form's date and time fields (datetime-local), in the suite's time zone.
	localInput = "2006-01-02T15:04"
)

// banner is an administrators' message under the top bar.
type banner struct {
	ID       int64
	Severity string
	Text     string
	Link     string
}

// chrome adds what the layout shows a signed-in person on every page: the administrators' messages they have not
// dismissed, the number of unread notifications when the dashboard already has the apps' answers, and the address
// that a dismissal returns to.
func (s *Server) chrome(r *http.Request, sess *auth.Session, data map[string]any) {
	t := sess.Tokens()
	if t == nil {
		return
	}
	lang, _ := data["Lang"].(string)
	ctx := r.Context()
	msgs, err := s.store.ActiveMessages(ctx, t.Subject, s.now())
	if err != nil {
		s.log.Warn("reading messages failed", "err", err)
	}
	var banners []banner
	for _, m := range msgs {
		banners = append(banners, banner{ID: m.ID, Severity: m.Severity, Text: m.Text(lang), Link: m.Link})
	}
	data["Banners"] = banners
	if n, ok := s.cachedUnread(ctx, t, lang); ok {
		data["Unread"] = n
	}
	here := "/"
	if r.Method == http.MethodGet {
		here = r.URL.RequestURI()
	}
	data["Here"] = here
}

// messageDismiss records that the person dismissed a message, and returns to the page. A script's request gets 204.
func (s *Server) messageDismiss(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.session(r)
	var t *auth.Tokens
	if ok {
		t = sess.Tokens()
	}
	if t == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.store.DismissMessage(r.Context(), id, t.Subject, t.Email)
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) && !errors.Is(err, strconv.ErrSyntax) && !errors.Is(err, strconv.ErrRange) {
		s.log.Error("saving a dismissal failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, localPath(r.PostFormValue("next")), http.StatusSeeOther)
}

// messagesAdmin returns the session and tokens of a suite administrator, or answers the request itself.
func (s *Server) messagesAdmin(w http.ResponseWriter, r *http.Request) (*auth.Session, *auth.Tokens, bool) {
	sess, t, ok := s.signedIn(w, r)
	if !ok {
		return nil, nil, false
	}
	if !t.HasRoleNamed(s.cfg.ClientID, "admin") {
		s.errorPage(w, r, http.StatusForbidden, "message.admins_only")
		return nil, nil, false
	}
	return sess, t, true
}

// messageForm is the values of the message form, as typed.
type messageForm struct {
	ID int64

	Severity, TextFI, TextEN, Link, Starts, Ends string
}

// messageRow is one message in the administrators' list.
type messageRow struct {
	store.Message
	Text, Short, Window, State string
}

// messageDone are the notices after an action, by the done parameter.
var messageDone = map[string]string{
	"saved":   "message.done_saved",
	"ended":   "message.done_ended",
	"deleted": "message.done_deleted",
}

func (s *Server) localTime(t time.Time) string { return t.In(s.cfg.TimeZone).Format(localInput) }

// messagesPage lists the messages and has the form for a new one, or for changing one (?edit=id).
func (s *Server) messagesPage(w http.ResponseWriter, r *http.Request) {
	sess, _, ok := s.messagesAdmin(w, r)
	if !ok {
		return
	}
	now := s.now()
	form := messageForm{Severity: "info", Starts: s.localTime(now), Ends: s.localTime(now.Add(24 * time.Hour))}
	if id, err := strconv.ParseInt(r.URL.Query().Get("edit"), 10, 64); err == nil {
		m, err := s.store.Message(r.Context(), id)
		if err == nil {
			form = messageForm{ID: m.ID, Severity: m.Severity, TextFI: m.TextFI, TextEN: m.TextEN, Link: m.Link,
				Starts: s.localTime(m.Starts), Ends: s.localTime(m.Ends)}
		}
	}
	s.renderMessages(w, r, http.StatusOK, sess, form, nil)
}

func (s *Server) renderMessages(w http.ResponseWriter, r *http.Request, status int, sess *auth.Session, form messageForm, problems []string) {
	lang := s.lang(r)
	list, err := s.store.Messages(r.Context())
	if err != nil {
		s.log.Error("reading messages failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "message.read_failed")
		return
	}
	now := s.now()
	var rows []messageRow
	for _, m := range list {
		row := messageRow{Message: m, Text: m.Text(lang), State: "active",
			Window: i18n.T(lang, "message.window", i18n.DateTime(lang, m.Starts.In(s.cfg.TimeZone)), i18n.DateTime(lang, m.Ends.In(s.cfg.TimeZone)))}
		row.Short = shortText(row.Text, 60)
		switch {
		case now.Before(m.Starts):
			row.State = "upcoming"
		case !now.Before(m.Ends):
			row.State = "ended"
		}
		rows = append(rows, row)
	}
	s.render(w, r, status, "messages", map[string]any{
		"Lang": lang, "Session": sess, "Form": form, "Problems": problems, "Rows": rows, "Done": messageDone[r.URL.Query().Get("done")],
		"Zone": s.cfg.TimeZone.String(), "MaxText": maxMessageText, "MaxLink": maxMessageLink,
	})
}

func shortText(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// oneLine joins the lines of a text: a banner is one paragraph.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// validLink tells whether a message's link is an http or https address without a user name or password.
func validLink(link string) bool {
	u, err := url.Parse(link)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil && len(link) <= maxMessageLink &&
		!strings.ContainsAny(link, " \t\r\n")
}

// parseMessage checks the form and makes the message of it; problems are i18n keys.
func (s *Server) parseMessage(f messageForm) (store.Message, []string) {
	m := store.Message{ID: f.ID, Severity: "info", TextFI: oneLine(f.TextFI), TextEN: oneLine(f.TextEN), Link: strings.TrimSpace(f.Link)}
	if f.Severity == "warning" {
		m.Severity = "warning"
	}
	var problems []string
	if m.TextFI == "" && m.TextEN == "" {
		problems = append(problems, "message.problem_text")
	}
	if utf8.RuneCountInString(m.TextFI) > maxMessageText || utf8.RuneCountInString(m.TextEN) > maxMessageText {
		problems = append(problems, "message.problem_long")
	}
	if m.Link != "" && !validLink(m.Link) {
		problems = append(problems, "message.problem_link")
	}
	starts, err1 := time.ParseInLocation(localInput, strings.TrimSpace(f.Starts), s.cfg.TimeZone)
	ends, err2 := time.ParseInLocation(localInput, strings.TrimSpace(f.Ends), s.cfg.TimeZone)
	switch {
	case err1 != nil || err2 != nil:
		problems = append(problems, "message.problem_time")
	case !ends.After(starts):
		problems = append(problems, "message.problem_order")
	case ends.Sub(starts) > maxMessageDays*24*time.Hour:
		problems = append(problems, "message.problem_window")
	}
	m.Starts, m.Ends = starts, ends
	return m, problems
}

// messagesPost saves, ends or deletes a message.
func (s *Server) messagesPost(w http.ResponseWriter, r *http.Request) {
	sess, t, ok := s.messagesAdmin(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(sess.CSRF)) != 1 {
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	ctx := r.Context()
	id, _ := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	var err error
	done := ""
	switch r.PostFormValue("action") {
	case "save":
		form := messageForm{ID: id, Severity: r.PostFormValue("severity"), TextFI: r.PostFormValue("text_fi"), TextEN: r.PostFormValue("text_en"),
			Link: r.PostFormValue("link"), Starts: r.PostFormValue("starts"), Ends: r.PostFormValue("ends")}
		m, problems := s.parseMessage(form)
		if len(problems) > 0 {
			s.renderMessages(w, r, http.StatusBadRequest, sess, form, problems)
			return
		}
		m.CreatedBy = t.Email
		_, err = s.store.SaveMessage(ctx, m)
		done = "saved"
	case "end":
		err, done = s.store.EndMessage(ctx, id), "ended"
	case "delete":
		err, done = s.store.DeleteMessage(ctx, id), "deleted"
	default:
		s.errorPage(w, r, http.StatusBadRequest, "error.bad_request")
		return
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		s.errorPage(w, r, http.StatusNotFound, "message.not_found")
		return
	case err != nil:
		s.log.Error("saving a message failed", "err", err)
		s.errorPage(w, r, http.StatusInternalServerError, "error.save_failed")
		return
	}
	s.log.Info("message changed", "action", r.PostFormValue("action"), "id", id)
	http.Redirect(w, r, "/messages?done="+done, http.StatusSeeOther)
}
