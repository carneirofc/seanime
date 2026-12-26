package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"seanime/internal/core"
	"seanime/internal/database/models"
	"seanime/internal/util"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
)

// OIDC login flow. Active only when server.oidc is configured (App.IsOidcMode).
// While active, the server password is ignored and browser access requires a
// ServerSession established through the IdP.

const (
	oidcCallbackPath       = "/api/v1/auth/oidc/callback"
	oidcStateCookieMaxAge  = 10 * time.Minute
	oidcDiscoveryTimeout   = 5 * time.Second
	oidcDiscoveryBackoff   = 2 * time.Second
	errParamIdpDenied      = "idp_denied"
	errParamNotAllowed     = "not_allowed"
	errParamOidcFailed     = "oidc_failed"
	oidcLoginErrorPagePath = "/login"
)

var errOidcNotReady = errors.New("OIDC provider discovery has not completed yet")

// oidcRuntime holds the lazily-discovered provider metadata. Discovery is
// retried on demand so the server still boots when the IdP is unreachable.
type oidcRuntime struct {
	mu       sync.Mutex
	provider *oidc.Provider
	oauthCfg *oauth2.Config
	verifier *oidc.IDTokenVerifier

	endSessionEndpoint string
	retryAfter         time.Time
}

var oidcRt oidcRuntime

func (h *Handler) getOidcRuntime(ctx context.Context) (*oauth2.Config, *oidc.IDTokenVerifier, error) {
	oidcRt.mu.Lock()
	defer oidcRt.mu.Unlock()

	if oidcRt.provider != nil {
		return oidcRt.oauthCfg, oidcRt.verifier, nil
	}

	if time.Now().Before(oidcRt.retryAfter) {
		return nil, nil, errOidcNotReady
	}

	cfg := h.App.Config.Server.Oidc

	discoveryCtx, cancel := context.WithTimeout(ctx, oidcDiscoveryTimeout)
	defer cancel()

	provider, err := oidc.NewProvider(discoveryCtx, cfg.IssuerURL)
	if err != nil {
		oidcRt.retryAfter = time.Now().Add(oidcDiscoveryBackoff)
		h.App.Logger.Warn().Err(err).Str("issuer", cfg.IssuerURL).Msg("oidc: Provider discovery failed")
		return nil, nil, errOidcNotReady
	}

	var metadata struct {
		EndSessionEndpoint string `json:"end_session_endpoint"`
	}
	_ = provider.Claims(&metadata)

	oidcRt.provider = provider
	oidcRt.endSessionEndpoint = metadata.EndSessionEndpoint
	oidcRt.oauthCfg = &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  strings.TrimRight(h.App.Config.Server.ExternalURL, "/") + oidcCallbackPath,
		Scopes:       cfg.Scopes,
	}
	oidcRt.verifier = provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	h.App.Logger.Info().Str("issuer", cfg.IssuerURL).Msg("oidc: Provider discovery succeeded")

	return oidcRt.oauthCfg, oidcRt.verifier, nil
}

// ---------------------------------------------------------------------------
// Cookies
// ---------------------------------------------------------------------------

// Cookie names use the __Host- prefix (requires Secure, Path=/, no Domain) unless
// the config opts into insecure local development.
func (h *Handler) sessionCookieName() string {
	return h.App.SessionCookieName()
}

func (h *Handler) oidcStateCookieName() string {
	if h.App.Config.Server.Oidc.AllowInsecure {
		return "seanime-oidc-state"
	}
	return "__Host-seanime-oidc-state"
}

func (h *Handler) newAuthCookie(name, value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(maxAge.Seconds()),
		HttpOnly: true,
		Secure:   !h.App.Config.Server.Oidc.AllowInsecure,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *Handler) expireAuthCookie(c echo.Context, name string) {
	cookie := h.newAuthCookie(name, "", 0)
	cookie.MaxAge = -1
	c.SetCookie(cookie)
}

// ---------------------------------------------------------------------------
// Redirect validation
// ---------------------------------------------------------------------------

// safeRedirectPath only accepts same-site absolute paths, preventing open redirects.
func safeRedirectPath(p string) string {
	if strings.HasPrefix(p, "/api/") || p == "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.Contains(p, "\\") {
		return "/"
	}
	if u, err := url.Parse(p); err != nil || u.Scheme != "" || u.Host != "" {
		return "/"
	}
	return p
}

