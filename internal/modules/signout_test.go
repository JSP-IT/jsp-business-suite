package modules

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Signing out in one place signs out everywhere only if Keycloak knows where to tell each app: in the realm of a new
// installation, in the upgrade of an old one, and at the internal address that compose.yaml gives the app.
func TestKeycloakTellsEveryAppOfASignOut(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var realm struct {
		Clients []struct {
			ClientID   string            `json:"clientId"`
			Attributes map[string]string `json:"attributes"`
		} `json:"clients"`
	}
	if err := json.Unmarshal([]byte(read("keycloak/jsp-suite-realm.json")), &realm); err != nil {
		t.Fatal(err)
	}
	imported := map[string]map[string]string{}
	for _, c := range realm.Clients {
		imported[c.ClientID] = c.Attributes
	}
	upgraded := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^sign_out_url (\S+) (\S+)$`).FindAllStringSubmatch(read("keycloak/upgrade.sh"), -1) {
		upgraded[m[1]] = m[2]
	}
	internal := map[string]string{"suite-portal": "portal:8080"}
	compose := read("compose.yaml")
	for _, m := range All {
		if m.Kind != Server {
			continue
		}
		at := regexp.MustCompile(strings.ToUpper(m.ID) + `_INTERNAL_URL: http://(\S+)`).FindStringSubmatch(compose)
		if at == nil {
			t.Errorf("%s has no internal address in compose.yaml", m.ID)
			continue
		}
		internal[m.Repo] = at[1]
	}
	for client, host := range internal {
		a := imported[client]
		if got, want := a["backchannel.logout.url"], "http://"+host+"/auth/oidc/backchannel-logout"; got != want {
			t.Errorf("%s: the realm tells of a sign-out at %q, not %q", client, got, want)
		}
		if a["backchannel.logout.session.required"] != "true" || a["backchannel.logout.revoke.offline.tokens"] != "false" {
			t.Errorf("%s: the realm's sign-out settings are %v", client, a)
		}
		if upgraded[client] != host {
			t.Errorf("%s: upgrade.sh gives the address %q, not %q", client, upgraded[client], host)
		}
	}
	if len(upgraded) != len(internal) {
		t.Errorf("upgrade.sh has %d addresses for %d clients", len(upgraded), len(internal))
	}
}
