package handlers

import (
	"net/http"
	"net/http/httptest"
	"seanime/internal/security"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClientIPIgnoresForgedForwardedEntries(t *testing.T) {
	security.SetRequestBoundaryConfig([]string{"10.0.0.0/8"}, "")
	t.Cleanup(func() { security.SetRequestBoundaryConfig(nil, "") })

	for name, tc := range map[string]struct {
		remote  string
		headers []string
		want    string
	}{
		"single proxy":              {"10.0.0.1:1", []string{"198.51.100.7"}, "198.51.100.7"},
		"entry forged by client":    {"10.0.0.1:1", []string{"127.0.0.1, 198.51.100.7"}, "198.51.100.7"},
		"forged in its own header":  {"10.0.0.1:1", []string{"127.0.0.1", "198.51.100.7"}, "198.51.100.7"},
		"chain of trusted proxies":  {"10.0.0.1:1", []string{"127.0.0.1, 198.51.100.7, 10.0.0.2"}, "198.51.100.7"},
		"client on the proxy's net": {"10.0.0.1:1", []string{"10.0.0.9"}, "10.0.0.9"},
		"garbage":                   {"10.0.0.1:1", []string{"198.51.100.7, unknown"}, "10.0.0.1"},
		"untrusted peer":            {"203.0.113.1:1", []string{"127.0.0.1"}, "203.0.113.1"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remote
			req.Header["X-Forwarded-For"] = tc.headers
			require.Equal(t, tc.want, requestClientIP(req))
		})
	}
}

func TestForwardedHostNeedsATrustedProxy(t *testing.T) {
	security.SetRequestBoundaryConfig([]string{"10.0.0.0/8"}, "")
	t.Cleanup(func() { security.SetRequestBoundaryConfig(nil, "") })

	for name, tc := range map[string]struct {
		remote       string
		host, scheme string
	}{
		"trusted proxy":  {"10.0.0.1:1", "forwarded.example", "https"},
		"untrusted peer": {"203.0.113.1:1", "seanime.example", "http"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://seanime.example/", nil)
			req.RemoteAddr = tc.remote
			req.Header.Set("X-Forwarded-Host", "forwarded.example")
			req.Header.Set("X-Forwarded-Proto", "https")
			view := createRequestBoundaryView(req)
			require.Equal(t, tc.host, view.hostname)
			require.Equal(t, tc.scheme, view.scheme)
		})
	}
}
