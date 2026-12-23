package core

import (
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewEchoApp(app *App, webFS *embed.FS) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Debug = false
	e.JSONSerializer = &CustomJSONSerializer{}
	e.StdLogger = log.Default()

	// A nil *embed.FS must not reach fs.FS as a non-nil interface holding a nil pointer
	var webSrc fs.FS
	if webFS != nil {
		webSrc = webFS
	}
	distFS, serveWeb := embeddedWebDist(webSrc)
	if !serveWeb {
		app.Logger.Info().Msg("app: No embedded web UI, running in API-only mode")
	}

	if app.Config.Server.Tls.Enabled {
		app.Logger.Debug().Msg("app: TLS is enabled, adding security middleware")
		e.Use(middleware.Secure())
	}

	if app.Config.IsOidcMode() {
		app.Logger.Debug().Msg("app: OIDC mode, adding security headers middleware")
		e.Use(securityHeadersMiddleware(app))
	}

	e.Use(untrustedContentPolicyMiddleware)

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// With cookie-credential auth, manga downloads must not be shared cross-origin
			if !app.Config.IsOidcMode() && strings.HasPrefix(c.Request().URL.Path, "/manga-downloads/") {
				headers := c.Response().Header()
				headers.Set("Access-Control-Allow-Origin", "*")
				headers.Set("Cross-Origin-Resource-Policy", "cross-origin")
			}

			return next(c)
		}
	})

	if app.Config.IsOidcMode() {
		var shellFS fs.FS
		if serveWeb {
			if sub, subErr := fs.Sub(distFS, "shell"); subErr == nil {
				shellFS = sub
			}
		}
		e.Use(webBundleGateMiddleware(app, shellFS))
	}

	// UI documents need cross-origin isolation for SharedArrayBuffer (jassub). Without an
	// embedded UI, the web server that serves the bundle sets these headers instead.
	if serveWeb {
		e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				cUrl := c.Request().URL.RequestURI()

				if strings.HasPrefix(cUrl, "/api") ||
					strings.HasPrefix(cUrl, "/events") ||
					strings.HasPrefix(cUrl, "/assets") ||
					strings.HasPrefix(cUrl, "/manga-downloads") ||
					strings.HasPrefix(cUrl, "/offline-assets") {
					return next(c)
				}

				c.Response().Header().Set("Cross-Origin-Opener-Policy", "same-origin")
				c.Response().Header().Set("Cross-Origin-Embedder-Policy", "credentialless")

				return next(c)
			}
		})
	}

	if serveWeb {
		e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
			Filesystem: http.FS(distFS),
			HTML5:      true,
			Skipper: func(c echo.Context) bool {
				cUrl := c.Request().URL
				if strings.HasPrefix(cUrl.RequestURI(), "/api") ||
					strings.HasPrefix(cUrl.RequestURI(), "/events") ||
					strings.HasPrefix(cUrl.RequestURI(), "/assets") ||
					strings.HasPrefix(cUrl.RequestURI(), "/manga-downloads") ||
					strings.HasPrefix(cUrl.RequestURI(), "/offline-assets") {
					return true
				}
				return false
			},
		}))
		app.Logger.Info().Msgf("app: Serving embedded web interface")
	}

	// Serve web assets
	app.Logger.Info().Msgf("app: Web assets path: %s", app.Config.Web.AssetDir)
	e.Static("/assets", app.Config.Web.AssetDir)

	// Serve manga downloads (streams pages out of CBZ archives)
	if app.Config.Manga.DownloadDir != "" {
		app.Logger.Info().Msgf("app: Manga downloads path: %s", app.Config.Manga.DownloadDir)
		registerMangaDownloadsRoute(e, app.Config.Manga.DownloadDir)
	}

	// Serve offline assets
	app.Logger.Info().Msgf("app: Offline assets path: %s", app.Config.Offline.AssetDir)
	e.Static("/offline-assets", app.Config.Offline.AssetDir)

	return e
}

