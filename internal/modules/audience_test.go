package modules

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// An app tells a person without a role there so only if the calling app's client has its audience. Otherwise the token is
// refused, and the page asks the person to sign in again for nothing. Every call in compose.yaml therefore needs its
// audience in the realm of a new installation and in the upgrade of an old one.
func TestKeycloakLetsEveryCalledAppAnswer(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var realm struct {
		Clients []struct {
			ClientID string `json:"clientId"`
			Mappers  []struct {
				Mapper string            `json:"protocolMapper"`
				Config map[string]string `json:"config"`
			} `json:"protocolMappers"`
		} `json:"clients"`
	}
	if err := json.Unmarshal([]byte(read("keycloak/jsp-suite-realm.json")), &realm); err != nil {
		t.Fatal(err)
	}
	imported, upgraded := map[string]bool{}, map[string]bool{}
	for _, c := range realm.Clients {
		for _, m := range c.Mappers {
			if m.Mapper == "oidc-audience-mapper" {
				imported[c.ClientID+" "+m.Config["included.client.audience"]] = true
			}
		}
	}
	for _, line := range regexp.MustCompile(`(?m)^app_audiences (.+)$`).FindAllStringSubmatch(read("keycloak/upgrade.sh"), -1) {
		clients := strings.Fields(line[1])
		for _, called := range clients[1:] {
			upgraded[clients[0]+" "+called] = true
		}
	}

	services := map[string]string{}
	compose := regexp.MustCompile(`(?m)^  [a-z][a-z-]*:\n`)
	text := read("compose.yaml")
	starts := compose.FindAllStringIndex(text, -1)
	client := regexp.MustCompile(`OIDC_CLIENT_ID: "?([a-z-]+)`)
	blocks := map[string]string{}
	for i, at := range starts {
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		name, block := strings.Trim(text[at[0]:at[1]], " :\n"), text[at[1]:end]
		if id := client.FindStringSubmatch(block); id != nil {
			services[name], blocks[name] = id[1], block
		}
	}
	calls := 0
	for name, block := range blocks {
		for _, line := range regexp.MustCompile(`(SUITE_\w+_URLS?): (.+)`).FindAllStringSubmatch(block, -1) {
			for _, host := range regexp.MustCompile(`http://([a-z-]+):`).FindAllStringSubmatch(line[2], -1) {
				from, to := services[name], services[host[1]]
				if to == "" || to == from || to == "suite-portal" {
					continue
				}
				calls++
				if !imported[from+" "+to] {
					t.Errorf("%s calls %s (%s), but the realm gives it no audience", from, to, line[1])
				}
				if !upgraded[from+" "+to] {
					t.Errorf("%s calls %s (%s), but upgrade.sh gives it no audience", from, to, line[1])
				}
			}
		}
	}
	if calls < 50 {
		t.Errorf("only %d calls between apps were found in compose.yaml", calls)
	}
}
