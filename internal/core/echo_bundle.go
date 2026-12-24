package core

import (
	"crypto/sha256"
	"encoding/base64"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// compressibleBundleExts lists the bundle's text formats. Fonts and images are compressed already.
var compressibleBundleExts = map[string]bool{
	".js": true, ".css": true, ".html": true, ".json": true, ".svg": true, ".wasm": true, ".ttf": true,
}

// webBundleMiddlewares make the files of the embedded web UI cacheable and compressed. They must run
// before the static middleware that serves distFS, and leave every other request alone.
//
// Embedded files have no modification time, so http.ServeContent has nothing to validate a cached copy
// with and every page load used to transfer the whole bundle again.
func webBundleMiddlewares(app *App, distFS fs.FS) []echo.MiddlewareFunc {
	etags := &bundleETags{fs: distFS}

	cache := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			name, ok := bundleFile(distFS, c)
			if !ok {
				return next(c)
			}

			headers := c.Response().Header()
			// In OIDC mode the bundle is only for signed-in clients, see webBundleGateMiddleware
			scope := "public"
			if app.Config.IsOidcMode() {
				scope = "private"
			}
			if strings.HasPrefix(name, "static/") {
				// The file names contain a content hash
				headers.Set(echo.HeaderCacheControl, scope+", max-age=31536000, immutable")
			} else {
				headers.Set(echo.HeaderCacheControl, scope+", no-cache")
				if etag := etags.get(name); etag != "" {
					headers.Set("ETag", etag)
				}
			}
			return next(c)
		}
	}

	compress := middleware.GzipWithConfig(middleware.GzipConfig{
		MinLength: 1024,
		Skipper: func(c echo.Context) bool {
			if isLoopbackRequest(c.Request()) || c.Request().Header.Get("Range") != "" {
				return true
			}
			name, ok := bundleFile(distFS, c)
			return !ok || !compressibleBundleExts[path.Ext(name)]
		},
	})

	return []echo.MiddlewareFunc{cache, compress}
}

// bundleFile returns the file of distFS the request is for. It reports false for the paths that fall
// back to index.html, so that a missing chunk is not cached under its name.
func bundleFile(distFS fs.FS, c echo.Context) (string, bool) {
	name := strings.TrimPrefix(path.Clean("/"+c.Request().URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	info, err := fs.Stat(distFS, name)
	if err != nil || info.IsDir() {
		return "", false
	}
	return name, true
}

// bundleETags hashes the files of the bundle on first use. They cannot change while the server runs.
type bundleETags struct {
	fs    fs.FS
	cache sync.Map // file name -> ETag
}

func (e *bundleETags) get(name string) string {
	if etag, ok := e.cache.Load(name); ok {
		return etag.(string)
	}
	content, err := fs.ReadFile(e.fs, name)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(content)
	// Weak, because the same tag covers the compressed response
	etag := `W/"` + base64.RawURLEncoding.EncodeToString(sum[:16]) + `"`
	e.cache.Store(name, etag)
	return etag
}
