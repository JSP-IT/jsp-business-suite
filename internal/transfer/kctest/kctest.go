// Package kctest is a small fake of the Keycloak admin REST API for tests: users, groups, realm and client roles,
// and passwords, in memory.
package kctest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// User is a user of the fake realm.
type User struct {
	ID, Username, Email, FirstName, LastName string
	Enabled, EmailVerified                   bool
	Attributes                               map[string][]string
	ServiceAccount                           string              // the client of a service account
	Groups                                   []string            // paths
	RealmRoles                               []string            // names
	ClientRoles                              map[string][]string // by client id
	Password                                 string
	Temporary                                bool
}

// Fake is the realm.
type Fake struct {
	Realm string
	// Token is the one bearer token the fake accepts. It stands for an access token whose audience includes the
	// admin API (Keycloak's client scope kc-admin-api); any other token gets 401, as from Keycloak.
	Token string

	mu     sync.Mutex
	Users  []*User
	Groups []string // paths
	// Roles: the realm's roles, and the clients' roles by client id.
	RealmRoles  []string
	ClientRoles map[string][]string
	// NotMappable are the roles the administrator may not grant: a realm role's name or "client: role".
	NotMappable map[string]bool
	// NoClientView refuses the client list (403), as Keycloak does without view-clients.
	NoClientView bool
	// Forbidden refuses every request (403).
	Forbidden bool
	Requests  []string
	next      int
}

// New makes a realm with Keycloak's default roles and the suite's groups.
func New(realm string) *Fake {
	return &Fake{
		Realm:      realm,
		Token:      "admin-api-token",
		Groups:     []string{"/Administrators", "/Managers", "/Staff"},
		RealmRoles: []string{"default-roles-" + realm, "offline_access", "uma_authorization"},
		ClientRoles: map[string][]string{
			"account": {"manage-account", "view-profile"}, "realm-management": {"manage-users", "view-users", "view-clients"},
			"suite-portal": {"user", "admin"}, "contract-reminder": {"viewer", "editor", "admin"},
		},
		NotMappable: map[string]bool{},
	}
}

// Add puts a user in the realm and returns it.
func (f *Fake) Add(u User) *User {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	if u.ID == "" {
		u.ID = fmt.Sprintf("u-%d", f.next)
	}
	if u.ClientRoles == nil {
		u.ClientRoles = map[string][]string{}
	}
	f.Users = append(f.Users, &u)
	return &u
}

// User finds a user by email (case-insensitive); nil when there is none.
func (f *Fake) User(email string) *User {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.byEmail(email)
}

func (f *Fake) byEmail(email string) *User {
	for _, u := range f.Users {
		if strings.EqualFold(u.Email, email) {
			return u
		}
	}
	return nil
}

func (f *Fake) byID(id string) *User {
	for _, u := range f.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}

// Count is the number of users.
func (f *Fake) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Users)
}

func clientUUID(clientID string) string { return "c-" + clientID }

func roleID(client, name string) string {
	if client == "" {
		return "rr-" + name
	}
	return "cr-" + client + "-" + name
}

func groupID(path string) string { return "g-" + strings.Trim(path, "/") }

