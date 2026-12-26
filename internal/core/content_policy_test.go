package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestDocumentPolicies(t *testing.T) {
	shellFS := fstest.MapFS{
		"index.html":         {Data: []byte("login")},
		"webview-frame.html": {Data: []byte("frame")},
	}
	app := newGateTestApp(t, true)
	e := echo.New()
	e.Use(securityHeadersMiddleware(app), webBundleGateMiddleware(app, shellFS))

	for target, want := range map[string]struct {
		status               int
		policy, frameOptions string
	}{
		"/login":                     {http.StatusOK, loginContentPolicy, "DENY"},
		"/shell/index.html":          {http.StatusOK, loginContentPolicy, "DENY"},
		"/shell/webview-frame.html":  {http.StatusOK, webviewFrameContentPolicy, "SAMEORIGIN"},
		"/shell//webview-frame.html": {http.StatusOK, webviewFrameContentPolicy, "SAMEORIGIN"},
		"/settings":                  {http.StatusUnauthorized, appContentPolicy, "DENY"},
	} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		require.Equal(t, want.status, rec.Code, target)
		require.Equal(t, want.policy, rec.Header().Get("Content-Security-Policy"), target)
		require.Equal(t, want.frameOptions, rec.Header().Get("X-Frame-Options"), target)
	}
}

func TestScriptPoliciesNeverAllowInlineScript(t *testing.T) {
	for _, policy := range []string{appContentPolicy, loginContentPolicy, fallbackLoginContentPolicy} {
		for directive := range strings.SplitSeq(policy, ";") {
			directive = strings.TrimSpace(directive)
			if strings.HasPrefix(directive, "script-src ") || strings.HasPrefix(directive, "default-src ") {
				require.NotContains(t, directive, "'unsafe-inline'")
				require.NotContains(t, directive, "'unsafe-eval'")
			}
		}
	}
	require.Contains(t, webviewFrameContentPolicy, "sandbox ")
	require.NotContains(t, webviewFrameContentPolicy, "allow-same-origin")
}

func TestFallbackLoginPolicyMatchesItsInlineSources(t *testing.T) {
	for _, tag := range []string{"style", "script"} {
		inline := regexp.MustCompile(`(?s)<` + tag + `>(.*?)</` + tag + `>`).FindStringSubmatch(fallbackLoginShellHTML)
		require.Len(t, inline, 2)
		require.Contains(t, fallbackLoginContentPolicy, inlineSourceHash(inline[1]))
	}
}

func TestDecoupledCaddyfileSendsTheSamePolicies(t *testing.T) {
	caddyfile, err := os.ReadFile("../../deploy/docker/Caddyfile.decoupled")
	require.NoError(t, err)
	for _, policy := range []string{appContentPolicy, loginContentPolicy, webviewFrameContentPolicy} {
		require.Contains(t, string(caddyfile), policy)
	}
}
