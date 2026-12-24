package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"seanime/internal/core"
	"seanime/internal/security"
	"seanime/internal/updater"
)

func TestHandleInstallLatestUpdateReportsUnsupportedInstall(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the refusal is simulated with the AppImage environment")
	}
	withCapabilities(t, security.CapabilitySelfUpdate)

	// Make the test binary look like it runs from a mounted AppImage.
	exe, err := os.Executable()
	require.NoError(t, err)
	exe, err = filepath.EvalSymlinks(exe)
	require.NoError(t, err)
	t.Setenv("APPIMAGE", "/home/user/seanime.AppImage")
	t.Setenv("APPDIR", filepath.Dir(exe))

	selfUpdater := updater.NewSelfUpdater()
	h := &Handler{App: &core.App{Config: &core.Config{}, SelfUpdater: selfUpdater}}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/install-update", strings.NewReader(`{}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	require.NoError(t, h.HandleInstallLatestUpdate(echo.New().NewContext(req, rec)))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Contains(t, rec.Body.String(), "/home/user/seanime.AppImage")
	select {
	case <-selfUpdater.Started():
		t.Fatal("the app loop was asked to stop")
	default:
	}
}
