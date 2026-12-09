package transfer

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Errors of the Keycloak admin API.
var (
	ErrKeycloakForbidden   = errors.New("the sign-in service did not allow the request")
	ErrKeycloakUnavailable = errors.New("the sign-in service is not reachable")
)

// statusError is an answer of the admin API other than success, 401 and 403.
type statusError struct {
	Code    int
	Message string
}

func (e *statusError) Error() string { return fmt.Sprintf("status %d: %s", e.Code, e.Message) }

func isStatus(err error, code int) bool {
	var se *statusError
	return errors.As(err, &se) && se.Code == code
}

// AdminBase derives the realm's admin API address and the realm's name from the issuer:
// https://auth.example.com/realms/jsp-suite gives https://auth.example.com/admin/realms/jsp-suite.
func AdminBase(issuer string) (base, realm string, ok bool) {
	i := strings.LastIndex(issuer, "/realms/")
	if i < 0 {
		return "", "", false
	}
	realm = strings.TrimRight(issuer[i+len("/realms/"):], "/")
	if realm == "" || strings.Contains(realm, "/") {
		return "", "", false
	}
	return issuer[:i] + "/admin/realms/" + realm, realm, true
}

// KeycloakAdmin reads and creates the realm's people through the Keycloak admin REST API, with the administrator's
// own access token: the dashboard has no service account. The admin API accepts only tokens whose audience includes
// its address, which the client scope kc-admin-api adds.
type KeycloakAdmin struct {
	Base  string // e.g. https://auth.example.com/admin/realms/jsp-suite
	Realm string
	HTTP  *http.Client
	// Token gives a current access token of the administrator whose audience includes the admin API (Keycloak's
	// client scope kc-admin-api). Keep such tokens away from the apps.
	Token func(ctx context.Context) (string, error)

	mu      sync.Mutex
	clients map[string]string // client id → internal id; "" for a client that does not exist
}

const (
	kcTimeout  = 30 * time.Second
	kcPage     = 100
	kcMaxBody  = 16 << 20
	kcParallel = 6
)

