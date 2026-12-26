package handlers

import (
	"crypto/sha256"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// credentialGuard stops password guessing by locking a client out once it has presented
// too many different wrong credentials.
//
// authFailureRateLimits only slows down the answer to a wrong guess: the right one still
// goes through however many failures preceded it, so on its own it does not bound a
// dictionary attack. This check runs before the comparison instead.
//
// It counts distinct values because the web UI retries. A tab left open across a password
// change repeats one stale token many times and must not lock its own user out.
type credentialGuard struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	clients map[string]*credentialGuesses
}

type credentialGuesses struct {
	seen    map[[sha256.Size]byte]struct{}
	resetAt time.Time
}

func newCredentialGuard(limit int, window time.Duration) *credentialGuard {
	return &credentialGuard{limit: limit, window: window, clients: make(map[string]*credentialGuesses)}
}

var passwordGuesses = newCredentialGuard(maxAuthFailuresPerWindow, authFailureWindow)

// verify reports whether presented matches expected. A locked out client always fails.
func (g *credentialGuard) verify(req *http.Request, presented, expected string) bool {
	if presented == "" || expected == "" {
		return false
	}

	key := credentialGuardKey(req)
	if g.lockedKey(key) {
		return false
	}
	if secureCompare(presented, expected) {
		return true
	}
	g.recordFailure(key, presented)
	return false
}

func (g *credentialGuard) locked(req *http.Request) bool {
	return g.lockedKey(credentialGuardKey(req))
}

func (g *credentialGuard) lockedKey(key string) bool {
	if key == "" {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	entry, ok := g.clients[key]
	return ok && len(entry.seen) >= g.limit && time.Now().Before(entry.resetAt)
}

func (g *credentialGuard) recordFailure(key, presented string) {
	if key == "" {
		return
	}
	now := time.Now()

	g.mu.Lock()
	defer g.mu.Unlock()

	for existing, entry := range g.clients {
		if !now.Before(entry.resetAt) {
			delete(g.clients, existing)
		}
	}

	entry, ok := g.clients[key]
	if !ok {
		entry = &credentialGuesses{seen: make(map[[sha256.Size]byte]struct{}), resetAt: now.Add(g.window)}
		g.clients[key] = entry
	}
	if len(entry.seen) < g.limit {
		entry.seen[sha256.Sum256([]byte(presented))] = struct{}{}
	}
}

// credentialGuardKey identifies the client to lock out, or returns "" for one that must
// not be: every local program shares the loopback address, so any page or process on the
// machine could otherwise lock the user out of their own server.
//
// An IPv6 client is identified by its /64, the smallest block a network hands out, since
// it can pick a fresh address inside it for every request.
func credentialGuardKey(req *http.Request) string {
	addr := createRequestBoundaryView(req).clientIP
	if !addr.IsValid() || addr.IsLoopback() {
		return ""
	}
	return clientNetwork(addr)
}

func clientNetwork(addr netip.Addr) string {
	if addr.Is6() {
		return netip.PrefixFrom(addr.WithZone(""), 64).Masked().String()
	}
	return addr.String()
}
