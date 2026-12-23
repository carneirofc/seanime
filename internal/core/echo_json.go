package core

import (
	"compress/gzip"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/goccy/go-json"
	"github.com/labstack/echo/v4"
)

// minCompressedJSONSize is the smallest JSON response worth compressing. Below it the response fits in
// a few packets either way.
const minCompressedJSONSize = 4 * 1024

// jsonGzipWriters use the fastest level: a library collection still shrinks by about 90%, and a higher
// level takes several times as long to save a few percent more.
var jsonGzipWriters = sync.Pool{New: func() any {
	w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	return w
}}

type CustomJSONSerializer struct{}

// Serialize writes i as JSON, compressed when that makes the response arrive sooner.
//
// It is done here and not in a middleware so that it cannot touch media streams, proxied responses
// and websockets.
func (j *CustomJSONSerializer) Serialize(c echo.Context, i interface{}, _ string) error {
	if !acceptsGzip(c.Request()) || isLoopbackRequest(c.Request()) || c.Response().Committed {
		return json.NewEncoder(c.Response()).Encode(i)
	}

	body, err := json.Marshal(i)
	if err != nil {
		return err
	}

	headers := c.Response().Header()
	headers.Add(echo.HeaderVary, echo.HeaderAcceptEncoding)
	if len(body) < minCompressedJSONSize {
		_, err = c.Response().Write(body)
		return err
	}

	headers.Set(echo.HeaderContentEncoding, "gzip")
	headers.Del(echo.HeaderContentLength)
	w := jsonGzipWriters.Get().(*gzip.Writer)
	defer jsonGzipWriters.Put(w)
	w.Reset(c.Response())
	if _, err := w.Write(body); err != nil {
		return err
	}
	return w.Close()
}

func (j *CustomJSONSerializer) Deserialize(c echo.Context, i interface{}) error {
	dec := json.NewDecoder(c.Request().Body)
	return dec.Decode(i)
}

func acceptsGzip(req *http.Request) bool {
	for _, part := range strings.Split(req.Header.Get(echo.HeaderAcceptEncoding), ",") {
		encoding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
			continue
		}
		q, found := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q=")
		if !found {
			return true
		}
		weight, err := strconv.ParseFloat(q, 64)
		return err == nil && weight > 0
	}
	return false
}

// isLoopbackRequest reports whether the connection comes from this machine: a local browser, where
// compressing only adds latency, or a reverse proxy, which compresses the response itself.
func isLoopbackRequest(req *http.Request) bool {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
