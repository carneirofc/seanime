//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	loginPath     = "/api/v1/auth/oidc/login"
	protectedPath = "/api/v1/auth/ws-ticket"
	sessionCookie = "__Host-seanime-session"
)

func TestOidcLoginEndToEnd(t *testing.T) {
	t.Parallel()
	env := newEnvironment(t)

	t.Run("anonymous clients get nothing but the login page", env.anonymousGetsOnlyTheLoginPage)
	t.Run("an allowed account signs in and out", env.allowedAccountSignsInAndOut)
	t.Run("another account of the provider is refused", env.otherAccountIsRefused)
	t.Run("a tampered or replayed callback is refused", env.forgedCallbacksAreRefused)
	t.Run("a login for another client is refused", env.otherClientIsRefused)
	t.Run("taking over the username admits nobody", env.usernameTakeoverIsRefused)
	t.Run("an expired session is refused", env.expiredSessionIsRefused)
	t.Run("leaving the allowlist ends the session", env.removedAccountIsRefused)
	t.Run("repeated logins from one address are limited", env.loginAttemptsAreLimited)
}

type browser struct {
	t      *testing.T
	env    *environment
	client *http.Client
}

type page struct {
	status   int
	location string
	url      *url.URL
	body     string
	header   http.Header
}

func (e *environment) newBrowser(t *testing.T) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	e.browsers++
	transport := e.seanime.proxy.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 1, byte(e.browsers))}}).DialContext
	t.Cleanup(transport.CloseIdleConnections)
	return &browser{t: t, env: e, client: &http.Client{
		Transport:     transport,
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (b *browser) send(req *http.Request) page {
	b.t.Helper()
	res, err := b.client.Do(req)
	require.NoError(b.t, err)
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	require.NoError(b.t, err)
	result := page{status: res.StatusCode, url: req.URL, body: string(body), header: res.Header}
	if location, err := res.Location(); err == nil {
		result.location = location.String()
	}
	return result
}

func (b *browser) request(method, target string, headers map[string]string) page {
	b.t.Helper()
	if strings.HasPrefix(target, "/") {
		target = b.env.seanime.proxy.URL + target
	}
	req, err := http.NewRequestWithContext(b.t.Context(), method, target, nil)
	require.NoError(b.t, err)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	return b.send(req)
}

func (b *browser) get(target string) page {
	b.t.Helper()
	return b.request(http.MethodGet, target, map[string]string{"Accept": "text/html"})
}

func (b *browser) followProvider(current page) page {
	b.t.Helper()
	for current.status/100 == 3 && strings.HasPrefix(current.location, b.env.keycloak.proxy.URL) {
		current = b.get(current.location)
	}
	return current
}

var formAction = regexp.MustCompile(`<form[^>]*action="([^"]+)"`)

func (b *browser) submitPassword(login page, a account) page {
	b.t.Helper()
	action := formAction.FindStringSubmatch(login.body)
	require.Len(b.t, action, 2, "the provider shows a login form")
	form := url.Values{"username": {a.username}, "password": {a.password}, "credentialId": {""}}
	req, err := http.NewRequestWithContext(b.t.Context(), http.MethodPost, html.UnescapeString(action[1]), strings.NewReader(form.Encode()))
	require.NoError(b.t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return b.followProvider(b.send(req))
}

func (b *browser) authorizeURL() *url.URL {
	b.t.Helper()
	start := b.get(loginPath)
	require.Equal(b.t, http.StatusFound, start.status)
	authorize, err := url.Parse(start.location)
	require.NoError(b.t, err)
	return authorize
}

func (b *browser) callbackAfter(authorize *url.URL, a account) string {
	b.t.Helper()
	answer := b.submitPassword(b.followProvider(b.get(authorize.String())), a)
	require.Equal(b.t, http.StatusFound, answer.status)
	require.True(b.t, strings.HasPrefix(answer.location, b.env.seanime.proxy.URL+"/api/v1/auth/oidc/callback?"), answer.location)
	return answer.location
}

func (b *browser) signIn(a account) page {
	b.t.Helper()
	return b.get(b.callbackAfter(b.authorizeURL(), a))
}

func (b *browser) signedIn() bool {
	b.t.Helper()
	return b.get(protectedPath).status == http.StatusOK
}

func (b *browser) token() string {
	b.t.Helper()
	origin, err := url.Parse(b.env.seanime.proxy.URL)
	require.NoError(b.t, err)
	for _, cookie := range b.client.Jar.Cookies(origin) {
		if cookie.Name == sessionCookie {
			return cookie.Value
		}
	}
	return ""
}

func (b *browser) requireRefused(answer page) {
	b.t.Helper()
	require.Equal(b.t, http.StatusFound, answer.status)
	require.Contains(b.t, answer.location, "/login?error=")
	require.Empty(b.t, b.token())
	require.False(b.t, b.signedIn())
}

func (e *environment) tokenIsAccepted(t *testing.T, token string) bool {
	t.Helper()
	return e.newBrowser(t).request(http.MethodGet, protectedPath, map[string]string{"Cookie": sessionCookie + "=" + token}).status == http.StatusOK
}

func (e *environment) anonymousGetsOnlyTheLoginPage(t *testing.T) {
	b := e.newBrowser(t)
	for _, target := range []string{"/", "/settings", "/index.html", "/%69ndex.html"} {
		answer := b.get(target)
		require.Equal(t, http.StatusFound, answer.status, target)
		require.Equal(t, e.seanime.proxy.URL+"/login", answer.location, target)
	}

	require.NotContains(t, b.get("/api/../index.html").body, `<div id="root">`)

	login := b.get("/login")
	require.Equal(t, http.StatusOK, login.status)
	require.Contains(t, login.header.Get("Content-Security-Policy"), "default-src 'none'")
	require.Contains(t, login.header.Get("Strict-Transport-Security"), "max-age=")

	bundle := os.DirFS("../../web")
	checked := 0
	require.NoError(t, fs.WalkDir(bundle, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.HasPrefix(name, "shell/") || name == ".gitkeep" {
			return err
		}
		require.Equal(t, http.StatusUnauthorized, b.request(http.MethodGet, "/"+name, nil).status, name)
		checked++
		return nil
	}))
	require.Greater(t, checked, 50)

	for _, target := range []string{protectedPath, "/api/v1/library/collection", "/api/v1/logs/latest", "/assets/x.png", "/manga-downloads/x.png", "/offline-assets/x.png"} {
		require.Equal(t, http.StatusUnauthorized, b.request(http.MethodGet, target, nil).status, target)
	}

	var status struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(b.get("/api/v1/status").body), &status))
	require.Equal(t, "Test provider", status.Data["authProviderName"])
	for _, secret := range []string{"dataDir", "authUser"} {
		require.Empty(t, status.Data[secret], secret)
	}
	for name, value := range status.Data["settings"].(map[string]any) {
		require.Contains(t, []any{nil, float64(0), "0001-01-01T00:00:00Z"}, value, "settings.%s", name)
	}
	require.Equal(t, map[string]any{"isSimulated": true, "viewer": map[string]any{"name": "User"}}, status.Data["user"], "only the placeholder")

	dialer := websocket.Dialer{TLSClientConfig: e.seanime.proxy.Client().Transport.(*http.Transport).TLSClientConfig}
	_, res, err := dialer.Dial("wss"+strings.TrimPrefix(e.seanime.proxy.URL, "https")+"/events", nil)
	require.Error(t, err)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func (e *environment) allowedAccountSignsInAndOut(t *testing.T) {
	b := e.newBrowser(t)
	landing := b.signIn(e.keycloak.allowed)
	require.Equal(t, http.StatusFound, landing.status)
	require.Equal(t, e.seanime.proxy.URL+"/", landing.location)
	require.True(t, b.signedIn())
	require.Contains(t, b.get("/").body, `<div id="root">`)

	token := b.token()
	require.True(t, e.tokenIsAccepted(t, token))

	refused := b.request(http.MethodPost, "/api/v1/auth/oidc/logout", map[string]string{"Origin": "https://attacker.example"})
	require.Equal(t, http.StatusForbidden, refused.status)
	require.True(t, b.signedIn())

	logout := b.request(http.MethodPost, "/api/v1/auth/oidc/logout", map[string]string{"Origin": e.seanime.proxy.URL})
	require.Equal(t, http.StatusOK, logout.status, logout.body)
	require.False(t, b.signedIn())
	require.False(t, e.tokenIsAccepted(t, token), "the old cookie still works after signing out")

	var answer struct {
		Data struct {
			ProviderLogoutURL string `json:"providerLogoutUrl"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(logout.body), &answer))
	require.True(t, strings.HasPrefix(answer.Data.ProviderLogoutURL, e.keycloak.issuer()), answer.Data.ProviderLogoutURL)
	ended := b.followProvider(b.get(answer.Data.ProviderLogoutURL))
	if action := formAction.FindStringSubmatch(ended.body); ended.status == http.StatusOK && len(action) == 2 {
		ended = b.confirmLogout(ended, html.UnescapeString(action[1]))
		require.Contains(t, []int{http.StatusOK, http.StatusFound}, ended.status)
	}
	again := b.followProvider(b.get(b.authorizeURL().String()))
	require.Equal(t, http.StatusOK, again.status)
	require.Contains(t, again.body, `name="password"`, "the provider still has a session after signing out")
}

func (b *browser) confirmLogout(confirmation page, action string) page {
	b.t.Helper()
	target, err := confirmation.url.Parse(action)
	require.NoError(b.t, err)
	form := url.Values{"confirmLogout": {"Logout"}}
	for _, field := range regexp.MustCompile(`<input type="hidden" name="([^"]+)" value="([^"]*)"`).FindAllStringSubmatch(confirmation.body, -1) {
		form.Set(field[1], html.UnescapeString(field[2]))
	}
	req, err := http.NewRequestWithContext(b.t.Context(), http.MethodPost, target.String(), strings.NewReader(form.Encode()))
	require.NoError(b.t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return b.followProvider(b.send(req))
}

func (e *environment) otherAccountIsRefused(t *testing.T) {
	b := e.newBrowser(t)
	answer := b.signIn(e.keycloak.outsider)
	b.requireRefused(answer)
	require.Contains(t, answer.location, "error=not_allowed")
}

func (e *environment) forgedCallbacksAreRefused(t *testing.T) {
	alter := func(target, name, value string) string {
		parsed, err := url.Parse(target)
		require.NoError(t, err)
		query := parsed.Query()
		query.Set(name, value)
		parsed.RawQuery = query.Encode()
		return parsed.String()
	}

	t.Run("state", func(t *testing.T) {
		b := e.newBrowser(t)
		callback := b.callbackAfter(b.authorizeURL(), e.keycloak.allowed)
		b.requireRefused(b.get(alter(callback, "state", randomSecret())))
	})
	t.Run("nonce", func(t *testing.T) {
		b := e.newBrowser(t)
		authorize, err := url.Parse(alter(b.authorizeURL().String(), "nonce", randomSecret()))
		require.NoError(t, err)
		b.requireRefused(b.get(b.callbackAfter(authorize, e.keycloak.allowed)))
	})
	t.Run("another browser", func(t *testing.T) {
		b := e.newBrowser(t)
		victim := e.newBrowser(t)
		victim.requireRefused(victim.get(b.callbackAfter(b.authorizeURL(), e.keycloak.allowed)))
	})
	t.Run("replayed callback", func(t *testing.T) {
		b := e.newBrowser(t)
		callback := b.callbackAfter(b.authorizeURL(), e.keycloak.allowed)
		require.Equal(t, e.seanime.proxy.URL+"/", b.get(callback).location)
		thief := e.newBrowser(t)
		thief.requireRefused(thief.get(callback))
		require.Contains(t, b.get(callback).location, "/login?error=")
	})
	t.Run("replayed code", func(t *testing.T) {
		b := e.newBrowser(t)
		first := b.callbackAfter(b.authorizeURL(), e.keycloak.allowed)
		require.Equal(t, e.seanime.proxy.URL+"/", b.get(first).location)
		used, err := url.Parse(first)
		require.NoError(t, err)

		thief := e.newBrowser(t)
		fresh := thief.callbackAfter(thief.authorizeURL(), e.keycloak.outsider)
		thief.requireRefused(thief.get(alter(fresh, "code", used.Query().Get("code"))))
	})
}

func (e *environment) otherClientIsRefused(t *testing.T) {
	b := e.newBrowser(t)
	authorize := b.authorizeURL()
	query := authorize.Query()
	require.Equal(t, "S256", query.Get("code_challenge_method"))
	query.Set("client_id", e.keycloak.otherClientID)
	authorize.RawQuery = query.Encode()
	b.requireRefused(b.get(b.callbackAfter(authorize, e.keycloak.allowed)))
}

func (e *environment) usernameTakeoverIsRefused(t *testing.T) {
	allowed := e.keycloak.allowed
	e.keycloak.rename(t, allowed, "renamed")
	e.keycloak.rename(t, e.keycloak.outsider, allowed.username)

	impostor := e.newBrowser(t)
	impostor.requireRefused(impostor.signIn(account{username: allowed.username, password: e.keycloak.outsider.password}))

	e.keycloak.allowed.username = "renamed"
	e.keycloak.outsider.username = allowed.username
	owner := e.newBrowser(t)
	owner.signIn(e.keycloak.allowed)
	require.True(t, owner.signedIn(), "a renamed account keeps its access")
}

func (e *environment) expiredSessionIsRefused(t *testing.T) {
	b := e.newBrowser(t)
	b.signIn(e.keycloak.allowed)
	require.True(t, b.signedIn())

	e.seanime.stop()
	databases, err := filepath.Glob(filepath.Join(e.seanime.dataDir, "*.db"))
	require.NoError(t, err)
	require.Len(t, databases, 1)
	database, err := gorm.Open(sqlite.Open(databases[0]), &gorm.Config{})
	require.NoError(t, err)
	update := database.Exec("UPDATE server_sessions SET expires_at = ?", time.Now().Add(-time.Minute))
	require.NoError(t, update.Error)
	require.Positive(t, update.RowsAffected)
	connection, err := database.DB()
	require.NoError(t, err)
	require.NoError(t, connection.Close())

	e.seanime.start(t)
	require.False(t, b.signedIn())
}

func (e *environment) removedAccountIsRefused(t *testing.T) {
	b := e.newBrowser(t)
	b.signIn(e.keycloak.allowed)
	require.True(t, b.signedIn())

	e.seanime.stop()
	removed := *e.keycloak
	removed.allowed.id = "nobody"
	e.seanime.writeConfig(t, &removed)
	e.seanime.start(t)
	require.False(t, b.signedIn())
	again := e.newBrowser(t)
	again.requireRefused(again.signIn(e.keycloak.allowed))

	e.seanime.stop()
	e.seanime.writeConfig(t, e.keycloak)
	e.seanime.start(t)
}

func (e *environment) loginAttemptsAreLimited(t *testing.T) {
	b := e.newBrowser(t)
	limited := false
	for range 100 {
		if b.request(http.MethodGet, loginPath, map[string]string{"X-Forwarded-For": randomAddress()}).status == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	require.True(t, limited)
	require.Equal(t, http.StatusFound, e.newBrowser(t).get(loginPath).status, "other addresses can still sign in")
}

func randomAddress() string { return fmt.Sprintf("203.0.113.%d", rand.IntN(255)) }
