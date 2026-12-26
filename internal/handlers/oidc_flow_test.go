package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"seanime/internal/core"
	"seanime/internal/database/db"
	"seanime/internal/database/models"
	"seanime/internal/events"
	"seanime/internal/security"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

const (
	allowedSubject = "11111111-1111-4111-8111-111111111111"
	otherSubject   = "22222222-2222-4222-8222-222222222222"
	sessionProbe   = "/api/v1/auth/ws-ticket"
)

type oidcTestServer struct {
	t        *testing.T
	app      *core.App
	provider *fakeOidcProvider
	server   *httptest.Server
}

func newOidcTestServer(t *testing.T, configure ...func(cfg *core.Config)) *oidcTestServer {
	t.Helper()
	provider := newFakeOidcProvider(t)
	provider.signInAs(map[string]any{"sub": allowedSubject, "preferred_username": "alice"})

	logger := zerolog.Nop()
	database, err := db.NewDatabase(t.TempDir(), "oidc_flow_test", &logger)
	require.NoError(t, err)

	server := httptest.NewUnstartedServer(nil)
	cfg := &core.Config{}
	cfg.Web.AssetDir = t.TempDir()
	cfg.Offline.AssetDir = t.TempDir()
	cfg.Server.ExternalURL = "https://" + server.Listener.Addr().String()
	cfg.Server.TrustedProxies = []string{"127.0.0.1"}
	cfg.Server.Oidc.IssuerURL = provider.server.URL
	cfg.Server.Oidc.ClientID = fakeProviderClientID
	cfg.Server.Oidc.ClientSecret = fakeProviderClientSecret
	cfg.Server.Oidc.Scopes = []string{"openid", "profile", "email"}
	cfg.Server.Oidc.UsernameClaim = "preferred_username"
	cfg.Server.Oidc.AllowedSubjects = []string{allowedSubject}
	cfg.Server.Oidc.SessionTTLDays = 7
	cfg.Server.Oidc.SessionMaxDays = 30
	for _, change := range configure {
		change(cfg)
	}

	app := &core.App{
		Config:           cfg,
		Logger:           &logger,
		Database:         database,
		Settings:         &models.Settings{},
		FeatureManager:   core.NewFeatureManager(&logger, core.SeanimeFlags{}),
		WSEventManager:   events.NewWSEventManager(&logger),
		MediaTokenSecret: "media-token-secret",
	}

	previousSecurity := security.GlobalSecurityContext.Get()
	security.SetSecureMode(security.SecureModeStrict)
	security.SetCapabilities(nil, true)
	security.SetRequestBoundaryConfig(cfg.Server.TrustedProxies, cfg.Server.ExternalURL)
	resetAuthState()
	t.Cleanup(func() {
		security.GlobalSecurityContext.Set(previousSecurity)
		resetAuthState()
	})

	e := core.NewEchoApp(app, nil)
	InitRoutes(app, e)
	server.Config.Handler = e
	server.StartTLS()
	t.Cleanup(server.Close)

	return &oidcTestServer{t: t, app: app, provider: provider, server: server}
}

func resetAuthState() {
	oidcRt.provider = nil
	oidcRt.retryAfter = time.Time{}
	for _, limits := range []*rateLimitStore{authFailureRateLimits, websocketUpgradeRateLimits, controlPlaneMutationLimits, oauthFlowRateLimits} {
		limits.mu.Lock()
		clear(limits.windows)
		limits.mu.Unlock()
	}
}

type testBrowser struct {
	s      *oidcTestServer
	client *http.Client
}

