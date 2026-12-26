package core

import (
	"crypto/sha256"
	"encoding/base64"
	"path"
	"strings"
)

const (
	appContentPolicy = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data: blob: https: http:; media-src 'self' data: blob: https: http:; " +
		"connect-src 'self' data: blob: https: http: wss: ws:; font-src 'self' data:; worker-src 'self' blob:; " +
		"frame-src 'self' https://www.youtube.com https://www.youtube-nocookie.com; " +
		"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

	loginContentPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; " +
		"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

	webviewFramePath = "/shell/webview-frame.html"

	webviewFrameContentPolicy = "sandbox allow-scripts allow-forms; default-src https: http: data: blob: 'unsafe-inline' 'unsafe-eval'; " +
		"connect-src https: http: wss: ws: data: blob:; frame-ancestors 'self'"
)

var fallbackLoginContentPolicy = "default-src 'none'; script-src " + inlineSourceHash(fallbackLoginScript) +
	"; style-src " + inlineSourceHash(fallbackLoginStyle) + "; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func inlineSourceHash(source string) string {
	sum := sha256.Sum256([]byte(source))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func documentPolicy(requestPath string) (contentPolicy string, frameOptions string) {
	requestPath = path.Clean("/" + requestPath)
	switch {
	case requestPath == webviewFramePath:
		return webviewFrameContentPolicy, "SAMEORIGIN"
	case requestPath == "/login" || strings.HasPrefix(requestPath, "/shell/"):
		return loginContentPolicy, "DENY"
	case isOutsideWebBundlePath(requestPath):
		return "frame-ancestors 'none'", "DENY"
	default:
		return appContentPolicy, "DENY"
	}
}
