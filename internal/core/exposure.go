package core

import (
	"errors"
	"net/netip"
	"net/url"
	"seanime/internal/security"
	"slices"
	"strings"
)

const (
	minTrustedProxyBitsIPv4 = 8
	minTrustedProxyBitsIPv6 = 16
)

func validateExposure(cfg *Config) error {
	server := cfg.Server
	if server.SecureMode != "" && security.NormalizeMode(server.SecureMode) == security.SecureModeDefault {
		return errInvalidConfigValue("server.secureMode", "must be one of lax, hardened, strict")
	}
	for _, entry := range server.TrustedProxies {
		if err := validateTrustedProxy(entry); err != nil {
			return wrapInvalidConfigValue("server.trustedProxies", err)
		}
	}

	if !cfg.IsOidcMode() {
		return validateExposureWithoutLogin(cfg)
	}
	return validateExposureWithLogin(cfg)
}

func validateExposureWithoutLogin(cfg *Config) error {
	if cfg.Server.ExternalURL != "" {
		return errInvalidConfigValue("server.externalURL", "publishes the server, so [server.oidc] must be configured too")
	}
	if !isLoopbackHost(cfg.Server.Host) && !cfg.Server.TrustedNetwork {
		return errInvalidConfigValue("server.host", "accepts connections from other machines, so [server.oidc] must be configured too; "+
			"on a private network that only you control, set server.trustedNetwork = true instead")
	}
	return nil
}

func validateExposureWithLogin(cfg *Config) error {
	server := cfg.Server
	oidc := server.Oidc

	external, err := parseOriginURL(server.ExternalURL)
	if err != nil {
		return wrapInvalidConfigValue("server.externalURL", err)
	}
	issuer, err := url.Parse(oidc.IssuerURL)
	if err != nil || issuer.Host == "" {
		return errInvalidConfigValue("server.oidc.issuerURL", "must be an absolute URL")
	}

	if len(oidc.AllowedSubjects) == 0 || slices.Contains(oidc.AllowedSubjects, "") {
		return errInvalidConfigValue("server.oidc.allowedSubjects", "must list the `sub` claim of every account to admit; "+
			"allowedUsernames admits nobody, because a username can change hands at the identity provider")
	}
	if oidc.SessionTTLDays <= 0 {
		return errInvalidConfigValue("server.oidc.sessionTTLDays", "must be positive")
	}
	if oidc.SessionMaxDays < oidc.SessionTTLDays {
		return errInvalidConfigValue("server.oidc.sessionMaxDays", "cannot be lower than sessionTTLDays")
	}
	if security.NormalizeMode(server.SecureMode) == security.SecureModeLax {
		return errInvalidConfigValue("server.secureMode", "cannot be lax while OIDC login is enabled")
	}
	if slices.ContainsFunc(server.Capabilities, func(entry string) bool { return strings.EqualFold(strings.TrimSpace(entry), "all") }) {
		return errInvalidConfigValue("server.capabilities", "cannot be \"all\" while OIDC login is enabled; list the capabilities this server needs")
	}

	if oidc.AllowInsecure {
		if !isLoopbackHost(external.Hostname()) {
			return errInvalidConfigValue("server.oidc.allowInsecure", "is for local development and needs a server.externalURL on localhost")
		}
		return nil
	}

	if external.Scheme != "https" {
		return errInvalidConfigValue("server.externalURL", "must use https:// when OIDC login is enabled (set server.oidc.allowInsecure for local development)")
	}
	if issuer.Scheme != "https" {
		return errInvalidConfigValue("server.oidc.issuerURL", "must use https:// (set server.oidc.allowInsecure for local development)")
	}
	if len(server.TrustedProxies) == 0 {
		return errInvalidConfigValue("server.trustedProxies", "must name every reverse proxy in front of the server, "+
			"or all clients share one address for rate limiting (set server.oidc.allowInsecure for local development)")
	}
	return nil
}

func parseOriginURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, errors.New("must be set when OIDC login is enabled (used to derive the redirect URI)")
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return nil, errors.New("must be an http(s) URL")
	}
	if strings.Trim(parsed.Path, "/") != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.User != nil {
		return nil, errors.New("must be an origin without a path, query or credentials")
	}
	return parsed, nil
}

func validateTrustedProxy(entry string) error {
	entry = strings.TrimSpace(entry)
	if _, err := netip.ParseAddr(entry); err == nil {
		return nil
	}
	prefix, err := netip.ParsePrefix(entry)
	if err != nil {
		return errors.New("must contain IP addresses or CIDR ranges, not " + entry)
	}
	minBits := minTrustedProxyBitsIPv4
	if prefix.Addr().Is6() {
		minBits = minTrustedProxyBitsIPv6
	}
	if prefix.Bits() < minBits {
		return errors.New("range " + entry + " is too wide: every client inside it can forge its address")
	}
	return nil
}

func isLoopbackHost(host string) bool {
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.Unmap().IsLoopback()
}
