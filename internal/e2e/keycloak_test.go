//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	keycloakImage = "quay.io/keycloak/keycloak:26.8.4"
	realmName     = "seanime-e2e"
)

type account struct {
	id, username, password string
}

type keycloak struct {
	proxy         *httptest.Server
	clientID      string
	clientSecret  string
	otherClientID string
	adminPassword string
	allowed       account
	outsider      account
}

func newAccount(username string) account {
	return account{id: uuid.NewString(), username: username, password: randomSecret()}
}

func startKeycloak(t *testing.T, proxy *httptest.Server, backend *proxyBackend, seanimeURL string) *keycloak {
	t.Helper()
	k := &keycloak{
		proxy:         proxy,
		clientID:      "seanime",
		clientSecret:  randomSecret(),
		otherClientID: "other-app",
		adminPassword: randomSecret(),
		allowed:       newAccount("reader"),
		outsider:      newAccount("outsider"),
	}

	importDir := t.TempDir()
	require.NoError(t, os.Chmod(importDir, 0o755))
	realm, err := json.Marshal(k.realm(seanimeURL))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(importDir, "realm.json"), realm, 0o644))

	name := "seanime-e2e-" + strings.ToLower(randomSecret()[:8])
	run := exec.Command("podman", "run", "--rm", "--detach", "--name", name,
		"--publish", "127.0.0.1::8080",
		"--env", "KC_BOOTSTRAP_ADMIN_USERNAME=admin", "--env", "KC_BOOTSTRAP_ADMIN_PASSWORD",
		"--volume", importDir+":/opt/keycloak/data/import:ro",
		keycloakImage, "start-dev", "--import-realm", "--hostname="+proxy.URL, "--proxy-headers=xforwarded")
	run.Env = append(os.Environ(), "KC_BOOTSTRAP_ADMIN_PASSWORD="+k.adminPassword)
	output, err := run.CombinedOutput()
	require.NoError(t, err, string(output))
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := exec.Command("podman", "logs", "--tail", "40", name).CombinedOutput()
			t.Logf("identity provider log:\n%s", logs)
		}
		_ = exec.Command("podman", "rm", "--force", name).Run()
	})

	address, err := exec.Command("podman", "port", name, "8080/tcp").Output()
	require.NoError(t, err)
	backend.set("http://" + strings.TrimSpace(string(address)))
	waitUntilOK(t, proxy.Client(), k.issuer()+"/.well-known/openid-configuration", 2*time.Minute)
	return k
}

func (k *keycloak) issuer() string { return k.proxy.URL + "/realms/" + realmName }

func (k *keycloak) realm(seanimeURL string) map[string]any {
	user := func(a account) map[string]any {
		return map[string]any{
			"id": a.id, "username": a.username, "enabled": true, "email": a.username + "@example.com", "emailVerified": true,
			"firstName": "Test", "lastName": "Account",
			"credentials": []any{map[string]any{"type": "password", "value": a.password, "temporary": false}},
		}
	}
	client := func(id string) map[string]any {
		return map[string]any{
			"clientId": id, "enabled": true, "protocol": "openid-connect", "publicClient": false, "secret": k.clientSecret,
			"fullScopeAllowed": false, "standardFlowEnabled": true, "implicitFlowEnabled": false, "directAccessGrantsEnabled": false,
			"redirectUris": []string{seanimeURL + "/api/v1/auth/oidc/callback"},
			"attributes": map[string]any{
				"pkce.code.challenge.method": "S256",
				"post.logout.redirect.uris":  seanimeURL + "/login",
			},
		}
	}
	return map[string]any{
		"realm": realmName, "enabled": true, "editUsernameAllowed": true, "sslRequired": "none",
		"clients": []any{client(k.clientID), client(k.otherClientID)},
		"users":   []any{user(k.allowed), user(k.outsider)},
	}
}

func (k *keycloak) rename(t *testing.T, a account, username string) {
	t.Helper()
	form := url.Values{"grant_type": {"password"}, "client_id": {"admin-cli"}, "username": {"admin"}, "password": {k.adminPassword}}
	res, err := k.proxy.Client().PostForm(k.proxy.URL+"/realms/master/protocol/openid-connect/token", form)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var token struct {
		AccessToken string `json:"access_token"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&token))

	body, err := json.Marshal(map[string]any{
		"username": username, "email": username + "@example.com", "emailVerified": true, "firstName": "Test", "lastName": "Account",
	})
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, fmt.Sprintf("%s/admin/realms/%s/users/%s", k.proxy.URL, realmName, a.id), bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	update, err := k.proxy.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = update.Body.Close() }()
	message, _ := io.ReadAll(update.Body)
	require.Equal(t, http.StatusNoContent, update.StatusCode, string(message))
}
