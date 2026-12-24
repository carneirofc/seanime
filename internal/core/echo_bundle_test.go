package core

import (
	"compress/gzip"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/stretchr/testify/require"
)

const (
	testRemoteAddr   = "192.168.1.20:5000"
	testLoopbackAddr = "127.0.0.1:5000"
)

var testBundleScript = strings.Repeat("console.log('seanime');", 200)

func newBundleTestServer(t *testing.T, oidc bool) *echo.Echo {
	t.Helper()
	distFS := fstest.MapFS{
		"index.html":               {Data: []byte("<html></html>")},
		"static/js/index.0a1b.js":  {Data: []byte(testBundleScript)},
		"static/font/a.0a1b.woff2": {Data: []byte(testBundleScript)},
		"jassub/worker.js":         {Data: []byte(testBundleScript)},
	}
	e := echo.New()
	e.JSONSerializer = &CustomJSONSerializer{}
	e.Use(webBundleMiddlewares(newGateTestApp(t, oidc), distFS)...)
	e.Use(middleware.StaticWithConfig(middleware.StaticConfig{Filesystem: http.FS(distFS), HTML5: true}))
	e.GET("/api/v1/large", func(c echo.Context) error {
		return c.JSON(http.StatusCreated, map[string]string{"data": testBundleScript})
	})
	e.GET("/api/v1/small", func(c echo.Context) error { return c.JSON(http.StatusOK, true) })
	e.GET("/api/v1/broken", func(c echo.Context) error { return c.JSON(http.StatusOK, make(chan int)) })
	return e
}

func get(e *echo.Echo, target, remoteAddr string, headers map[string]string) *http.Response {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.RemoteAddr = remoteAddr
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec.Result()
}

func readBody(t *testing.T, res *http.Response) string {
	t.Helper()
	body := io.Reader(res.Body)
	if res.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(res.Body)
		require.NoError(t, err)
		body = zr
	}
	content, err := io.ReadAll(body)
	require.NoError(t, err)
	return string(content)
}

func TestWebBundleCaching(t *testing.T) {
	e := newBundleTestServer(t, false)

	res := get(e, "/static/js/index.0a1b.js", testRemoteAddr, nil)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "public, max-age=31536000, immutable", res.Header.Get("Cache-Control"))

	for _, target := range []string{"/", "/index.html", "/jassub/worker.js"} {
		res = get(e, target, testRemoteAddr, nil)
		require.Equal(t, http.StatusOK, res.StatusCode, target)
		require.Equal(t, "public, no-cache", res.Header.Get("Cache-Control"), target)
		etag := res.Header.Get("ETag")
		require.NotEmpty(t, etag, target)

		for _, encoding := range []string{"", "gzip"} {
			res = get(e, target, testRemoteAddr, map[string]string{"If-None-Match": etag, "Accept-Encoding": encoding})
			require.Equal(t, http.StatusNotModified, res.StatusCode, target)
			require.Empty(t, readBody(t, res))
		}
	}

	res = get(newBundleTestServer(t, true), "/static/js/index.0a1b.js", testRemoteAddr, nil)
	require.Equal(t, "private, max-age=31536000, immutable", res.Header.Get("Cache-Control"),
		"shared caches must not keep the bundle when it needs a session")
}

// A chunk removed by an upgrade falls back to index.html, which must not be cached under its name.
func TestMissingChunkIsNotCached(t *testing.T) {
	res := get(newBundleTestServer(t, false), "/static/js/index.gone.js", testRemoteAddr, map[string]string{"Accept-Encoding": "gzip"})
	require.Equal(t, "<html></html>", readBody(t, res))
	require.Empty(t, res.Header.Get("Cache-Control"))
	require.Empty(t, res.Header.Get("ETag"))
}

