package security

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopyForwardableRequestHeadersDropsCredentials(t *testing.T) {
	src := http.Header{}
	for key, value := range map[string]string{
		"Range":                  "bytes=0-10",
		"User-Agent":             "player",
		"Accept":                 "video/*",
		"Cookie":                 "__Host-seanime-session=secret",
		"Authorization":          "Bearer secret",
		"X-Seanime-Token":        "secret",
		"X-Seanime-Nakama-Token": "secret",
		"X-Forwarded-For":        "192.0.2.1",
		"Referer":                "https://seanime.example/watch",
	} {
		src.Set(key, value)
	}

	dst := http.Header{"Accept": {"*/*"}}
	CopyForwardableRequestHeaders(dst, src)

	require.Equal(t, http.Header{
		"Range":      {"bytes=0-10"},
		"User-Agent": {"player"},
		"Accept":     {"*/*"},
	}, dst)
}

func TestCopyUpstreamResponseHeadersKeepsOriginPolicy(t *testing.T) {
	dst := http.Header{
		"Content-Security-Policy": {"default-src 'none'"},
		"X-Content-Type-Options":  {"nosniff"},
		"Content-Type":            {"application/json"},
	}
	CopyUpstreamResponseHeaders(dst, http.Header{
		"Content-Type":              {"video/mp4"},
		"Content-Range":             {"bytes 0-1/2"},
		"content-security-policy":   {"default-src *"},
		"X-Content-Type-Options":    {"none"},
		"Set-Cookie":                {"__Host-seanime-session=fixated; Path=/; Secure"},
		"Clear-Site-Data":           {`"*"`},
		"Transfer-Encoding":         {"chunked"},
		"Strict-Transport-Security": {"max-age=0"},
	})

	require.Equal(t, http.Header{
		"Content-Security-Policy": {"default-src 'none'"},
		"X-Content-Type-Options":  {"nosniff"},
		"Content-Type":            {"video/mp4"},
		"Content-Range":           {"bytes 0-1/2"},
	}, dst)
}