// untrustedContentPrefixes serve bytes this server did not author: proxied responses,
// attachments out of a media file, manga pages, user uploads.
var untrustedContentPrefixes = []string{"/api/", "/assets/", "/manga-downloads/", "/offline-assets/"}

// untrustedContentPolicy lets a response opened as a document display itself and
// nothing more. In particular it runs no script, which on this origin could call the API
// with the user's session.
const untrustedContentPolicy = "default-src 'none'; img-src 'self' data: blob:; media-src 'self' data: blob:; " +
	"style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'"

// untrustedContentPolicyMiddleware keeps those responses from becoming same-origin pages.
//
// Several of them carry a content type chosen elsewhere (an image host, the MKV's
// attachment list), so an HTML or SVG body would otherwise run script on this origin when
// the URL is opened directly. The policy only applies to documents: images, media and
// fetches made by the web UI are unaffected.
func untrustedContentPolicyMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		for _, prefix := range untrustedContentPrefixes {
			if !strings.HasPrefix(c.Request().URL.Path, prefix) {
				continue
			}
			headers := c.Response().Header()
			policy := untrustedContentPolicy
			if existing := headers.Get(echo.HeaderContentSecurityPolicy); existing != "" {
				policy += "; " + existing
			}
			headers.Set(echo.HeaderContentSecurityPolicy, policy)
			headers.Set(echo.HeaderXContentTypeOptions, "nosniff")
			break
		}
		return next(c)
	}
}

// embeddedWebDist returns the built web UI inside webFS, and whether there is one to
// serve. fs.Sub only rejects malformed names, so an empty FS (a noembedweb build)
// must be detected by probing for the entry document.
func embeddedWebDist(webFS fs.FS) (fs.FS, bool) {
	if webFS == nil {
		return nil, false
	}
	distFS, err := fs.Sub(webFS, "web")
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(distFS, "index.html"); err != nil {
		return nil, false
	}
	return distFS, true
}

type CustomJSONSerializer struct{}

func (j *CustomJSONSerializer) Serialize(c echo.Context, i interface{}, indent string) error {
	enc := json.NewEncoder(c.Response())
	return enc.Encode(i)
}

func (j *CustomJSONSerializer) Deserialize(c echo.Context, i interface{}) error {
	dec := json.NewDecoder(c.Request().Body)
	return dec.Decode(i)
}

func RunEchoServer(app *App, e *echo.Echo) {
	serverAddr := app.Config.GetServerAddr()
	app.Logger.Info().Msgf("app: Server Address: %s", serverAddr)

	// Bound the time a client may take to send request headers and how long an
	// idle keep-alive connection is held open. These mitigate slow-header
	// (Slowloris) and idle-socket exhaustion without a global ReadTimeout or
	// WriteTimeout, which would sever long-lived media streams, range downloads,
	// and the /events websocket.
	e.Server.ReadHeaderTimeout = 20 * time.Second
	e.Server.IdleTimeout = 120 * time.Second
	e.TLSServer.ReadHeaderTimeout = 20 * time.Second
	e.TLSServer.IdleTimeout = 120 * time.Second

	// Start the server
	go func() {
		if app.Config.Server.Tls.Enabled {
			certFile := app.Config.Server.Tls.CertPath
			keyFile := app.Config.Server.Tls.KeyPath

			// Generate certs if they don't exist
			if err := generateSelfSignedCert(certFile, keyFile, app.Logger); err != nil {
				app.Logger.Fatal().Err(err).Msg("app: Could not generate TLS certificates")
			}

			app.Logger.Info().Msg("app: Starting server with TLS enabled")
			if err := e.StartTLS(serverAddr, certFile, keyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
				app.Logger.Fatal().Err(err).Msg("app: Could not start TLS server")
			}
		} else {
			if err := e.Start(serverAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
				app.Logger.Fatal().Err(err).Msg("app: Could not start server")
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)
	app.Logger.Info().Msg("app: Seanime started at " + app.Config.GetServerURI())
}
