package handlers

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"seanime/internal/core"
	"seanime/internal/database/models"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

var publicRoutes = map[string]int{
	"GET /api/v1/status":             http.StatusOK,
	"GET /api/v1/auth/oidc/login":    http.StatusFound,
	"GET /api/v1/auth/oidc/callback": http.StatusFound,
}

var routeParam = regexp.MustCompile(`:[a-zA-Z]+|\*`)

func (s *oidcTestServer) routes() []*echo.Route {
	routes := s.server.Config.Handler.(*echo.Echo).Routes()
	slices.SortFunc(routes, func(a, b *echo.Route) int { return strings.Compare(a.Path+a.Method, b.Path+b.Method) })
	return routes
}

func (s *oidcTestServer) request(method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader("{}"))
	req.Host = strings.TrimPrefix(s.server.URL, "https://")
	req.RemoteAddr = "127.0.0.1:40000"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	s.server.Config.Handler.ServeHTTP(rec, req)
	return rec
}

func TestEveryRouteNeedsASession(t *testing.T) {
	s := newOidcTestServer(t, func(cfg *core.Config) { cfg.Experimental.MCP = true })
	seen := map[string]bool{}
	for _, route := range s.routes() {
		if !strings.HasPrefix(route.Path, "/") || route.Method == echo.RouteNotFound {
			continue
		}
		name := route.Method + " " + route.Path
		seen[name] = true
		resetAuthState()
		rec := s.request(route.Method, routeParam.ReplaceAllString(route.Path, "1"), nil)
		if route.Method == http.MethodOptions {
			require.Equal(t, http.StatusNoContent, rec.Code, "%s is not answered as a CORS preflight", name)
			require.Empty(t, rec.Body.String(), name)
			continue
		}
		if status, public := publicRoutes[name]; public {
			require.Equal(t, status, rec.Code, name)
			continue
		}
		require.Contains(t, []int{http.StatusUnauthorized, http.StatusForbidden}, rec.Code, "%s answered without a session: %s", name, rec.Body)
	}
	for name := range publicRoutes {
		require.True(t, seen[name], "%s is on the public list but is not a route", name)
	}
	require.Greater(t, len(seen), 300)
}

var routesNeedingCapabilities = []string{
	"DELETE /api/v1/logs",
	"GET /api/v1/log/seanime.log",
	"GET /api/v1/logs/filenames",
	"GET /api/v1/logs/latest",
	"GET /api/v1/memory/cpu",
	"GET /api/v1/memory/goroutine",
	"GET /api/v1/memory/profile",
	"POST /api/v1/directory-selector",
	"POST /api/v1/extensions/external/install",
	"POST /api/v1/extensions/external/edit-payload",
	"POST /api/v1/extensions/external/reload",
	"POST /api/v1/extensions/external/uninstall",
	"POST /api/v1/extensions/playground/run",
	"GET /api/v1/extensions/user-config/some-extension",
	"POST /api/v1/extensions/user-config",
	"POST /api/v1/file-selector",
	"POST /api/v1/install-update",
	"GET /api/v1/library/disk-usage",
	"POST /api/v1/library/scan",
	"POST /api/v1/open-in-explorer",
	"GET /api/v1/report/issue/download",
	"POST /api/v1/report/issue",
}

func TestSessionWithoutCapabilitiesCannotReachTheHost(t *testing.T) {
	s := newOidcTestServer(t)
	browser := s.newBrowser()
	browser.signIn()
	cookie := map[string]string{"Cookie": s.app.SessionCookieName() + "=" + browser.sessionToken()}
	for _, name := range routesNeedingCapabilities {
		method, target, _ := strings.Cut(name, " ")
		t.Run(name, func(t *testing.T) {
			resetAuthState()
			rec := s.request(method, target, cookie)
			require.Equal(t, http.StatusForbidden, rec.Code, rec.Body)
		})
	}
}

func TestNakamaStreamCannotReachPrivateHosts(t *testing.T) {
	var contacts atomic.Int32
	internalService := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		contacts.Add(1)
		_, _ = w.Write([]byte("internal secret"))
	}))
	t.Cleanup(internalService.Close)

	s := newOidcTestServer(t)
	s.app.Settings.Nakama = &models.NakamaSettings{RemoteServerURL: internalService.URL + "/admin#", RemoteServerPassword: "nakama-password"}
	browser := s.newBrowser()
	browser.signIn()
	for _, query := range []string{"type=file&path=x", "type=torrent", "type=debrid"} {
		res := browser.do(http.MethodGet, "/api/v1/nakama/stream?"+query, nil)
		require.GreaterOrEqual(t, res.StatusCode, 400, query)
	}
	require.Zero(t, contacts.Load())
}
