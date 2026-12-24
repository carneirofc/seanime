package handlers

import (
	"net/http"
	"net/http/httptest"
	"seanime/internal/core"
	"seanime/internal/database/models"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

// The Nakama host is another person's server and the debrid CDN is a third party, so
// neither may receive the credentials the browser sent to this server.
func TestNakamaProxyStreamKeepsClientCredentials(t *testing.T) {
	assertClean := func(r *http.Request, token string) {
		require.Equal(t, "bytes=0-1", r.Header.Get("Range"))
		require.Empty(t, r.Header.Get("Cookie"))
		require.Empty(t, r.Header.Get("Authorization"))
		require.Empty(t, r.Header.Get("X-Seanime-Token"))
		require.Equal(t, token, r.Header.Get("X-Seanime-Nakama-Token"))
	}

	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertClean(r, "")
		w.Header().Set("Set-Cookie", "session=fixated")
		_, _ = w.Write([]byte("cdn"))
	}))
	defer cdn.Close()

	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/nakama/host/debridstream/url" {
			_, _ = w.Write([]byte(`{"data":{"streamUrl":"` + cdn.URL + `"}}`))
			return
		}
		assertClean(r, "host-password")
		// "+" is part of the base64 alphabet and must survive the round trip
		require.Equal(t, "a+b=", r.URL.Query().Get("path"))
		require.Empty(t, r.URL.Query().Get("injected"))
		w.Header().Set("Set-Cookie", "session=fixated")
		_, _ = w.Write([]byte("host"))
	}))
	defer host.Close()

	logger := zerolog.Nop()
	h := &Handler{App: &core.App{
		Logger: &logger,
		Settings: &models.Settings{Nakama: &models.NakamaSettings{
			RemoteServerURL:      host.URL,
			RemoteServerPassword: "host-password",
		}},
	}}

	for query, want := range map[string]string{
		"type=debrid":             "cdn",
		"type=file&path=a%2Bb%3D": "host",
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/nakama/stream?"+query, nil)
		req.Header.Set("Range", "bytes=0-1")
		req.Header.Set("Cookie", "__Host-seanime-session=secret")
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set("X-Seanime-Token", "secret")
		req.Header.Set("X-Seanime-Nakama-Token", "")
		rec := httptest.NewRecorder()

		require.NoError(t, h.HandleNakamaProxyStream(echo.New().NewContext(req, rec)))
		require.Equal(t, want, rec.Body.String())
		require.Empty(t, rec.Header().Get("Set-Cookie"))
	}
}