type role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ClientRole  bool   `json:"clientRole"`
	ContainerID string `json:"containerId,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Handler serves the admin API under /admin/realms/<realm>.
func (f *Fake) Handler() http.Handler {
	mux := http.NewServeMux()
	p := "/admin/realms/" + f.Realm
	mux.HandleFunc("GET "+p+"/users", f.listUsers)
	mux.HandleFunc("POST "+p+"/users", f.createUser)
	mux.HandleFunc("GET "+p+"/users/{id}/groups", f.userGroups)
	mux.HandleFunc("PUT "+p+"/users/{id}/groups/{gid}", f.joinGroup)
	mux.HandleFunc("GET "+p+"/users/{id}/role-mappings", f.roleMappings)
	mux.HandleFunc("PUT "+p+"/users/{id}/reset-password", f.resetPassword)
	mux.HandleFunc("GET "+p+"/users/{id}/role-mappings/realm/available", f.available)
	mux.HandleFunc("POST "+p+"/users/{id}/role-mappings/realm", f.grant)
	mux.HandleFunc("GET "+p+"/users/{id}/role-mappings/clients/{cid}/available", f.available)
	mux.HandleFunc("POST "+p+"/users/{id}/role-mappings/clients/{cid}", f.grant)
	mux.HandleFunc("GET "+p+"/roles/{name}/composites", f.composites)
	mux.HandleFunc("GET "+p+"/group-by-path/{path...}", f.groupByPath)
	mux.HandleFunc("GET "+p+"/clients", f.clients)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.Requests = append(f.Requests, r.Method+" "+r.URL.Path)
		forbidden := f.Forbidden
		f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+f.Token {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "HTTP 401 Unauthorized"})
			return
		}
		if forbidden {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "HTTP 403 Forbidden"})
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		mux.ServeHTTP(w, r)
	})
}

func (f *Fake) listUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var list []map[string]any
	for _, u := range f.Users {
		if e := q.Get("email"); e != "" && !strings.EqualFold(e, u.Email) {
			continue
		}
		if n := q.Get("username"); n != "" && n != u.Username {
			continue
		}
		m := map[string]any{"id": u.ID, "username": u.Username, "email": u.Email, "firstName": u.FirstName, "lastName": u.LastName,
			"enabled": u.Enabled, "emailVerified": u.EmailVerified}
		if q.Get("briefRepresentation") != "true" {
			m["attributes"] = u.Attributes
			if u.ServiceAccount != "" {
				m["serviceAccountClientLink"] = u.ServiceAccount
			}
		}
		list = append(list, m)
	}
	first, _ := strconv.Atoi(q.Get("first"))
	max, err := strconv.Atoi(q.Get("max"))
	if err != nil {
		max = 100
	}
	first = min(first, len(list))
	end := min(first+max, len(list))
	out := list[first:end]
	if out == nil {
		out = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, out)
}

func (f *Fake) createUser(w http.ResponseWriter, r *http.Request) {
	var rep struct {
		Username, Email, FirstName, LastName string
		Enabled, EmailVerified               bool
		Attributes                           map[string][]string
	}
	if err := json.NewDecoder(r.Body).Decode(&rep); err != nil || rep.Email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"errorMessage": "invalid user"})
		return
	}
	for _, u := range f.Users {
		if strings.EqualFold(u.Username, rep.Username) {
			writeJSON(w, http.StatusConflict, map[string]string{"errorMessage": "User exists with same username"})
			return
		}
		if strings.EqualFold(u.Email, rep.Email) {
			writeJSON(w, http.StatusConflict, map[string]string{"errorMessage": "User exists with same email"})
			return
		}
	}
	f.next++
	u := &User{ID: fmt.Sprintf("u-%d", f.next), Username: strings.ToLower(rep.Username), Email: rep.Email, FirstName: rep.FirstName,
		LastName: rep.LastName, Enabled: rep.Enabled, EmailVerified: rep.EmailVerified, Attributes: rep.Attributes,
		RealmRoles: []string{"default-roles-" + f.Realm}, ClientRoles: map[string][]string{}}
	f.Users = append(f.Users, u)
	w.Header().Set("Location", "http://"+r.Host+"/admin/realms/"+f.Realm+"/users/"+u.ID)
	w.WriteHeader(http.StatusCreated)
}

func (f *Fake) user(w http.ResponseWriter, r *http.Request) *User {
	u := f.byID(r.PathValue("id"))
	if u == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "User not found"})
	}
	return u
}

func (f *Fake) userGroups(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	out := []map[string]string{}
	for _, p := range u.Groups {
		out = append(out, map[string]string{"id": groupID(p), "path": p, "name": p[strings.LastIndex(p, "/")+1:]})
	}
	writeJSON(w, http.StatusOK, out)
}

func (f *Fake) joinGroup(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	for _, p := range f.Groups {
		if groupID(p) == r.PathValue("gid") {
			if !slices.Contains(u.Groups, p) {
				u.Groups = append(u.Groups, p)
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Group not found"})
}

func (f *Fake) roleMappings(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	realm := []role{}
	for _, n := range u.RealmRoles {
		realm = append(realm, role{ID: roleID("", n), Name: n})
	}
	clients := map[string]any{}
	for c, names := range u.ClientRoles {
		var rs []role
		for _, n := range names {
			rs = append(rs, role{ID: roleID(c, n), Name: n, ClientRole: true, ContainerID: clientUUID(c)})
		}
		clients[c] = map[string]any{"id": clientUUID(c), "client": c, "mappings": rs}
	}
	out := map[string]any{"realmMappings": realm}
	if len(clients) > 0 {
		out["clientMappings"] = clients
	}
	writeJSON(w, http.StatusOK, out)
}

func (f *Fake) resetPassword(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	var c struct {
		Type      string `json:"type"`
		Value     string `json:"value"`
		Temporary bool   `json:"temporary"`
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.Type != "password" || len(c.Value) < 12 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalidPasswordMinLengthMessage"})
		return
	}
	u.Password, u.Temporary = c.Value, c.Temporary
	w.WriteHeader(http.StatusNoContent)
}

// clientOf is the client id of a path's {cid}, or "" for the realm.
func (f *Fake) clientOf(r *http.Request) (string, bool) {
	cid := r.PathValue("cid")
	if cid == "" {
		return "", true
	}
	for c := range f.ClientRoles {
		if clientUUID(c) == cid {
			return c, true
		}
	}
	return "", false
}

func (f *Fake) has(u *User, client, name string) bool {
	if client == "" {
		return slices.Contains(u.RealmRoles, name)
	}
	return slices.Contains(u.ClientRoles[client], name)
}

func (f *Fake) mappable(client, name string) bool {
	if client == "" {
		return !f.NotMappable[name]
	}
	return !f.NotMappable[client+": "+name]
}

func (f *Fake) available(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	client, ok := f.clientOf(r)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Could not find client"})
		return
	}
	names := f.RealmRoles
	if client != "" {
		names = f.ClientRoles[client]
	}
	out := []role{}
	for _, n := range names {
		if !f.has(u, client, n) && f.mappable(client, n) {
			out = append(out, role{ID: roleID(client, n), Name: n, ClientRole: client != ""})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (f *Fake) grant(w http.ResponseWriter, r *http.Request) {
	u := f.user(w, r)
	if u == nil {
		return
	}
	client, ok := f.clientOf(r)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Could not find client"})
		return
	}
	var roles []role
	if err := json.NewDecoder(r.Body).Decode(&roles); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	for _, ro := range roles {
		if ro.ID != roleID(client, ro.Name) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Role not found"})
			return
		}
		if !f.mappable(client, ro.Name) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "HTTP 403 Forbidden"})
			return
		}
	}
	for _, ro := range roles {
		if client == "" {
			u.RealmRoles = append(u.RealmRoles, ro.Name)
		} else {
			u.ClientRoles[client] = append(u.ClientRoles[client], ro.Name)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (f *Fake) composites(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("name") != "default-roles-"+f.Realm {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Could not find role"})
		return
	}
	writeJSON(w, http.StatusOK, []role{
		{ID: roleID("", "offline_access"), Name: "offline_access"},
		{ID: roleID("", "uma_authorization"), Name: "uma_authorization"},
		{ID: roleID("account", "manage-account"), Name: "manage-account", ClientRole: true, ContainerID: clientUUID("account")},
		{ID: roleID("account", "view-profile"), Name: "view-profile", ClientRole: true, ContainerID: clientUUID("account")},
	})
}

func (f *Fake) groupByPath(w http.ResponseWriter, r *http.Request) {
	p := "/" + r.PathValue("path")
	if !slices.Contains(f.Groups, p) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Group path does not exist"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": groupID(p), "path": p})
}

func (f *Fake) clients(w http.ResponseWriter, r *http.Request) {
	if f.NoClientView {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "HTTP 403 Forbidden"})
		return
	}
	out := []map[string]string{}
	want := r.URL.Query().Get("clientId")
	for c := range f.ClientRoles {
		if want == "" || c == want {
			out = append(out, map[string]string{"id": clientUUID(c), "clientId": c})
		}
	}
	writeJSON(w, http.StatusOK, out)
}
