package core

import (
	"net/http"
	"seanime/internal/database/models"
	"seanime/internal/util"
	"slices"
	"sync"
	"time"
)

const (
	sessionCacheTTL      = 60 * time.Second
	sessionTouchInterval = 5 * time.Minute
)

type cachedServerSession struct {
	session   models.ServerSession
	fetchedAt time.Time
}

type serverSessionCache struct {
	mu          sync.Mutex
	byID        map[uint]cachedServerSession
	idByToken   map[string]uint
	revocations uint64
}

func (c *serverSessionCache) byTokenHash(tokenHash string, now time.Time) (models.ServerSession, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.freshLocked(c.idByToken[tokenHash], now)
}

func (c *serverSessionCache) bySessionID(id uint, now time.Time) (models.ServerSession, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.freshLocked(id, now)
}

func (c *serverSessionCache) freshLocked(id uint, now time.Time) (models.ServerSession, bool) {
	entry, ok := c.byID[id]
	return entry.session, ok && now.Sub(entry.fetchedAt) < sessionCacheTTL
}

func (c *serverSessionCache) revocationCount() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.revocations
}

func (c *serverSessionCache) store(session models.ServerSession, now time.Time, revocationsBeforeLoad uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.revocations != revocationsBeforeLoad {
		return
	}
	if c.byID == nil {
		c.byID = make(map[uint]cachedServerSession)
		c.idByToken = make(map[string]uint)
	}
	for id, entry := range c.byID {
		if now.Sub(entry.fetchedAt) >= sessionCacheTTL {
			delete(c.byID, id)
			delete(c.idByToken, entry.session.TokenHash)
		}
	}
	c.byID[session.ID] = cachedServerSession{session: session, fetchedAt: now}
	c.idByToken[session.TokenHash] = session.ID
}

func (c *serverSessionCache) renew(id uint, lastSeen, expiresAt time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.byID[id]; ok {
		entry.session.LastSeenAt = lastSeen
		entry.session.ExpiresAt = expiresAt
		c.byID[id] = entry
	}
}

func (c *serverSessionCache) revoke(tokenHash string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.revocations++
	delete(c.byID, c.idByToken[tokenHash])
	delete(c.idByToken, tokenHash)
}

// SessionCookieName is the OIDC login session cookie. The __Host- prefix
// (requires Secure, Path=/, no Domain) is dropped only for insecure local development.
func (a *App) SessionCookieName() string {
	if a.Config.Server.Oidc.AllowInsecure {
		return "seanime-session"
	}
	return "__Host-seanime-session"
}

func (a *App) RevokeServerSession(rawToken string) error {
	tokenHash := util.HashSHA256Hex(rawToken)
	err := a.Database.DeleteServerSession(tokenHash)
	a.sessions.revoke(tokenHash)
	return err
}

func (a *App) IsServerSessionLive(id uint) bool {
	if !a.IsOidcMode() || id == 0 {
		return false
	}

	now := time.Now()
	session, ok := a.sessions.bySessionID(id, now)
	if !ok {
		revocations := a.sessions.revocationCount()
		loaded, err := a.Database.GetValidServerSessionByID(id)
		if err != nil {
			return false
		}
		session = *loaded
		a.sessions.store(session, now, revocations)
	}
	return a.acceptsServerSession(&session, now)
}

func (a *App) ResolveServerSession(req *http.Request) (*models.ServerSession, bool) {
	if !a.IsOidcMode() || req == nil {
		return nil, false
	}

	cookie, err := req.Cookie(a.SessionCookieName())
	if err != nil || cookie.Value == "" {
		return nil, false
	}

	tokenHash := util.HashSHA256Hex(cookie.Value)
	now := time.Now()
	session, ok := a.sessions.byTokenHash(tokenHash, now)
	if !ok {
		revocations := a.sessions.revocationCount()
		loaded, err := a.Database.GetValidServerSession(tokenHash)
		if err != nil {
			return nil, false
		}
		session = *loaded
		a.sessions.store(session, now, revocations)
	}

	if !a.acceptsServerSession(&session, now) {
		_ = a.RevokeServerSession(cookie.Value)
		return nil, false
	}

	a.touchServerSessionThrottled(&session, now)
	return &session, true
}

func (a *App) acceptsServerSession(session *models.ServerSession, now time.Time) bool {
	return now.Before(session.ExpiresAt) &&
		now.Before(a.sessionAbsoluteCap(session)) &&
		session.Issuer == a.Config.Server.Oidc.IssuerURL &&
		a.IsAllowedOidcSubject(session.Subject)
}

func (a *App) IsAllowedOidcSubject(subject string) bool {
	return subject != "" && slices.Contains(a.Config.Server.Oidc.AllowedSubjects, subject)
}

func (a *App) touchServerSessionThrottled(session *models.ServerSession, now time.Time) {
	if now.Sub(session.LastSeenAt) <= sessionTouchInterval {
		return
	}

	newExpiry := now.Add(time.Duration(a.Config.Server.Oidc.SessionTTLDays) * 24 * time.Hour)
	if maxExpiry := a.sessionAbsoluteCap(session); newExpiry.After(maxExpiry) {
		newExpiry = maxExpiry
	}
	_ = a.Database.TouchServerSession(session.ID, now, newExpiry)
	a.sessions.renew(session.ID, now, newExpiry)
	session.LastSeenAt = now
	session.ExpiresAt = newExpiry
}

func (a *App) sessionAbsoluteCap(session *models.ServerSession) time.Time {
	return session.CreatedAt.Add(time.Duration(a.Config.Server.Oidc.SessionMaxDays) * 24 * time.Hour)
}
