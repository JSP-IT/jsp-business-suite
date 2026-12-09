package transfer_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/JSP-IT/jsp-business-suite/internal/transfer"
	"github.com/JSP-IT/jsp-business-suite/internal/transfer/kctest"
)

func newAdmin(t *testing.T, f *kctest.Fake) *transfer.KeycloakAdmin {
	t.Helper()
	ts := httptest.NewServer(f.Handler())
	t.Cleanup(ts.Close)
	base, realm, ok := transfer.AdminBase(ts.URL + "/realms/jsp-suite")
	if !ok || base != ts.URL+"/admin/realms/jsp-suite" || realm != "jsp-suite" {
		t.Fatalf("admin base %q %q", base, realm)
	}
	return &transfer.KeycloakAdmin{Base: base, Realm: realm, Token: func(context.Context) (string, error) { return "admin-api-token", nil }}
}

func TestAdminBase(t *testing.T) {
	if _, _, ok := transfer.AdminBase("https://auth.example.com/"); ok {
		t.Error("an issuer without a realm")
	}
	if b, r, ok := transfer.AdminBase("https://auth.example.com/kc/realms/jsp-suite"); !ok || b != "https://auth.example.com/kc/admin/realms/jsp-suite" || r != "jsp-suite" {
		t.Errorf("with a path: %q %q", b, r)
	}
}

func TestExportUsers(t *testing.T) {
	f := kctest.New("jsp-suite")
	admin := f.Add(kctest.User{Username: "admin@example.com", Email: "Admin@Example.com", FirstName: "Suite", LastName: "Admin",
		Enabled: true, EmailVerified: true, Attributes: map[string][]string{"locale": {"fi"}, "secret": {"x"}},
		Groups: []string{"/Administrators"}, RealmRoles: []string{"default-roles-jsp-suite", "offline_access"},
		ClientRoles: map[string][]string{"realm-management": {"view-users", "manage-users"}, "account": {"manage-account"}}})
	f.Add(kctest.User{Username: "service-account-x", ServiceAccount: "x", Enabled: true})
	f.Add(kctest.User{Username: "bea@example.com", Email: "bea@example.com", Enabled: false, Groups: []string{"/Staff"},
		RealmRoles: []string{"default-roles-jsp-suite"}})
	users, emails, err := newAdmin(t, f).ExportUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[0].Email != "Admin@Example.com" || users[1].Email != "bea@example.com" {
		t.Fatalf("users %+v", users)
	}
	a := users[0]
	if a.Username != "admin@example.com" || a.FirstName != "Suite" || !a.Enabled || !a.EmailVerified ||
		len(a.Attributes) != 1 || a.Attributes["locale"][0] != "fi" {
		t.Errorf("admin %+v", a)
	}
	// Default roles and their parts are left out; other roles stay.
	if len(a.RealmRoles) != 0 || !slices.Equal(a.ClientRoles["realm-management"], []string{"manage-users", "view-users"}) || a.ClientRoles["account"] != nil {
		t.Errorf("admin roles %v %v", a.RealmRoles, a.ClientRoles)
	}
	if !slices.Equal(a.Groups, []string{"/Administrators"}) || users[1].Enabled || !slices.Equal(users[1].Groups, []string{"/Staff"}) {
		t.Errorf("groups or enabled: %+v", users)
	}
	if emails[admin.ID] != "Admin@Example.com" || len(emails) != 2 {
		t.Errorf("emails %v", emails)
	}

	// A token without the admin API's audience (the person's ordinary token) is refused.
	plain := newAdmin(t, f)
	plain.Token = func(context.Context) (string, error) { return "ordinary-token", nil }
	if _, _, err := plain.ExportUsers(context.Background()); !errors.Is(err, transfer.ErrKeycloakForbidden) {
		t.Errorf("ordinary token: %v", err)
	}
	noToken := errors.New("no token")
	plain.Token = func(context.Context) (string, error) { return "", noToken }
	if _, _, err := plain.ExportUsers(context.Background()); !errors.Is(err, transfer.ErrKeycloakForbidden) || !errors.Is(err, noToken) {
		t.Errorf("no token: %v", err)
	}
	f.Forbidden = true
	if _, _, err := newAdmin(t, f).ExportUsers(context.Background()); !errors.Is(err, transfer.ErrKeycloakForbidden) {
		t.Errorf("forbidden: %v", err)
	}
}

