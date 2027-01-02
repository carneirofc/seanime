package handlers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"seanime/internal/core"
	"seanime/internal/database/db"
	"seanime/internal/database/models"
	"seanime/internal/security"
	"seanime/internal/testutil"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleVideoCoreSaveScreenshotRejectsPathFilename(t *testing.T) {
	e := echo.New()
	body := `{"dir":"/tmp","filename":"../escape.png","base64Data":"aGk="}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/videocore/screenshot", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	h := &Handler{}
	err := h.HandleVideoCoreSaveScreenshot(c)
	assert.NoError(t, err)
	assert.Contains(t, rec.Body.String(), "filename must not contain a path")
}

func TestHandleVideoCoreSaveScreenshot(t *testing.T) {
	prev := db.CurrSettings
	prevCaps := security.GetCapabilities()
	security.SetSecureMode("")
	// A local install is granted every capability; the write must still be pinned to
	// the configured folder.
	security.SetCapabilities([]string{security.CapabilityExec, security.CapabilityFilesystem}, true)
	t.Cleanup(func() {
		db.CurrSettings = prev
		security.SetSecureMode("")
		security.SetCapabilities(prevCaps, true)
	})
	env := testutil.NewTestEnv(t)
	database := env.NewDatabase("")
	e := echo.New()

	tests := []struct {
		name     string
		origin   string
		password string
		otherDir bool
		noDir    bool
		link     bool
		want     bool
	}{
		{name: "allows the configured folder", want: true},
		{name: "rejects another folder", otherDir: true},
		{name: "rejects unset folder", noDir: true},
		{name: "rejects symlink outside folder", link: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "screenshots")
			settings := &models.Settings{MediaPlayer: &models.MediaPlayerSettings{ScreenshotDir: dir}}
			if tt.noDir {
				settings.MediaPlayer.ScreenshotDir = ""
			}
			_, err := database.UpsertSettings(settings)
			require.NoError(t, err)
			if tt.otherDir {
				dir = t.TempDir()
			}
			var target string
			if tt.link {
				if runtime.GOOS == "windows" {
					t.Skip("symlinks need extra permissions on Windows")
				}
				target = filepath.Join(t.TempDir(), "target")
				require.NoError(t, os.WriteFile(target, []byte("original"), 0644))
				require.NoError(t, os.MkdirAll(dir, 0755))
				require.NoError(t, os.Symlink(target, filepath.Join(dir, "image.png")))
			}
			body, err := json.Marshal(map[string]string{"dir": dir, "filename": "image.png", "base64Data": "aGk="})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "http://192.168.1.10:43211/api/v1/videocore/screenshot", strings.NewReader(string(body)))
			req.RemoteAddr = "192.168.1.20:51111"
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			req.Header.Set("Origin", tt.origin)
			rec := httptest.NewRecorder()
			h := &Handler{App: &core.App{Config: &core.Config{}, Database: database}}
			h.App.Config.Server.Password = tt.password
			err = h.HandleVideoCoreSaveScreenshot(e.NewContext(req, rec))
			if tt.want {
				require.NoError(t, err)
				assert.JSONEq(t, `{"data":true}`, rec.Body.String())
				data, err := os.ReadFile(filepath.Join(dir, "image.png"))
				require.NoError(t, err)
				assert.Equal(t, "hi", string(data))
			} else {
				assert.Contains(t, rec.Body.String(), `"error"`)
				if tt.link {
					data, err := os.ReadFile(target)
					require.NoError(t, err)
					assert.Equal(t, "original", string(data))
				} else {
					_, err := os.Stat(filepath.Join(dir, "image.png"))
					assert.True(t, os.IsNotExist(err))
				}
			}
		})
	}
}

// newScreenshotServer returns a test server with a signed-in browser, which has no capabilities.
// Screenshots go to the returned folder, which is inside the library.
func newScreenshotServer(t *testing.T) (*testBrowser, string) {
	t.Helper()
	// Clean-ups run in reverse order: reset the cached settings after the server is gone.
	prev := db.CurrSettings
	t.Cleanup(func() { db.CurrSettings = prev })
	s := newOidcTestServer(t)
	library := t.TempDir()
	dir := filepath.Join(library, "screenshots")
	s.app.Settings.Library = &models.LibrarySettings{LibraryPath: library}
	setScreenshotDir(t, s, dir)
	browser := s.newBrowser()
	browser.signIn()
	return browser, dir
}

func setScreenshotDir(t *testing.T, s *oidcTestServer, dir string) {
	t.Helper()
	_, err := s.app.Database.UpsertSettings(&models.Settings{
		BaseModel:   models.BaseModel{ID: 1},
		MediaPlayer: &models.MediaPlayerSettings{ScreenshotDir: dir},
	})
	require.NoError(t, err)
}

func postScreenshot(t *testing.T, b *testBrowser, dir, filename, base64Data string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"dir": dir, "filename": filename, "base64Data": base64Data})
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, b.s.server.URL+"/api/v1/videocore/screenshot", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("Origin", b.s.app.Config.Server.ExternalURL)
	res, err := b.client.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	answer, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, string(answer)
}

func TestScreenshotRoute(t *testing.T) {
	browser, dir := newScreenshotServer(t)

	status, body := postScreenshot(t, browser, dir, "image.png", "aGk=")
	require.Equal(t, http.StatusOK, status, body)
	data, err := os.ReadFile(filepath.Join(dir, "image.png"))
	require.NoError(t, err)
	require.Equal(t, "hi", string(data))

	status, _ = postScreenshot(t, browser.s.newBrowser(), dir, "anonymous.png", "aGk=")
	require.Equal(t, http.StatusUnauthorized, status)

	// The configured folder itself needs the filesystem capability when it is outside the library.
	outside := t.TempDir()
	setScreenshotDir(t, browser.s, outside)
	status, body = postScreenshot(t, browser, outside, "outside.png", "aGk=")
	require.Equal(t, http.StatusForbidden, status)
	require.Contains(t, body, errStrictFilesystemPathDenied.Error())
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestScreenshotRouteAcceptsLargestFrame(t *testing.T) {
	browser, dir := newScreenshotServer(t)

	// A PNG is at most slightly larger than its pixels: 4 bytes each, for a 3840x2160 frame.
	frame := make([]byte, 3840*2160*4+(1<<20))
	status, body := postScreenshot(t, browser, dir, "frame.png", base64.StdEncoding.EncodeToString(frame))
	require.Equal(t, http.StatusOK, status, body)
	info, err := os.Stat(filepath.Join(dir, "frame.png"))
	require.NoError(t, err)
	require.Equal(t, int64(len(frame)), info.Size())

	status, body = postScreenshot(t, browser, dir, "huge.png", strings.Repeat("A", int(maxScreenshotBodySize)))
	require.Equal(t, http.StatusRequestEntityTooLarge, status)
	require.Contains(t, body, "request body too large")
	require.NoFileExists(t, filepath.Join(dir, "huge.png"))
}

func TestScreenshotFilenames(t *testing.T) {
	browser, dir := newScreenshotServer(t)

	for _, want := range []string{"image.png", "image_2.png", "image_3.png"} {
		status, body := postScreenshot(t, browser, dir, "image.png", base64.StdEncoding.EncodeToString([]byte(want)))
		require.Equal(t, http.StatusOK, status, body)
	}
	for _, name := range []string{"image.png", "image_2.png", "image_3.png"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		require.Equal(t, name, string(data), "an earlier screenshot must not be overwritten")
	}

	if runtime.GOOS != "windows" {
		status, body := postScreenshot(t, browser, dir, "Re:Zero - what now?.png", "aGk=")
		require.Equal(t, http.StatusOK, status, body)
		require.FileExists(t, filepath.Join(dir, "Re:Zero - what now?.png"))
	}

	for _, name := range []string{"Fate/Zero.png", "../escape.png", ".", ".."} {
		status, body := postScreenshot(t, browser, dir, name, "aGk=")
		require.Equal(t, http.StatusInternalServerError, status, name)
		require.Contains(t, body, `"error"`, name)
	}
}
