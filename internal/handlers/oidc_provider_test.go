package handlers

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	fakeProviderClientID     = "seanime"
	fakeProviderClientSecret = "fake-provider-client-secret"
	fakeProviderKeyID        = "fake-key"
)

type fakeProviderGrant struct {
	challenge   string
	nonce       string
	redirectURI string
	account     map[string]any
}

type fakeOidcProvider struct {
	server *httptest.Server
	key    *rsa.PrivateKey

	mu          sync.Mutex
	account     map[string]any
	overrides   map[string]any
	signingAlg  string
	grants      map[string]fakeProviderGrant
	unavailable bool
	endSession  bool
}

func newFakeOidcProvider(t *testing.T) *fakeOidcProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	provider := &fakeOidcProvider{
		key:        key,
		signingAlg: "RS256",
		grants:     map[string]fakeProviderGrant{},
		endSession: true,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", provider.discovery)
	mux.HandleFunc("GET /jwks", provider.jwks)
	mux.HandleFunc("GET /authorize", provider.authorize)
	mux.HandleFunc("POST /token", provider.token)
	provider.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provider.mu.Lock()
		unavailable := provider.unavailable
		provider.mu.Unlock()
		if unavailable {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(provider.server.Close)
	return provider
}

func (p *fakeOidcProvider) configure(change func(p *fakeOidcProvider)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	change(p)
}

func (p *fakeOidcProvider) signInAs(claims map[string]any) {
	p.configure(func(p *fakeOidcProvider) { p.account = claims })
}

func (p *fakeOidcProvider) overrideClaims(claims map[string]any) {
	p.configure(func(p *fakeOidcProvider) { p.overrides = claims })
}

func (p *fakeOidcProvider) discovery(w http.ResponseWriter, _ *http.Request) {
	document := map[string]any{
		"issuer":                                p.server.URL,
		"authorization_endpoint":                p.server.URL + "/authorize",
		"token_endpoint":                        p.server.URL + "/token",
		"jwks_uri":                              p.server.URL + "/jwks",
		"id_token_signing_alg_values_supported": []string{"RS256", "HS256", "none"},
	}
	p.mu.Lock()
	if p.endSession {
		document["end_session_endpoint"] = p.server.URL + "/logout"
	}
	p.mu.Unlock()
	writeFakeProviderJSON(w, document)
}

func (p *fakeOidcProvider) jwks(w http.ResponseWriter, _ *http.Request) {
	writeFakeProviderJSON(w, map[string]any{"keys": []map[string]any{{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": fakeProviderKeyID,
		"n":   base64.RawURLEncoding.EncodeToString(p.key.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(p.key.E)).Bytes()),
	}}})
}

func (p *fakeOidcProvider) authorize(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if query.Get("code_challenge_method") != "S256" || query.Get("code_challenge") == "" {
		http.Error(w, "PKCE S256 is required", http.StatusBadRequest)
		return
	}
	code := rand.Text()
	p.mu.Lock()
	p.grants[code] = fakeProviderGrant{
		challenge:   query.Get("code_challenge"),
		nonce:       query.Get("nonce"),
		redirectURI: query.Get("redirect_uri"),
		account:     p.account,
	}
	p.mu.Unlock()

	callback := url.Values{"code": {code}, "state": {query.Get("state")}, "iss": {p.server.URL}}
	http.Redirect(w, r, query.Get("redirect_uri")+"?"+callback.Encode(), http.StatusFound)
}

func (p *fakeOidcProvider) token(w http.ResponseWriter, r *http.Request) {
	clientID, clientSecret, ok := r.BasicAuth()
	if !ok {
		clientID, clientSecret = r.FormValue("client_id"), r.FormValue("client_secret")
	}
	if clientID != fakeProviderClientID || clientSecret != fakeProviderClientSecret {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	code := r.FormValue("code")
	grant, ok := p.grants[code]
	delete(p.grants, code)
	digest := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	if !ok || grant.redirectURI != r.FormValue("redirect_uri") ||
		grant.challenge != base64.RawURLEncoding.EncodeToString(digest[:]) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
		return
	}

	claims := map[string]any{
		"iss":   p.server.URL,
		"aud":   fakeProviderClientID,
		"nonce": grant.nonce,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(5 * time.Minute).Unix(),
	}
	for name, value := range grant.account {
		claims[name] = value
	}
	for name, value := range p.overrides {
		claims[name] = value
	}
	writeFakeProviderJSON(w, map[string]any{
		"access_token": rand.Text(),
		"token_type":   "Bearer",
		"expires_in":   300,
		"id_token":     p.sign(claims),
	})
}

func (p *fakeOidcProvider) sign(claims map[string]any) string {
	header, _ := json.Marshal(map[string]string{"alg": p.signingAlg, "kid": fakeProviderKeyID, "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	signed := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	if p.signingAlg == "none" {
		return signed + "."
	}
	digest := sha256.Sum256([]byte(signed))
	signature, _ := rsa.SignPKCS1v15(rand.Reader, p.key, crypto.SHA256, digest[:])
	return signed + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func writeFakeProviderJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}
