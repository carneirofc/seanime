package security

import (
	"net/http"
	"strings"
)

// forwardableRequestHeaders are the client headers a media proxy passes upstream.
//
// This is an allowlist because the client's headers include its credentials for this
// server: the session cookie, X-Seanime-Token, the Nakama token. A list of exclusions
// would hand the next credential header to every CDN until someone remembers to extend it.
var forwardableRequestHeaders = []string{
	"Accept",
	"Accept-Language",
	"Cache-Control",
	"If-Match",
	"If-Modified-Since",
	"If-None-Match",
	"If-Range",
	"If-Unmodified-Since",
	"Pragma",
	"Range",
	"User-Agent",
}

// CopyForwardableRequestHeaders copies the headers that describe the media request from
// src to dst, leaving out everything that authenticates the client to this server.
// Headers already set on dst are kept.
func CopyForwardableRequestHeaders(dst, src http.Header) {
	for _, key := range forwardableRequestHeaders {
		if len(dst.Values(key)) > 0 {
			continue
		}
		for _, value := range src.Values(key) {
			dst.Add(key, value)
		}
	}
}

// blockedUpstreamResponseHeaders act on the origin that serves them rather than on the
// body. Relayed from a proxied host they would let it set cookies for, clear the storage
// of, or replace the browser policy of this server's own origin.
var blockedUpstreamResponseHeaders = map[string]struct{}{
	// Hop-by-hop
	"Connection":          {},
	"Keep-Alive":          {},
	"Proxy-Authenticate":  {},
	"Proxy-Authorization": {},
	"Proxy-Connection":    {},
	"Te":                  {},
	"Trailer":             {},
	"Transfer-Encoding":   {},
	"Upgrade":             {},
	// Origin state
	"Alt-Svc":                {},
	"Clear-Site-Data":        {},
	"Service-Worker-Allowed": {},
	"Set-Cookie":             {},
	"Set-Cookie2":            {},
	// A browser would answer this prompt with credentials typed for this origin
	"Www-Authenticate": {},
	// Browser policy
	"Content-Security-Policy":             {},
	"Content-Security-Policy-Report-Only": {},
	"Nel":                                 {},
	"Permissions-Policy":                  {},
	"Public-Key-Pins":                     {},
	"Referrer-Policy":                     {},
	"Refresh":                             {},
	"Report-To":                           {},
	"Reporting-Endpoints":                 {},
	"Strict-Transport-Security":           {},
	"X-Content-Type-Options":              {},
	"X-Frame-Options":                     {},
}

// CopyUpstreamResponseHeaders relays a proxied response's headers from src to dst,
// replacing values already set on dst and leaving out hop-by-hop headers and the ones
// that act on the serving origin.
func CopyUpstreamResponseHeaders(dst, src http.Header) {
	for key, values := range src {
		canonical := http.CanonicalHeaderKey(strings.TrimSpace(key))
		if _, blocked := blockedUpstreamResponseHeaders[canonical]; blocked {
			continue
		}
		dst[canonical] = append([]string(nil), values...)
	}
}
