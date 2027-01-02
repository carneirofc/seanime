package handlers

import (
	"errors"
	"net/http"
	"seanime/internal/manga"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

var errTooManyRequests = errors.New("too many requests")
var errTooManyAuthenticationAttempts = errors.New("too many authentication attempts")

type rateLimitWindow struct {
	count   int
	resetAt time.Time
}

type rateLimitStore struct {
	mu      sync.Mutex
	windows map[string]*rateLimitWindow
}

func newRateLimitStore() *rateLimitStore {
	return &rateLimitStore{windows: make(map[string]*rateLimitWindow)}
}

func (s *rateLimitStore) allow(key string, limit int, window time.Duration) bool {
	if s == nil {
		return true
	}

	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	for existingKey, entry := range s.windows {
		if now.After(entry.resetAt) {
			delete(s.windows, existingKey)
		}
	}

	entry, ok := s.windows[key]
	if !ok || now.After(entry.resetAt) {
		s.windows[key] = &rateLimitWindow{count: 1, resetAt: now.Add(window)}
		return true
	}

	if entry.count >= limit {
		return false
	}

	entry.count++
	return true
}

func (s *rateLimitStore) reset(key string) {
	if s == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.windows, key)
}

var (
	authFailureRateLimits         = newRateLimitStore()
	websocketUpgradeRateLimits    = newRateLimitStore()
	controlPlaneMutationLimits    = newRateLimitStore()
	oauthFlowRateLimits           = newRateLimitStore()
	authFailureWindow             = 5 * time.Minute
	websocketUpgradeWindow        = time.Minute
	controlPlaneMutationWindow    = time.Minute
	oauthFlowWindow               = 5 * time.Minute
	maxAuthFailuresPerWindow      = 10
	maxWebsocketAttemptsPerWindow = 40
	maxMutationsPerWindow         = 90
	maxOauthFlowsPerWindow        = 10
)

func rateLimitClient(req *http.Request) string {
	if addr := createRequestBoundaryView(req).clientIP; addr.IsValid() {
		return clientNetwork(addr)
	}
	return strings.TrimSpace(req.RemoteAddr)
}

func authFailureRateLimitKey(req *http.Request) string {
	return "auth:" + rateLimitClient(req)
}

func websocketUpgradeRateLimitKey(req *http.Request) string {
	return "ws:" + rateLimitClient(req)
}

func controlPlaneMutationRateLimitKey(req *http.Request) string {
	return "mutate:" + rateLimitClient(req)
}

func oauthFlowRateLimitKey(req *http.Request) string {
	return "oauth:" + rateLimitClient(req)
}

func shouldRateLimitMutation(req *http.Request) bool {
	if req == nil || req.URL == nil {
		return false
	}

	if !strings.HasPrefix(req.URL.Path, "/api/") {
		return false
	}

	// The MCP server is read-only and uses POST as its JSON-RPC transport, so
	// its requests must not be counted against the mutation budget.
	if strings.HasPrefix(req.URL.Path, "/api/v1/mcp") {
		return false
	}

	switch req.Method {
	case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

// maxScreenshotBodySize leaves room for a PNG of an incompressible 3840x2160 frame: 4 bytes per
// pixel, a third more as base64, 44 MB in all.
const maxScreenshotBodySize int64 = 64 << 20

// getBodyLimit is the per-route request body ceiling enforced by
// controlPlaneBodyLimitMiddleware, which routes.go installs on every request.
func getBodyLimit(path string) int64 {
	switch {
	// A manga archive is the one upload that is legitimately huge — a full volume
	// of page scans. The repository enforces its own limit on the archive itself;
	// this only has to leave room for the multipart envelope.
	case path == "/api/v1/manga/local/upload":
		return manga.MaxLocalMangaUploadSize + (1 << 20)
	case path == "/api/v1/report/issue/decompress":
		return 100 << 20
	case path == "/api/v1/videocore/screenshot":
		return maxScreenshotBodySize
	case path == "/api/v1/library/local-files/import":
		return 8 << 20
	case path == "/api/v1/extensions/external/edit-payload":
		return 4 << 20
	case path == "/api/v1/extensions/playground/run":
		return 4 << 20
	default:
		return 2 << 20
	}
}

func (h *Handler) controlPlaneBodyLimitMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := c.Request()
		if req == nil || req.URL == nil || req.Body == nil || !strings.HasPrefix(req.URL.Path, "/api/") {
			return next(c)
		}

		switch req.Method {
		case http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete:
		default:
			return next(c)
		}

		limit := getBodyLimit(req.URL.Path)
		if req.ContentLength > limit {
			return h.RespondWithStatusError(c, http.StatusRequestEntityTooLarge, errors.New("request body too large"))
		}

		req.Body = http.MaxBytesReader(c.Response(), req.Body, limit)
		return next(c)
	}
}

func (h *Handler) controlPlaneMutationRateLimitMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := c.Request()
		if !shouldRateLimitMutation(req) {
			return next(c)
		}

		key := controlPlaneMutationRateLimitKey(req)
		if !controlPlaneMutationLimits.allow(key, maxMutationsPerWindow, controlPlaneMutationWindow) {
			return h.RespondWithStatusError(c, http.StatusTooManyRequests, errTooManyRequests)
		}

		return next(c)
	}
}
