package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"seanime/internal/core"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func usePasswordGuesses(t *testing.T) {
	t.Helper()
	guesses, failures := passwordGuesses, authFailureRateLimits
	passwordGuesses = newCredentialGuard(maxAuthFailuresPerWindow, authFailureWindow)
	authFailureRateLimits = newRateLimitStore()
	t.Cleanup(func() { passwordGuesses, authFailureRateLimits = guesses, failures })
}

func TestPasswordGuessesLockTheClientOut(t *testing.T) {
	usePasswordGuesses(t)
	logger := zerolog.Nop()
	h := &Handler{App: &core.App{Config: &core.Config{}, Logger: &logger, ServerPasswordHash: "right"}}
	h.App.Config.Server.Password = "configured"

	request := func(path, remoteAddr, token string) (authenticated bool, status int) {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = remoteAddr
		req.Header.Set("X-Seanime-Token", token)
		rec := httptest.NewRecorder()
		c := echo.New().NewContext(req, rec)
		called := false
		require.NoError(t, h.OptionalAuthMiddleware(func(c echo.Context) error {
			called = true
			return nil
		})(c))
		return called && c.Get("unauthenticated") == nil, rec.Code
	}

	const attacker, other = "203.0.113.5:1000", "203.0.113.6:1000"

	// One stale token repeated by an open tab is not guessing
	for range 5 * maxAuthFailuresPerWindow {
		request("/api/v1/settings", attacker, "stale")
	}
	ok, _ := request("/api/v1/settings", attacker, "right")
	require.True(t, ok)

	// /status answers whether a token is valid, so guesses made there count too
	for i := range maxAuthFailuresPerWindow {
		request("/api/v1/status", attacker, fmt.Sprintf("guess-%d", i))
	}
	for _, path := range []string{"/api/v1/settings", "/api/v1/status"} {
		ok, _ = request(path, attacker, "right")
		require.False(t, ok, "%s accepted the password after too many guesses", path)
	}
	_, status := request("/api/v1/settings", attacker, "right")
	require.Equal(t, http.StatusTooManyRequests, status)

	ok, _ = request("/api/v1/settings", other, "right")
	require.True(t, ok, "another client must not be affected")
}

func TestCredentialGuardClients(t *testing.T) {
	guard := newCredentialGuard(1, time.Minute)
	from := func(addr string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = addr
		return req
	}

	// Loopback is shared by every program on the machine, so it is never locked
	require.False(t, guard.verify(from("127.0.0.1:1"), "wrong", "right"))
	require.True(t, guard.verify(from("127.0.0.1:1"), "right", "right"))

	// An IPv6 client cannot escape by moving inside its own /64
	require.False(t, guard.verify(from("[2001:db8::1]:1"), "wrong", "right"))
	require.False(t, guard.verify(from("[2001:db8::ffff]:1"), "right", "right"))
	require.True(t, guard.verify(from("[2001:db8:0:1::1]:1"), "right", "right"))

	// The lock ends with the window
	for _, entry := range guard.clients {
		entry.resetAt = time.Now().Add(-time.Second)
	}
	require.True(t, guard.verify(from("[2001:db8::1]:1"), "right", "right"))

	require.False(t, guard.verify(from("192.0.2.1:1"), "", ""), "an unset password must not match an absent one")
}
