package util

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"seanime/internal/security"

	"github.com/stretchr/testify/require"
)

// newImageServer starts a server the image proxy may reach, which the hardened dialer would refuse.
func newImageServer(tb testing.TB, handler http.HandlerFunc) (url string, connections *atomic.Int64) {
	tb.Helper()

	connections = &atomic.Int64{}
	server := httptest.NewUnstartedServer(handler)
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	tb.Cleanup(server.Close)

	previous := imageTransport
	imageTransport = newImageTransport((&net.Dialer{}).DialContext)
	tb.Cleanup(func() { imageTransport = previous })

	return server.URL, connections
}

func TestGetImageReusesConnections(t *testing.T) {
	url, connections := newImageServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("image"))
	})

	for range 5 {
		body, contentType, err := (&ImageProxy{}).GetImage(url, nil)
		require.NoError(t, err)
		require.Equal(t, "image", string(body))
		require.Equal(t, "image/png", contentType)
	}
	require.EqualValues(t, 1, connections.Load())
}

func TestGetImageDoesNotShareCookies(t *testing.T) {
	url, _ := newImageServer(t, func(w http.ResponseWriter, r *http.Request) {
		if len(r.Cookies()) > 0 {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "1"})
		_, _ = w.Write([]byte("image"))
	})

	for range 2 {
		_, _, err := (&ImageProxy{}).GetImage(url, nil)
		require.NoError(t, err)
	}
}

func TestGetImageRefusesPrivateAddressesInStrictMode(t *testing.T) {
	security.SetSecureMode(security.SecureModeStrict)
	t.Cleanup(func() { security.SetSecureMode("") })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("image"))
	}))
	defer server.Close()

	_, _, err := (&ImageProxy{}).GetImage(server.URL, nil)
	require.Error(t, err)
}