func oidcErrorRedirect(c echo.Context, errParam string) error {
	return c.Redirect(http.StatusFound, oidcLoginErrorPagePath+"?error="+url.QueryEscape(errParam))
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleOidcLogin
//
//	@summary starts the OIDC login flow.
//	@desc Redirects the browser to the configured identity provider's authorization endpoint.
//	@desc Only available when OIDC login is configured on the server.
//	@route /api/v1/auth/oidc/login [GET]
//	@returns bool
func (h *Handler) HandleOidcLogin(c echo.Context) error {
	if !h.App.IsOidcMode() {
		return h.RespondWithStatusError(c, http.StatusNotFound, errors.New("OIDC login is not configured"))
	}

	req := c.Request()
	if !oauthFlowRateLimits.allow(oauthFlowRateLimitKey(req), maxOauthFlowsPerWindow, oauthFlowWindow) {
		return h.RespondWithStatusError(c, http.StatusTooManyRequests, errTooManyAuthenticationAttempts)
	}

	oauthCfg, _, err := h.getOidcRuntime(req.Context())
	if err != nil {
		return h.RespondWithStatusError(c, http.StatusServiceUnavailable, err)
	}

	state, err := generateRandomToken(16)
	if err != nil {
		return h.RespondWithError(c, err)
	}
	nonce, err := generateRandomToken(16)
	if err != nil {
		return h.RespondWithError(c, err)
	}
	pkceVerifier := oauth2.GenerateVerifier()

	stateValues := url.Values{}
	stateValues.Set("state", state)
	stateValues.Set("nonce", nonce)
	stateValues.Set("verifier", pkceVerifier)
	stateValues.Set("redirect", safeRedirectPath(c.QueryParam("redirect")))
	c.SetCookie(h.newAuthCookie(h.oidcStateCookieName(), url.QueryEscape(stateValues.Encode()), oidcStateCookieMaxAge))

	authURL := oauthCfg.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(pkceVerifier))
	return c.Redirect(http.StatusFound, authURL)
}