func (s *oidcTestServer) newBrowser() *testBrowser {
	s.t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(s.t, err)
	return &testBrowser{s: s, client: &http.Client{
		Transport: s.server.Client().Transport,
		Jar:       jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

func (b *testBrowser) do(method, target string, headers map[string]string) *http.Response {
	b.s.t.Helper()
	if strings.HasPrefix(target, "/") {
		target = b.s.server.URL + target
	}
	req, err := http.NewRequest(method, target, nil)
	require.NoError(b.s.t, err)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res, err := b.client.Do(req)
	require.NoError(b.s.t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(b.s.t, err)
	require.NoError(b.s.t, res.Body.Close())
	res.Body = io.NopCloser(strings.NewReader(string(body)))
	return res
}

func (b *testBrowser) get(target string) *http.Response {
	b.s.t.Helper()
	return b.do(http.MethodGet, target, nil)
}

func (b *testBrowser) follow(res *http.Response) *http.Response {
	b.s.t.Helper()
	location, err := res.Location()
	require.NoError(b.s.t, err)
	return b.get(location.String())
}

func (b *testBrowser) startLogin(target string) (callback *url.URL) {
	b.s.t.Helper()
	res := b.get(target)
	require.Equal(b.s.t, http.StatusFound, res.StatusCode)
	res = b.follow(res)
	require.Equal(b.s.t, http.StatusFound, res.StatusCode)
	callback, err := res.Location()
	require.NoError(b.s.t, err)
	return callback
}

func (b *testBrowser) signIn() (location string) {
	b.s.t.Helper()
	res := b.get(b.startLogin("/api/v1/auth/oidc/login").String())
	require.Equal(b.s.t, http.StatusFound, res.StatusCode)
	return res.Header.Get("Location")
}

func (b *testBrowser) signedIn() bool {
	b.s.t.Helper()
	return b.get(sessionProbe).StatusCode == http.StatusOK
}

func (b *testBrowser) sessionToken() string {
	b.s.t.Helper()
	origin, err := url.Parse(b.s.server.URL)
	require.NoError(b.s.t, err)
	for _, cookie := range b.client.Jar.Cookies(origin) {
		if cookie.Name == b.s.app.SessionCookieName() {
			return cookie.Value
		}
	}
	return ""
}

func (s *oidcTestServer) signedInWithToken(token string) bool {
	s.t.Helper()
	res := s.newBrowser().do(http.MethodGet, sessionProbe, map[string]string{"Cookie": s.app.SessionCookieName() + "=" + token})
	return res.StatusCode == http.StatusOK
}

func (b *testBrowser) openEvents() (*websocket.Conn, error) {
	b.s.t.Helper()
	dialer := websocket.Dialer{TLSClientConfig: b.s.server.Client().Transport.(*http.Transport).TLSClientConfig}
	header := http.Header{
		"Cookie": {b.s.app.SessionCookieName() + "=" + b.sessionToken()},
		"Origin": {b.s.app.Config.Server.ExternalURL},
	}
	conn, _, err := dialer.Dial("wss"+strings.TrimPrefix(b.s.server.URL, "https")+"/events", header)
	return conn, err
}

func TestOidcAllowedAccountSignsIn(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	require.False(t, browser.signedIn())
	require.Equal(t, "/", browser.signIn())
	require.True(t, browser.signedIn())
}

func TestOidcRefusesAccountOutsideAllowlist(t *testing.T) {
	s := newOidcTestServer(t)
	s.provider.signInAs(map[string]any{"sub": otherSubject, "preferred_username": "mallory"})
	browser := s.newBrowser()
	require.Equal(t, "/login?error=not_allowed", browser.signIn())
	require.False(t, browser.signedIn())
}

func TestOidcRefusesForgedOrReplayedCallbacks(t *testing.T) {
	t.Run("state", func(t *testing.T) {
		browser := newOidcTestServer(t).newBrowser()
		callback := browser.startLogin("/api/v1/auth/oidc/login")
		query := callback.Query()
		query.Set("state", "forged")
		callback.RawQuery = query.Encode()
		require.Equal(t, "/login?error=oidc_failed", browser.get(callback.String()).Header.Get("Location"))
		require.False(t, browser.signedIn())
	})
	t.Run("another browser", func(t *testing.T) {
		s := newOidcTestServer(t)
		callback := s.newBrowser().startLogin("/api/v1/auth/oidc/login")
		victim := s.newBrowser()
		require.Equal(t, "/login?error=oidc_failed", victim.get(callback.String()).Header.Get("Location"))
		require.False(t, victim.signedIn())
	})
	t.Run("replay", func(t *testing.T) {
		browser := newOidcTestServer(t).newBrowser()
		callback := browser.startLogin("/api/v1/auth/oidc/login")
		require.Equal(t, "/", browser.get(callback.String()).Header.Get("Location"))
		require.Equal(t, "/login?error=oidc_failed", browser.get(callback.String()).Header.Get("Location"))
	})

	claims := map[string]map[string]any{
		"nonce":            {"nonce": "forged"},
		"audience":         {"aud": "another-client"},
		"issuer":           {"iss": "https://another-issuer.example.com"},
		"expired":          {"exp": time.Now().Add(-time.Hour).Unix()},
		"many audiences":   {"aud": []string{fakeProviderClientID, "another-client"}},
		"authorized party": {"aud": []string{fakeProviderClientID, "another-client"}, "azp": "another-client"},
	}
	for name, override := range claims {
		t.Run(name, func(t *testing.T) {
			s := newOidcTestServer(t)
			s.provider.overrideClaims(override)
			browser := s.newBrowser()
			require.Equal(t, "/login?error=oidc_failed", browser.signIn())
			require.False(t, browser.signedIn())
		})
	}
	for _, alg := range []string{"none", "HS256"} {
		t.Run("algorithm "+alg, func(t *testing.T) {
			s := newOidcTestServer(t)
			s.provider.configure(func(p *fakeOidcProvider) { p.signingAlg = alg })
			browser := s.newBrowser()
			require.Equal(t, "/login?error=oidc_failed", browser.signIn())
			require.False(t, browser.signedIn())
		})
	}
}

func TestOidcNamesNeverAdmitAnAccount(t *testing.T) {
	for name, claims := range map[string]map[string]any{
		"username taken over":     {"sub": otherSubject, "preferred_username": "alice"},
		"username equals subject": {"sub": otherSubject, "preferred_username": allowedSubject},
		"unverified email":        {"sub": otherSubject, "email": "alice@example.com", "email_verified": false},
		"verified email":          {"sub": otherSubject, "email": "alice@example.com", "email_verified": true},
		"no subject":              {"preferred_username": "alice"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newOidcTestServer(t, func(cfg *core.Config) {
				cfg.Server.Oidc.AllowedUsernames = []string{"alice", "alice@example.com"}
			})
			s.provider.signInAs(claims)
			browser := s.newBrowser()
			require.Equal(t, "/login?error=not_allowed", browser.signIn())
			require.False(t, browser.signedIn())
		})
	}
}

func TestOidcSessionEndsWhenIssuerChanges(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	s.app.Config.Server.Oidc.IssuerURL = "https://another-issuer.example.com"
	require.False(t, browser.signedIn())
}

func TestOidcSessionEndsWhenAccountLeavesAllowlist(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	require.True(t, browser.signedIn())
	s.app.Config.Server.Oidc.AllowedSubjects = []string{otherSubject}
	require.False(t, browser.signedIn())
}

func TestOidcSignInReplacesPreviousSession(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	first := browser.sessionToken()
	browser.signIn()
	require.NotEqual(t, first, browser.sessionToken())
	require.True(t, browser.signedIn())
	require.False(t, s.signedInWithToken(first))
}

func TestOidcIgnoresSessionCookieChosenByAttacker(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	origin, err := url.Parse(s.server.URL)
	require.NoError(t, err)
	browser.client.Jar.SetCookies(origin, []*http.Cookie{{Name: s.app.SessionCookieName(), Value: strings.Repeat("a", 64), Path: "/", Secure: true}})
	browser.signIn()
	require.NotEqual(t, strings.Repeat("a", 64), browser.sessionToken())
	require.False(t, s.signedInWithToken(strings.Repeat("a", 64)))
}

func TestOidcLogoutEndsSessionAndEventStream(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	token := browser.sessionToken()

	conn, err := browser.openEvents()
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()

	res := browser.do(http.MethodPost, "/api/v1/auth/oidc/logout", map[string]string{"Sec-Fetch-Site": "same-origin"})
	require.Equal(t, http.StatusOK, res.StatusCode)
	var body struct{ Data OidcLogoutResult }
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
	providerLogout, err := url.Parse(body.Data.ProviderLogoutURL)
	require.NoError(t, err)
	require.Equal(t, s.provider.server.URL+"/logout", "http://"+providerLogout.Host+providerLogout.Path)
	require.Equal(t, fakeProviderClientID, providerLogout.Query().Get("client_id"))
	require.Equal(t, s.app.Config.Server.ExternalURL+"/login", providerLogout.Query().Get("post_logout_redirect_uri"))
	require.False(t, browser.signedIn())
	require.False(t, s.signedInWithToken(token))

	require.NoError(t, conn.SetReadDeadline(time.Now().Add(3*time.Second)))
	for {
		if _, _, err = conn.ReadMessage(); err != nil {
			break
		}
	}
	require.True(t, websocket.IsCloseError(err, websocket.ClosePolicyViolation), "the event stream must be closed by the server, got %v", err)
}

func TestOidcSessionExpiry(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	session, err := s.app.Database.GetValidServerSessionByID(1)
	require.NoError(t, err)
	require.NoError(t, s.app.Database.TouchServerSession(session.ID, time.Now(), time.Now().Add(-time.Second)))
	require.False(t, browser.signedIn())
}

func TestOidcLoginWhileProviderIsDown(t *testing.T) {
	s := newOidcTestServer(t)
	signedIn := s.newBrowser()
	signedIn.signIn()

	resetAuthState()
	s.provider.configure(func(p *fakeOidcProvider) { p.unavailable = true })
	require.Equal(t, http.StatusServiceUnavailable, s.newBrowser().get("/api/v1/auth/oidc/login").StatusCode)
	require.True(t, signedIn.signedIn())

	s.provider.configure(func(p *fakeOidcProvider) { p.unavailable = false })
	resetAuthState()
	require.Equal(t, "/", s.newBrowser().signIn())
}

func TestOidcLoginRateLimitCoversWholeIPv6Block(t *testing.T) {
	s := newOidcTestServer(t)
	statuses := make([]int, 0, maxOauthFlowsPerWindow+1)
	for i := range maxOauthFlowsPerWindow + 1 {
		res := s.newBrowser().do(http.MethodGet, "/api/v1/auth/oidc/login", map[string]string{
			"X-Forwarded-For": "2001:db8:1:1::" + string(rune('a'+i%6)) + string(rune('0'+i%10)),
		})
		statuses = append(statuses, res.StatusCode)
	}
	require.Equal(t, http.StatusTooManyRequests, slices.Max(statuses))
}

func TestOidcRedirectStaysOnOrigin(t *testing.T) {
	s := newOidcTestServer(t)
	for target, want := range map[string]string{
		"/entry?id=1":                "/entry?id=1",
		"//evil.example":             "/",
		"https://evil.example":       "/",
		"/\\evil.example":            "/",
		"/\t/evil.example":           "/",
		"/api/v1/auth/oidc/callback": "/",
	} {
		resetAuthState()
		browser := s.newBrowser()
		callback := browser.startLogin("/api/v1/auth/oidc/login?redirect=" + url.QueryEscape(target))
		require.Equal(t, want, browser.get(callback.String()).Header.Get("Location"), target)
	}
}
