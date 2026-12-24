package httputil

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testIdleTimeout = 200 * time.Millisecond

func idleTestRequest(t *testing.T, ctx context.Context, handler http.HandlerFunc) (*http.Response, error) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	return DoWithIdleTimeout(server.Client(), req, testIdleTimeout)
}

func TestDoWithIdleTimeoutSilentServer(t *testing.T) {
	t.Run("before the headers", func(t *testing.T) {
		_, err := idleTestRequest(t, t.Context(), func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})
		require.ErrorIs(t, err, ErrIdleTimeout)
		require.NotErrorIs(t, err, context.Canceled)
	})

	t.Run("in the body", func(t *testing.T) {
		resp, err := idleTestRequest(t, t.Context(), func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, "start")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		})
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		content, err := io.ReadAll(resp.Body)
		require.Equal(t, "start", string(content))
		require.ErrorIs(t, err, ErrIdleTimeout)
		require.NotErrorIs(t, err, context.Canceled)
	})
}

func TestDoWithIdleTimeoutAllowsLongTransfers(t *testing.T) {
	resp, err := idleTestRequest(t, t.Context(), func(w http.ResponseWriter, _ *http.Request) {
		for range 10 {
			time.Sleep(testIdleTimeout / 4)
			_, _ = io.WriteString(w, "x")
			w.(http.Flusher).Flush()
		}
	})
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	content, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Len(t, content, 10)
}

func TestDoWithIdleTimeoutIgnoresPausedReader(t *testing.T) {
	resp, err := idleTestRequest(t, t.Context(), func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, 4<<20))
	})
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	_, err = io.CopyN(io.Discard, resp.Body, 1024)
	require.NoError(t, err)
	time.Sleep(3 * testIdleTimeout) // paused playback
	n, err := io.Copy(io.Discard, resp.Body)
	require.NoError(t, err)
	require.EqualValues(t, 4<<20-1024, n)
}

func TestDoWithIdleTimeoutKeepsCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	resp, err := idleTestRequest(t, ctx, func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	cancel()
	_, err = io.ReadAll(resp.Body)
	require.ErrorIs(t, err, context.Canceled)
}

func TestHttpReadSeekerGivesUpOnSilentServer(t *testing.T) {
	previous := readSeekerIdleTimeout
	readSeekerIdleTimeout = testIdleTimeout
	t.Cleanup(func() { readSeekerIdleTimeout = previous })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes 0-99/100")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, "start")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)

	reader, err := NewLazyHttpReadSeekerFromURLWithHeaders(server.URL, nil)
	require.NoError(t, err)
	content, err := io.ReadAll(reader)
	require.Equal(t, "start", string(content))
	require.ErrorIs(t, err, ErrIdleTimeout)
	require.NoError(t, reader.Close())
}
