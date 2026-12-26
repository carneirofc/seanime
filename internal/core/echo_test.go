package core

import (
	"embed"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

func TestEmbeddedWebDist(t *testing.T) {
	// fs.Sub accepts any well-formed name, so an empty FS has to be told apart by
	// probing for the entry document; otherwise an API-only build would mount a
	// static handler with nothing behind it.
	cases := []struct {
		name  string
		fsys  fstest.MapFS
		serve bool
	}{
		{"empty", fstest.MapFS{}, false},
		{"web dir without index", fstest.MapFS{"web/.gitkeep": {}}, false},
		{"built UI", fstest.MapFS{"web/index.html": {Data: []byte("<html>")}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, serve := embeddedWebDist(tc.fsys); serve != tc.serve {
				t.Fatalf("serve = %v, want %v", serve, tc.serve)
			}
		})
	}

	if _, serve := embeddedWebDist(nil); serve {
		t.Fatal("a nil FS was treated as a servable UI")
	}
}

func newGateTestApp(t *testing.T, oidc bool) *App {
	t.Helper()
	logger := zerolog.Nop()
	cfg := &Config{}
	cfg.Web.AssetDir = t.TempDir()
	cfg.Offline.AssetDir = t.TempDir()
	if oidc {
		cfg.Server.Oidc.IssuerURL = "https://idp.example.com"
		cfg.Server.Oidc.ClientID = "seanime"
		cfg.Server.Oidc.ClientSecret = "secret"
	}
	return &App{Config: cfg, Logger: &logger}
}

func TestWebSessionGate(t *testing.T) {
	cases := []struct {
		name     string
		oidc     bool
		header   map[string]string
		status   int
		location string
	}{
		// Password mode never gated the bundle; the API enforces auth
		{"no oidc", false, nil, http.StatusNoContent, ""},
		{"oidc page load without session", true, map[string]string{"Sec-Fetch-Dest": "document"}, http.StatusFound, "/login"},
		{"oidc html accept without session", true, map[string]string{"Accept": "text/html,*/*"}, http.StatusFound, "/login"},
		{"oidc asset without session", true, map[string]string{"Sec-Fetch-Dest": "script"}, http.StatusUnauthorized, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := newGateTestApp(t, tc.oidc)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session-check", nil)
			for k, v := range tc.header {
				req.Header.Set(k, v)
			}

			status, location := app.WebSessionGate(req)
			if status != tc.status || location != tc.location {
				t.Fatalf("got (%d, %q), want (%d, %q)", status, location, tc.status, tc.location)
			}
		})
	}
}

func TestNewEchoAppAPIOnly(t *testing.T) {
	var empty embed.FS

	t.Run("no SPA fallback", func(t *testing.T) {
		e := NewEchoApp(newGateTestApp(t, false), &empty)

		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET / = %d, want 404 (the front web server owns UI routes)", rec.Code)
		}
		if rec.Header().Get("Cross-Origin-Embedder-Policy") != "" {
			t.Fatal("COEP was set on a UI route Go does not serve")
		}
	})

	t.Run("oidc login shell still served", func(t *testing.T) {
		e := NewEchoApp(newGateTestApp(t, true), &empty)

		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login", nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/api/v1/auth/oidc/login") {
			t.Fatalf("GET /login = %d, want the fallback login shell", rec.Code)
		}
	})
}

// A proxied or uploaded file can claim to be HTML, so opening its URL must not run script
// on the origin that holds the session.
func TestUntrustedContentCannotRunScript(t *testing.T) {
	for _, oidc := range []bool{false, true} {
		app := newGateTestApp(t, oidc)
		e := NewEchoApp(app, nil)
		e.GET("/api/v1/image-proxy", func(c echo.Context) error {
			return c.HTML(http.StatusOK, "<script>alert(1)</script>")
		})

		for _, target := range []string{"/api/v1/image-proxy", "/assets/x.svg", "/offline-assets/x.html"} {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

			csp := rec.Header().Get("Content-Security-Policy")
			if !strings.HasPrefix(csp, "default-src 'none'") || strings.Contains(csp, "script-src") {
				t.Fatalf("oidc=%v %s: script is not blocked by %q", oidc, target, csp)
			}
			if oidc && !strings.Contains(csp, "frame-ancestors 'none'") {
				t.Fatalf("%s: the framing policy was lost: %q", target, csp)
			}
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Fatalf("%s: X-Content-Type-Options = %q", target, got)
			}
		}
	}
}

func TestGatedBundleIgnoresPathSpelling(t *testing.T) {
	const marker = "app bundle"
	distFS := fstest.MapFS{
		"index.html":         {Data: []byte(marker)},
		"static/js/index.js": {Data: []byte(marker)},
	}
	e := echo.New()
	e.Use(webBundleGateMiddleware(newGateTestApp(t, true), nil), webBundleFilesMiddleware(distFS))

	for _, target := range []string{
		"/", "/index.html", "/static/js/index.js", "//index.html", "/shell/../index.html",
		"/api/../index.html", "/%61pi", "/%61pi/x", "/%61pi/../static/js/index.js", "/%65vents/../index.html",
	} {
		req := httptest.NewRequest(http.MethodGet, "http://seanime.example"+target, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if strings.Contains(rec.Body.String(), marker) {
			t.Errorf("GET %s served the app bundle without a session", target)
		}
	}
}