func TestImportUsers(t *testing.T) {
	f := kctest.New("jsp-suite")
	f.Groups = append(f.Groups, "/Team/North")
	f.NotMappable["realm-management: manage-users"] = true
	here := f.Add(kctest.User{Username: "admin@new.example", Email: "maija@example.com", Enabled: true, Password: "own-password",
		Groups: []string{"/Administrators"}})
	f.Add(kctest.User{Username: "pekka", Email: "pekka@other.example", Enabled: true})
	users := []transfer.User{
		// Already here, by email in another case: only the missing group is added.
		{Username: "maija", Email: "MAIJA@example.com", Enabled: true, Groups: []string{"/Administrators", "/Staff"},
			ClientRoles: map[string][]string{"contract-reminder": {"admin"}}},
		// New, with a username taken by someone else: the email is the username.
		{Username: "pekka", Email: "pekka@example.com", FirstName: "Pekka", LastName: "Puu", Enabled: true,
			Attributes: map[string][]string{"locale": {"fi"}}, Groups: []string{"/Staff", "/Team/North", "/Gone"},
			RealmRoles:  []string{"offline_access", "no-such-role"},
			ClientRoles: map[string][]string{"contract-reminder": {"editor"}, "realm-management": {"manage-users", "view-users"}, "gone-app": {"x"}}},
		// New and disabled.
		{Username: "liisa@example.com", Email: "liisa@example.com", Enabled: false},
		{Username: "nobody"},
	}
	res, err := newAdmin(t, f).ImportUsers(context.Background(), users)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 4 {
		t.Fatalf("results %+v", res)
	}
	m := res[0]
	if m.Created || m.Password != "" || m.Subject != here.ID || here.Password != "own-password" ||
		!slices.Equal(here.Groups, []string{"/Administrators", "/Staff"}) || len(here.ClientRoles["contract-reminder"]) != 0 {
		t.Errorf("existing user: %+v %+v", m, here)
	}

	p := res[1]
	created := f.User("pekka@example.com")
	if !p.Created || created == nil || p.Subject != created.ID || p.Username != "pekka@example.com" || created.Username != "pekka@example.com" {
		t.Fatalf("created user: %+v %+v", p, created)
	}
	if created.Password != p.Password || !created.Temporary || len(p.Password) < 16 {
		t.Errorf("temporary password: %q temporary %v", created.Password, created.Temporary)
	}
	if !created.EmailVerified || !created.Enabled || created.FirstName != "Pekka" || created.Attributes["locale"][0] != "fi" {
		t.Errorf("created %+v", created)
	}
	if !slices.Equal(created.Groups, []string{"/Staff", "/Team/North"}) || !slices.Equal(p.MissingGroups, []string{"/Gone"}) {
		t.Errorf("groups %v, missing %v", created.Groups, p.MissingGroups)
	}
	if !slices.Contains(created.RealmRoles, "offline_access") || !slices.Equal(created.ClientRoles["contract-reminder"], []string{"editor"}) ||
		!slices.Equal(created.ClientRoles["realm-management"], []string{"view-users"}) {
		t.Errorf("roles %v %v", created.RealmRoles, created.ClientRoles)
	}
	slices.Sort(p.NotGranted)
	if !slices.Equal(p.NotGranted, []string{"gone-app: x", "no-such-role", "realm-management: manage-users"}) {
		t.Errorf("not granted %v", p.NotGranted)
	}

	if l := f.User("liisa@example.com"); !res[2].Created || l == nil || l.Enabled {
		t.Errorf("disabled user: %+v %+v", res[2], l)
	}
	if res[3].Problem != "no_email" || res[3].Created {
		t.Errorf("user without email: %+v", res[3])
	}

	// Again: everyone is there now, nobody gets a new password.
	n := f.Count()
	res, err = newAdmin(t, f).ImportUsers(context.Background(), users[:3])
	if err != nil || f.Count() != n {
		t.Fatalf("second run: %v, %d users", err, f.Count())
	}
	for _, r := range res {
		if r.Created || r.Password != "" || r.Subject == "" {
			t.Errorf("second run created %+v", r)
		}
	}
	if created.Password != p.Password {
		t.Error("the second run changed a password")
	}

	// Without view-clients, client roles are reported, not fatal.
	f.NoClientView = true
	res, err = newAdmin(t, f).ImportUsers(context.Background(), []transfer.User{{Username: "new@example.com", Email: "new@example.com", Enabled: true,
		ClientRoles: map[string][]string{"suite-portal": {"user"}}}})
	if err != nil || !res[0].Created || !slices.Equal(res[0].NotGranted, []string{"suite-portal: user"}) {
		t.Errorf("no client view: %v %+v", err, res)
	}

	f.Forbidden = true
	if _, err := newAdmin(t, f).ImportUsers(context.Background(), users); !errors.Is(err, transfer.ErrKeycloakForbidden) {
		t.Errorf("forbidden: %v", err)
	}
	for _, r := range f.Requests {
		if strings.Contains(r, p.Password) {
			t.Error("a password in a URL")
		}
	}
}