func TestCompression(t *testing.T) {
	gzipHeader := map[string]string{"Accept-Encoding": "br, gzip"}
	tests := []struct {
		name       string
		target     string
		remoteAddr string
		headers    map[string]string
		compressed bool
	}{
		{"script", "/static/js/index.0a1b.js", testRemoteAddr, gzipHeader, true},
		{"script for a local client", "/static/js/index.0a1b.js", testLoopbackAddr, gzipHeader, false},
		{"script without support", "/static/js/index.0a1b.js", testRemoteAddr, nil, false},
		{"font", "/static/font/a.0a1b.woff2", testRemoteAddr, gzipHeader, false},
		{"JSON", "/api/v1/large", testRemoteAddr, gzipHeader, true},
		{"JSON for a local client", "/api/v1/large", testLoopbackAddr, gzipHeader, false},
		{"JSON for a local IPv6 client", "/api/v1/large", "[::1]:5000", gzipHeader, false},
		{"JSON without support", "/api/v1/large", testRemoteAddr, nil, false},
		{"JSON with gzip refused", "/api/v1/large", testRemoteAddr, map[string]string{"Accept-Encoding": "gzip; q=0"}, false},
		{"small JSON", "/api/v1/small", testRemoteAddr, gzipHeader, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := get(newBundleTestServer(t, false), tt.target, tt.remoteAddr, tt.headers)
			require.Equal(t, tt.compressed, res.Header.Get("Content-Encoding") == "gzip")

			body := readBody(t, res)
			switch {
			case strings.HasSuffix(tt.target, "/large"):
				require.Equal(t, http.StatusCreated, res.StatusCode)
				require.JSONEq(t, `{"data":"`+testBundleScript+`"}`, body)
			case strings.HasSuffix(tt.target, "/small"):
				require.JSONEq(t, `true`, body)
			default:
				require.Equal(t, testBundleScript, body)
			}
		})
	}
}

func TestRangeRequestsAreNotCompressed(t *testing.T) {
	res := get(newBundleTestServer(t, false), "/jassub/worker.js", testRemoteAddr,
		map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-6"})
	require.Equal(t, http.StatusPartialContent, res.StatusCode)
	require.Equal(t, "console", readBody(t, res))
}

func TestJSONEncodingErrorIsReported(t *testing.T) {
	for _, addr := range []string{testRemoteAddr, testLoopbackAddr} {
		res := get(newBundleTestServer(t, false), "/api/v1/broken", addr, map[string]string{"Accept-Encoding": "gzip"})
		require.Equal(t, http.StatusInternalServerError, res.StatusCode)
	}
}

// BenchmarkJSONResponse serializes a collection of 1000 entries for a remote and a local client.
func BenchmarkJSONResponse(b *testing.B) {
	type entry struct {
		ID          int               `json:"id"`
		Title       map[string]string `json:"title"`
		Cover       string            `json:"cover"`
		Description string            `json:"description"`
		Genres      []string          `json:"genres"`
		Progress    int               `json:"progress"`
	}
	random := rand.New(rand.NewPCG(1, 2))
	words := strings.Fields("the hero of a distant kingdom must find their lost sister before winter returns and every school club joins a tournament where only one can win while an ancient demon wakes under the city")
	collection := make([]entry, 1000)
	for i := range collection {
		description := make([]string, 120)
		for j := range description {
			description[j] = words[random.IntN(len(words))]
		}
		collection[i] = entry{
			ID:          random.IntN(200000),
			Title:       map[string]string{"romaji": strings.Join(description[:5], " "), "english": strings.Join(description[5:9], " ")},
			Cover:       fmt.Sprintf("https://s4.anilist.co/file/anilistcdn/media/anime/cover/large/bx%d-%x.jpg", random.IntN(200000), random.Uint64()),
			Description: strings.Join(description, " "),
			Genres:      []string{"Action", "Adventure", "Fantasy"},
			Progress:    random.IntN(24),
		}
	}

	for name, addr := range map[string]string{"remote": testRemoteAddr, "local": testLoopbackAddr} {
		b.Run(name, func(b *testing.B) {
			e := echo.New()
			e.JSONSerializer = &CustomJSONSerializer{}
			e.GET("/", func(c echo.Context) error { return c.JSON(http.StatusOK, collection) })
			size := 0
			for b.Loop() {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req.RemoteAddr = addr
				req.Header.Set("Accept-Encoding", "gzip")
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)
				size = rec.Body.Len()
			}
			b.ReportMetric(float64(size)/1024, "kB/response")
		})
	}
}