// HandleOidcCallback
//
//	@summary completes the OIDC login flow.
//	@desc Exchanges the authorization code, verifies the ID token, checks the identity
//	@desc against the configured allowlist and establishes a login session cookie.
//	@route /api/v1/auth/oidc/callback [GET]
//	@returns bool
func (h *Handler) HandleOidcCallback(c echo.Context) error {
	if !h.App.IsOidcMode() {
		return h.RespondWithStatusError(c, http.StatusNotFound, errors.New("OIDC login is not configured"))
	}

	req := c.Request()
	authKey := authFailureRateLimitKey(req)
	if !oauthFlowRateLimits.allow(oauthFlowRateLimitKey(req), maxOauthFlowsPerWindow, oauthFlowWindow) {
		return h.RespondWithStatusError(c, http.StatusTooManyRequests, errTooManyAuthenticationAttempts)
	}

	oauthCfg, verifier, err := h.getOidcRuntime(req.Context())
	if err != nil {
		return h.RespondWithStatusError(c, http.StatusServiceUnavailable, err)
	}

	// The state cookie is single-use regardless of the outcome
	stateCookie, err := req.Cookie(h.oidcStateCookieName())
	h.expireAuthCookie(c, h.oidcStateCookieName())
	if err != nil || stateCookie.Value == "" {
		return oidcErrorRedirect(c, errParamOidcFailed)
	}
	rawState, err := url.QueryUnescape(stateCookie.Value)
	if err != nil {
		return oidcErrorRedirect(c, errParamOidcFailed)
	}
	stateValues, err := url.ParseQuery(rawState)
	if err != nil {
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	if errCode := c.QueryParam("error"); errCode != "" {
		h.App.Logger.Warn().Str("error", errCode).Msg("oidc: IdP returned an error")
		return oidcErrorRedirect(c, errParamIdpDenied)
	}

	if c.QueryParam("state") == "" || c.QueryParam("state") != stateValues.Get("state") {
		if !authFailureRateLimits.allow(authKey, maxAuthFailuresPerWindow, authFailureWindow) {
			return h.RespondWithStatusError(c, http.StatusTooManyRequests, errTooManyAuthenticationAttempts)
		}
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	oidcCfg := h.App.Config.Server.Oidc
	if issuer := c.QueryParam("iss"); issuer != "" && issuer != oidcCfg.IssuerURL {
		h.App.Logger.Warn().Msg("oidc: Callback came from another issuer")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	exchangeCtx, cancel := context.WithTimeout(req.Context(), 15*time.Second)
	defer cancel()
	// The IdP tokens are used once to establish identity and then discarded
	token, err := oauthCfg.Exchange(exchangeCtx, c.QueryParam("code"), oauth2.VerifierOption(stateValues.Get("verifier")))
	if err != nil {
		h.App.Logger.Warn().Err(err).Msg("oidc: Code exchange failed")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		h.App.Logger.Warn().Msg("oidc: Token response did not contain an ID token")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	idToken, err := verifier.Verify(exchangeCtx, rawIDToken)
	if err != nil {
		h.App.Logger.Warn().Err(err).Msg("oidc: ID token verification failed")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}
	if idToken.Nonce != stateValues.Get("nonce") {
		h.App.Logger.Warn().Msg("oidc: Nonce mismatch")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	var claims map[string]any
	if err := idToken.Claims(&claims); err != nil {
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	claimString := func(name string) string {
		v, _ := claims[name].(string)
		return v
	}

	if !isIssuedToClient(idToken.Audience, claimString("azp"), oidcCfg.ClientID) {
		h.App.Logger.Warn().Msg("oidc: ID token was issued to another client")
		return oidcErrorRedirect(c, errParamOidcFailed)
	}

	username := claimString(oidcCfg.UsernameClaim)
	if username == "" {
		username = claimString("email")
	}

	if !h.App.IsAllowedOidcSubject(idToken.Subject) {
		h.App.Logger.Warn().Str("sub", idToken.Subject).Str("username", username).
			Msg("oidc: Account refused; add its sub to server.oidc.allowedSubjects to admit it")
		if !authFailureRateLimits.allow(authKey, maxAuthFailuresPerWindow, authFailureWindow) {
			return h.RespondWithStatusError(c, http.StatusTooManyRequests, errTooManyAuthenticationAttempts)
		}
		return oidcErrorRedirect(c, errParamNotAllowed)
	}

	rawSessionToken, err := generateRandomToken(32)
	if err != nil {
		return h.RespondWithError(c, err)
	}

	now := time.Now()
	session := &models.ServerSession{
		TokenHash:  util.HashSHA256Hex(rawSessionToken),
		Issuer:     oidcCfg.IssuerURL,
		Subject:    idToken.Subject,
		Username:   username,
		Email:      claimString("email"),
		Picture:    claimString("picture"),
		CreatedIP:  requestClientIP(req),
		ExpiresAt:  now.Add(time.Duration(oidcCfg.SessionTTLDays) * 24 * time.Hour),
		LastSeenAt: now,
	}
	if _, err := h.App.Database.CreateServerSession(session); err != nil {
		return h.RespondWithError(c, err)
	}

	h.endPresentedSession(req)
	authFailureRateLimits.reset(authKey)
	c.SetCookie(h.newAuthCookie(h.sessionCookieName(), rawSessionToken, time.Duration(oidcCfg.SessionMaxDays)*24*time.Hour))
	h.App.Logger.Info().Str("username", username).Str("sub", idToken.Subject).Msg("oidc: Login successful")

	return c.Redirect(http.StatusFound, safeRedirectPath(stateValues.Get("redirect")))
}

type OidcLogoutResult struct {
	ProviderLogoutURL string `json:"providerLogoutUrl"`
}

// HandleOidcLogout
//
//	@summary logs out the current OIDC session.
//	@desc Deletes the server-side session, closes its event streams and expires the session cookie.
//	@desc Returns the identity provider's logout page when it has one, so that the browser can end the single sign-on session too.
//	@route /api/v1/auth/oidc/logout [POST]
//	@returns handlers.OidcLogoutResult
func (h *Handler) HandleOidcLogout(c echo.Context) error {
	if !h.App.IsOidcMode() {
		return h.RespondWithStatusError(c, http.StatusNotFound, errors.New("OIDC login is not configured"))
	}

	h.endPresentedSession(c.Request())
	h.expireAuthCookie(c, h.sessionCookieName())

	return h.RespondWithData(c, OidcLogoutResult{ProviderLogoutURL: h.providerLogoutURL(c.Request().Context())})
}

func (h *Handler) endPresentedSession(req *http.Request) {
	cookie, err := req.Cookie(h.sessionCookieName())
	if err != nil || cookie.Value == "" {
		return
	}
	session, live := h.resolveServerSession(req)
	if err := h.App.RevokeServerSession(cookie.Value); err != nil {
		h.App.Logger.Error().Err(err).Msg("oidc: Could not delete the login session")
	}
	if live {
		eventStreams.closeSession(session.ID)
	}
}

func (h *Handler) providerLogoutURL(ctx context.Context) string {
	if _, _, err := h.getOidcRuntime(ctx); err != nil {
		return ""
	}
	endpoint, err := url.Parse(oidcRt.endSessionEndpoint)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return ""
	}
	query := endpoint.Query()
	query.Set("client_id", h.App.Config.Server.Oidc.ClientID)
	query.Set("post_logout_redirect_uri", strings.TrimRight(h.App.Config.Server.ExternalURL, "/")+oidcLoginErrorPagePath)
	endpoint.RawQuery = query.Encode()
	return endpoint.String()
}

// HandleGetMediaToken
//
//	@summary mints an HMAC query token for the given endpoint path.
//	@desc While OIDC login is active, media query tokens are signed with a server-side
//	@desc secret and cannot be minted client-side; authenticated clients request them here
//	@desc (e.g. for external player URLs).
//	@route /api/v1/auth/media-token [GET]
//	@returns string
func (h *Handler) HandleGetMediaToken(c echo.Context) error {
	endpoint := c.QueryParam("endpoint")
	if endpoint == "" || !strings.HasPrefix(endpoint, "/") || strings.HasPrefix(endpoint, "//") || !core.IsMediaTokenEndpoint(endpoint) {
		return h.RespondWithStatusError(c, http.StatusBadRequest, errors.New("invalid endpoint"))
	}

	// Bind the token to the session asking for it, so signing out revokes every
	// media URL minted under that session instead of leaving them live for the rest
	// of their TTL. A caller without a session (password mode) gets an unbound token;
	// there is nothing to bind to, and it holds the signing secret anyway.
	subject := ""
	if session, ok := h.resolveServerSession(c.Request()); ok {
		subject = core.MediaTokenSessionSubject(session.ID)
	}

	token, err := h.App.GetServerHMACAuth().GenerateTokenForSubject(endpoint, subject)
	if err != nil {
		return h.RespondWithError(c, err)
	}

	return h.RespondWithData(c, token)
}

// HandleGetWebsocketTicket
//
//	@summary mints a short-lived ticket for opening the /events websocket.
//	@desc Browsers cannot set headers on a websocket upgrade, so the credential would
//	@desc otherwise have to travel in the URL, where every proxy in front of the server
//	@desc logs it. Authenticated clients exchange their credential for a minute-long
//	@desc ticket here and put that in the query string instead.
//	@route /api/v1/auth/ws-ticket [GET]
//	@returns string
func (h *Handler) HandleGetWebsocketTicket(c echo.Context) error {
	// Bind the ticket to the session asking for it, so signing out invalidates any
	// ticket still in flight. A caller without a session (password mode) gets an
	// unbound ticket; there is nothing to bind to.
	subject := ""
	if session, ok := h.resolveServerSession(c.Request()); ok {
		subject = core.MediaTokenSessionSubject(session.ID)
	}

	ticket, err := h.App.GenerateWebsocketTicket(subject)
	if err != nil {
		return h.RespondWithError(c, err)
	}

	return h.RespondWithData(c, ticket)
}

func isIssuedToClient(audience []string, authorizedParty, clientID string) bool {
	if authorizedParty != "" {
		return authorizedParty == clientID
	}
	return len(audience) == 1
}

// resolveServerSession validates the session cookie on the request; see core.App.ResolveServerSession.
func (h *Handler) resolveServerSession(req *http.Request) (*models.ServerSession, bool) {
	return h.App.ResolveServerSession(req)
}

// HandleWebSessionCheck
//
//	@summary reports whether the browser may load the web UI bundle.
//	@desc Forward-auth target for a web server that serves the UI separately from this
//	@desc binary (Caddy forward_auth, nginx auth_request). Returns 204 to allow, a redirect
//	@desc to /login for page loads without an OIDC session, and 401 otherwise. Always 204
//	@desc outside OIDC mode. Registered outside the API auth middleware, which would
//	@desc answer an unauthenticated page load with a 401 instead of the login redirect.
//	@route /api/v1/auth/session-check [GET]
//	@returns bool
func (h *Handler) HandleWebSessionCheck(c echo.Context) error {
	c.Response().Header().Set("Cache-Control", "no-store")

	status, location := h.App.WebSessionGate(c.Request())
	if location != "" {
		return c.Redirect(status, location)
	}
	return c.NoContent(status)
}