// call sends one request. out, when not nil, receives the JSON answer. The answer's headers are returned.
func (k *KeycloakAdmin) call(ctx context.Context, method, path string, body, out any) (http.Header, error) {
	token, err := k.Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKeycloakForbidden, err)
	}
	ctx, cancel := context.WithTimeout(ctx, kcTimeout)
	defer cancel()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, k.Base+path, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	hc := k.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeycloakUnavailable, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("%w: %s %s: status %d", ErrKeycloakForbidden, method, path, resp.StatusCode)
	case resp.StatusCode >= 500:
		return nil, fmt.Errorf("%w: %s %s: status %d", ErrKeycloakUnavailable, method, path, resp.StatusCode)
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		var e struct {
			Error        string `json:"error"`
			ErrorMessage string `json:"errorMessage"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e)
		msg := e.ErrorMessage
		if msg == "" {
			msg = e.Error
		}
		return nil, &statusError{Code: resp.StatusCode, Message: clip(msg, 200)}
	}
	if out != nil {
		if err := json.NewDecoder(io.LimitReader(resp.Body, kcMaxBody)).Decode(out); err != nil {
			return nil, fmt.Errorf("%w: %s %s: %v", ErrKeycloakUnavailable, method, path, err)
		}
	}
	return resp.Header, nil
}

type kcUser struct {
	ID                       string              `json:"id"`
	Username                 string              `json:"username"`
	Email                    string              `json:"email"`
	FirstName                string              `json:"firstName"`
	LastName                 string              `json:"lastName"`
	Enabled                  bool                `json:"enabled"`
	EmailVerified            bool                `json:"emailVerified"`
	Attributes               map[string][]string `json:"attributes"`
	ServiceAccountClientLink string              `json:"serviceAccountClientLink"`
}

type kcRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ClientRole  bool   `json:"clientRole"`
	ContainerID string `json:"containerId"`
}

type kcGroup struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

// users lists every user of the realm, a page at a time.
func (k *KeycloakAdmin) users(ctx context.Context, brief bool) ([]kcUser, error) {
	var all []kcUser
	for first := 0; ; first += kcPage {
		var page []kcUser
		q := url.Values{"first": {fmt.Sprint(first)}, "max": {fmt.Sprint(kcPage)}, "briefRepresentation": {fmt.Sprint(brief)}}
		if _, err := k.call(ctx, http.MethodGet, "/users?"+q.Encode(), nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < kcPage {
			return all, nil
		}
	}
}

func isServiceAccount(u kcUser) bool {
	return u.ServiceAccountClientLink != "" || strings.HasPrefix(u.Username, "service-account-")
}

// defaults are the realm's default roles and their parts, which every new user gets by themselves and which the
// export leaves out: realm role names, and client roles as "<client internal id>/<name>".
func (k *KeycloakAdmin) defaults(ctx context.Context) map[string]bool {
	name := "default-roles-" + k.Realm
	out := map[string]bool{name: true}
	var composites []kcRole
	if _, err := k.call(ctx, http.MethodGet, "/roles/"+url.PathEscape(name)+"/composites", nil, &composites); err != nil {
		// Keycloak's own defaults.
		out["offline_access"], out["uma_authorization"] = true, true
		return out
	}
	for _, r := range composites {
		if r.ClientRole {
			out[r.ContainerID+"/"+r.Name] = true
		} else {
			out[r.Name] = true
		}
	}
	return out
}

// ExportUsers reads every person of the realm with their groups and roles. Service accounts, credentials, ids and
// federated identities are left out, and of the attributes only locale is kept. emails maps each person's id (the
// subject of their tokens) to their email address.
func (k *KeycloakAdmin) ExportUsers(ctx context.Context) (users []User, emails map[string]string, err error) {
	list, err := k.users(ctx, false)
	if err != nil {
		return nil, nil, err
	}
	defaults := k.defaults(ctx)
	list = slices.DeleteFunc(list, isServiceAccount)
	out := make([]User, len(list))
	errs := make([]error, len(list))
	sem := make(chan struct{}, kcParallel)
	var wg sync.WaitGroup
	for i, u := range list {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i], errs[i] = k.exportUser(ctx, u, defaults)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, nil, err
	}
	emails = map[string]string{}
	for _, u := range list {
		if u.Email != "" {
			emails[u.ID] = u.Email
		}
	}
	slices.SortFunc(out, func(a, b User) int {
		if c := strings.Compare(strings.ToLower(a.Email), strings.ToLower(b.Email)); c != 0 {
			return c
		}
		return strings.Compare(a.Username, b.Username)
	})
	return out, emails, nil
}

func (k *KeycloakAdmin) exportUser(ctx context.Context, u kcUser, defaults map[string]bool) (User, error) {
	out := User{Username: u.Username, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName, Enabled: u.Enabled,
		EmailVerified: u.EmailVerified, Groups: []string{}, RealmRoles: []string{}, ClientRoles: map[string][]string{}}
	if l := u.Attributes["locale"]; len(l) > 0 {
		out.Attributes = map[string][]string{"locale": l}
	}
	groups, err := k.userGroups(ctx, u.ID)
	if err != nil {
		return out, err
	}
	for _, g := range groups {
		out.Groups = append(out.Groups, g.Path)
	}
	slices.Sort(out.Groups)
	var m struct {
		RealmMappings  []kcRole `json:"realmMappings"`
		ClientMappings map[string]struct {
			ID       string   `json:"id"`
			Client   string   `json:"client"`
			Mappings []kcRole `json:"mappings"`
		} `json:"clientMappings"`
	}
	if _, err := k.call(ctx, http.MethodGet, "/users/"+url.PathEscape(u.ID)+"/role-mappings", nil, &m); err != nil {
		return out, err
	}
	for _, r := range m.RealmMappings {
		if !defaults[r.Name] && !strings.HasPrefix(r.Name, "default-roles-") {
			out.RealmRoles = append(out.RealmRoles, r.Name)
		}
	}
	slices.Sort(out.RealmRoles)
	for clientID, cm := range m.ClientMappings {
		var names []string
		for _, r := range cm.Mappings {
			if !defaults[cm.ID+"/"+r.Name] {
				names = append(names, r.Name)
			}
		}
		if len(names) > 0 {
			slices.Sort(names)
			out.ClientRoles[clientID] = names
		}
	}
	return out, nil
}

func (k *KeycloakAdmin) userGroups(ctx context.Context, id string) ([]kcGroup, error) {
	var groups []kcGroup
	_, err := k.call(ctx, http.MethodGet, "/users/"+url.PathEscape(id)+"/groups?briefRepresentation=true&first=0&max=1000", nil, &groups)
	return groups, err
}

// Existing is a person who is already in the realm.
type Existing struct {
	ID       string
	Username string
}

// ExistingByEmail lists the realm's people by their email address in lower case.
func (k *KeycloakAdmin) ExistingByEmail(ctx context.Context) (map[string]Existing, error) {
	list, err := k.users(ctx, true)
	if err != nil {
		return nil, err
	}
	out := map[string]Existing{}
	for _, u := range list {
		if u.Email != "" && !isServiceAccount(u) {
			out[strings.ToLower(u.Email)] = Existing{ID: u.ID, Username: u.Username}
		}
	}
	return out, nil
}

// UserResult is what the import did for one person.
type UserResult struct {
	Email    string
	Username string
	Name     string
	// Created is true for a new user; Password is then the temporary password, shown once.
	Created  bool
	Password string
	Subject  string
	// MissingGroups are groups of the package that this realm does not have; NotGranted are roles that do not exist
	// here or that the administrator may not grant, as "role" or "client: role".
	MissingGroups []string
	NotGranted    []string
	// Problem is set when the person could not be created or completed: create or password, with Detail.
	Problem string
	Detail  string
}

// ImportUsers creates the package's people who are not in the realm yet, with a temporary password, their groups
// and roles. A person whose email address is already there is left as they are, except that missing groups are
// added. It stops at an error of the sign-in service as a whole (ErrKeycloakForbidden, ErrKeycloakUnavailable) and
// returns the results so far.
func (k *KeycloakAdmin) ImportUsers(ctx context.Context, users []User) ([]UserResult, error) {
	existing, err := k.ExistingByEmail(ctx)
	if err != nil {
		return nil, err
	}
	groups := map[string]string{} // path → id; "" for a group that does not exist
	var out []UserResult
	for _, u := range users {
		res, err := k.importUser(ctx, u, existing, groups)
		if err != nil {
			return out, err
		}
		if res.Subject != "" {
			existing[strings.ToLower(u.Email)] = Existing{ID: res.Subject, Username: res.Username}
		}
		out = append(out, res)
	}
	return out, nil
}

// fatal tells errors that stop the whole import from errors of one person: the sign-in service is down, or it
// does not let the administrator create people at all.
func fatal(err error) bool { return errors.Is(err, ErrKeycloakForbidden) || down(err) }

// down tells that the sign-in service did not answer.
func down(err error) bool {
	return errors.Is(err, ErrKeycloakUnavailable) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (k *KeycloakAdmin) importUser(ctx context.Context, u User, existing map[string]Existing, groups map[string]string) (UserResult, error) {
	email := strings.TrimSpace(u.Email)
	res := UserResult{Email: email, Username: u.Username, Name: strings.TrimSpace(u.FirstName + " " + u.LastName)}
	if email == "" {
		res.Problem = "no_email"
		return res, nil
	}
	if ex, ok := existing[strings.ToLower(email)]; ok {
		res.Subject, res.Username = ex.ID, ex.Username
		have, err := k.userGroups(ctx, ex.ID)
		if err != nil {
			return res, err
		}
		var want []string
		for _, p := range u.Groups {
			if !slices.ContainsFunc(have, func(g kcGroup) bool { return g.Path == p }) {
				want = append(want, p)
			}
		}
		return res, k.joinGroups(ctx, &res, want, groups)
	}

	attrs := map[string][]string{}
	if l := u.Attributes["locale"]; len(l) > 0 {
		attrs["locale"] = l
	}
	rep := map[string]any{"username": u.Username, "email": email, "firstName": u.FirstName, "lastName": u.LastName,
		"enabled": u.Enabled, "emailVerified": true, "attributes": attrs}
	if u.Username == "" {
		rep["username"] = email
	}
	hdr, err := k.call(ctx, http.MethodPost, "/users", rep, nil)
	if isStatus(err, http.StatusConflict) && rep["username"] != email {
		// The username is taken by someone else: the email address is the username then.
		rep["username"] = email
		hdr, err = k.call(ctx, http.MethodPost, "/users", rep, nil)
	}
	if err != nil {
		if fatal(err) {
			return res, err
		}
		res.Problem, res.Detail = "create", errorDetail(err)
		return res, nil
	}
	res.Username = rep["username"].(string)
	id := lastSegment(hdr.Get("Location"))
	if id == "" {
		var found []kcUser
		q := url.Values{"email": {email}, "exact": {"true"}, "briefRepresentation": {"true"}}
		if _, err := k.call(ctx, http.MethodGet, "/users?"+q.Encode(), nil, &found); err != nil {
			return res, err
		}
		if len(found) != 1 {
			return res, fmt.Errorf("%w: the created user %s was not found", ErrKeycloakUnavailable, email)
		}
		id = found[0].ID
	}
	res.Subject = id
	password := NewPassword()
	_, err = k.call(ctx, http.MethodPut, "/users/"+url.PathEscape(id)+"/reset-password",
		map[string]any{"type": "password", "value": password, "temporary": true}, nil)
	if err != nil {
		if fatal(err) {
			return res, err
		}
		res.Problem, res.Detail = "password", errorDetail(err)
	} else {
		res.Created, res.Password = true, password
	}
	if err := k.joinGroups(ctx, &res, u.Groups, groups); err != nil {
		return res, err
	}
	if err := k.grantRealmRoles(ctx, &res, id, u.RealmRoles); err != nil {
		return res, err
	}
	clientIDs := make([]string, 0, len(u.ClientRoles))
	for c := range u.ClientRoles {
		clientIDs = append(clientIDs, c)
	}
	slices.Sort(clientIDs)
	for _, c := range clientIDs {
		if err := k.grantClientRoles(ctx, &res, id, c, u.ClientRoles[c]); err != nil {
			return res, err
		}
	}
	return res, nil
}

func errorDetail(err error) string {
	var se *statusError
	if errors.As(err, &se) {
		return se.Message
	}
	return ""
}

func lastSegment(location string) string {
	u, err := url.Parse(location)
	if err != nil || location == "" {
		return ""
	}
	p := strings.TrimRight(u.Path, "/")
	return p[strings.LastIndex(p, "/")+1:]
}

// group finds a group by its path, remembering the answer.
func (k *KeycloakAdmin) group(ctx context.Context, path string, cache map[string]string) (string, error) {
	if id, ok := cache[path]; ok {
		return id, nil
	}
	segs := strings.Split(strings.Trim(path, "/"), "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	var g kcGroup
	_, err := k.call(ctx, http.MethodGet, "/group-by-path/"+strings.Join(segs, "/"), nil, &g)
	switch {
	case isStatus(err, http.StatusNotFound):
		cache[path] = ""
		return "", nil
	case err != nil:
		return "", err
	}
	cache[path] = g.ID
	return g.ID, nil
}

func (k *KeycloakAdmin) joinGroups(ctx context.Context, res *UserResult, paths []string, cache map[string]string) error {
	for _, p := range paths {
		if p == "" || p == "/" {
			continue
		}
		gid, err := k.group(ctx, p, cache)
		if err != nil {
			if down(err) {
				return err
			}
			res.MissingGroups = append(res.MissingGroups, p)
			continue
		}
		if gid == "" {
			res.MissingGroups = append(res.MissingGroups, p)
			continue
		}
		if _, err := k.call(ctx, http.MethodPut, "/users/"+url.PathEscape(res.Subject)+"/groups/"+url.PathEscape(gid), nil, nil); err != nil {
			if down(err) {
				return err
			}
			res.MissingGroups = append(res.MissingGroups, p)
		}
	}
	return nil
}

// grant gives the roles that are available to the user (the ones that exist and that the administrator may grant)
// and reports the others.
func (k *KeycloakAdmin) grant(ctx context.Context, res *UserResult, path string, names []string, label func(string) string) error {
	if len(names) == 0 {
		return nil
	}
	var avail []kcRole
	if _, err := k.call(ctx, http.MethodGet, path+"/available", nil, &avail); err != nil {
		if down(err) {
			return err
		}
		for _, n := range names {
			res.NotGranted = append(res.NotGranted, label(n))
		}
		return nil
	}
	var give []kcRole
	for _, n := range names {
		i := slices.IndexFunc(avail, func(r kcRole) bool { return r.Name == n })
		if i < 0 {
			res.NotGranted = append(res.NotGranted, label(n))
			continue
		}
		give = append(give, kcRole{ID: avail[i].ID, Name: n})
	}
	if len(give) == 0 {
		return nil
	}
	body := make([]map[string]string, len(give))
	for i, r := range give {
		body[i] = map[string]string{"id": r.ID, "name": r.Name}
	}
	if _, err := k.call(ctx, http.MethodPost, path, body, nil); err != nil {
		if down(err) {
			return err
		}
		for _, r := range give {
			res.NotGranted = append(res.NotGranted, label(r.Name))
		}
	}
	return nil
}

func (k *KeycloakAdmin) grantRealmRoles(ctx context.Context, res *UserResult, id string, names []string) error {
	return k.grant(ctx, res, "/users/"+url.PathEscape(id)+"/role-mappings/realm", names, func(n string) string { return n })
}

func (k *KeycloakAdmin) grantClientRoles(ctx context.Context, res *UserResult, id, clientID string, names []string) error {
	label := func(n string) string { return clientID + ": " + n }
	cid, err := k.clientUUID(ctx, clientID)
	if err != nil {
		if down(err) {
			return err
		}
		cid = ""
	}
	if cid == "" {
		for _, n := range names {
			res.NotGranted = append(res.NotGranted, label(n))
		}
		return nil
	}
	return k.grant(ctx, res, "/users/"+url.PathEscape(id)+"/role-mappings/clients/"+url.PathEscape(cid), names, label)
}

// clientUUID finds a client's internal id by its client id; "" when there is no such client.
func (k *KeycloakAdmin) clientUUID(ctx context.Context, clientID string) (string, error) {
	k.mu.Lock()
	id, ok := k.clients[clientID]
	k.mu.Unlock()
	if ok {
		return id, nil
	}
	var found []struct {
		ID       string `json:"id"`
		ClientID string `json:"clientId"`
	}
	q := url.Values{"clientId": {clientID}}
	if _, err := k.call(ctx, http.MethodGet, "/clients?"+q.Encode(), nil, &found); err != nil {
		return "", err
	}
	for _, c := range found {
		if c.ClientID == clientID {
			id = c.ID
		}
	}
	k.mu.Lock()
	if k.clients == nil {
		k.clients = map[string]string{}
	}
	k.clients[clientID] = id
	k.mu.Unlock()
	return id, nil
}

// passwordAlphabet has no characters that are easy to mix up (0 O o, 1 l I).
const passwordAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NewPassword returns a temporary password: 20 random characters in groups of five, such as
// "k7Hq2-mPx9r-T4wbn-Zc8eV" (about 116 bits).
func NewPassword() string {
	var b strings.Builder
	n := big.NewInt(int64(len(passwordAlphabet)))
	for i := range 20 {
		if i > 0 && i%5 == 0 {
			b.WriteByte('-')
		}
		r, err := rand.Int(rand.Reader, n)
		if err != nil {
			panic(err) // crypto/rand does not fail on supported platforms
		}
		b.WriteByte(passwordAlphabet[r.Int64()])
	}
	return b.String()
}
