package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestSharedCachesKeepNothingOfAnOidcServer(t *testing.T) {
	e := NewEchoApp(newGateTestApp(t, true), nil)
	assetDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(assetDir, "cover.png"), []byte("private"), 0o600))
	e.Static("/api/covers", assetDir)
	reply := func(cacheControl ...string) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header()["Cache-Control"] = cacheControl
			return c.String(http.StatusOK, "x")
		}
	}
	e.GET("/api/silent", reply())
	e.GET("/api/public", reply("public, max-age=600"))
	e.GET("/api/shared-age", reply("Public, S-MaxAge=600, stale-while-revalidate=5", "max-age=60"))
	e.GET("/api/never", reply("no-cache, no-store, must-revalidate"))
	e.GET("/api/private", reply("private, max-age=5"))
	e.GET("/api/raw", func(c echo.Context) error {
		c.Response().Header().Set("Cache-Control", "public")
		_, err := http.ResponseWriter(c.Response()).Write([]byte("x"))
		return err
	})

	for target, want := range map[string]string{
		"/assets/cover.png":     "private",
		"/api/covers/cover.png": "private",
		"/api/silent":           "private",
		"/api/public":           "private, max-age=600",
		"/api/shared-age":       "private, stale-while-revalidate=5, max-age=60",
		"/api/never":            "private, no-cache, no-store, must-revalidate",
		"/api/private":          "private, max-age=5",
		"/api/raw":              "private",
		"/api/missing.png":      "private",
	} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		require.Equal(t, []string{want}, rec.Header().Values("Cache-Control"), target)
	}
}
