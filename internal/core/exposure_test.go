package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func publicTestConfig() *Config {
	cfg := &Config{}
	cfg.Server.Host = "0.0.0.0"
	cfg.Server.ExternalURL = "https://seanime.example.com"
	cfg.Server.TrustedProxies = []string{"10.42.0.0/16"}
	cfg.Server.Oidc.IssuerURL = "https://idp.example.com/realms/home"
	cfg.Server.Oidc.ClientID = "seanime"
	cfg.Server.Oidc.ClientSecret = "test-client-secret"
	cfg.Server.Oidc.AllowedSubjects = []string{"11111111-1111-4111-8111-111111111111"}
	cfg.Server.Oidc.SessionTTLDays = 7
	cfg.Server.Oidc.SessionMaxDays = 30
	return cfg
}

func TestExposureRefusesUnsafePublicConfig(t *testing.T) {
	require.NoError(t, validateExposure(publicTestConfig()))

	for name, change := range map[string]func(cfg *Config){
		"no login":                  func(cfg *Config) { cfg.Server.Oidc.IssuerURL = "" },
		"no login, trusted network": func(cfg *Config) { cfg.Server.Oidc.IssuerURL = ""; cfg.Server.TrustedNetwork = true },
		"no allowed subject":        func(cfg *Config) { cfg.Server.Oidc.AllowedSubjects = nil },
		"empty allowed subject":     func(cfg *Config) { cfg.Server.Oidc.AllowedSubjects = []string{""} },
		"username allowlist only": func(cfg *Config) {
			cfg.Server.Oidc.AllowedSubjects = nil
			cfg.Server.Oidc.AllowedUsernames = []string{"alice"}
		},
		"plaintext external URL":      func(cfg *Config) { cfg.Server.ExternalURL = "http://seanime.example.com" },
		"external URL with a path":    func(cfg *Config) { cfg.Server.ExternalURL = "https://example.com/seanime" },
		"no external URL":             func(cfg *Config) { cfg.Server.ExternalURL = "" },
		"plaintext issuer":            func(cfg *Config) { cfg.Server.Oidc.IssuerURL = "http://idp.example.com" },
		"relative issuer":             func(cfg *Config) { cfg.Server.Oidc.IssuerURL = "idp.example.com" },
		"insecure development switch": func(cfg *Config) { cfg.Server.Oidc.AllowInsecure = true },
		"no trusted proxy":            func(cfg *Config) { cfg.Server.TrustedProxies = nil },
		"every address is a proxy":    func(cfg *Config) { cfg.Server.TrustedProxies = []string{"0.0.0.0/0"} },
		"every IPv6 is a proxy":       func(cfg *Config) { cfg.Server.TrustedProxies = []string{"10.42.0.0/16", "::/0"} },
		"proxy by name":               func(cfg *Config) { cfg.Server.TrustedProxies = []string{"traefik"} },
		"lax mode":                    func(cfg *Config) { cfg.Server.SecureMode = "lax" },
		"mistyped mode":               func(cfg *Config) { cfg.Server.SecureMode = "srtict" },
		"every capability":            func(cfg *Config) { cfg.Server.Capabilities = []string{"All"} },
		"sessions that never end":     func(cfg *Config) { cfg.Server.Oidc.SessionTTLDays = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := publicTestConfig()
			change(cfg)
			require.Error(t, validateExposure(cfg))
		})
	}
}

func TestExposureWithoutLogin(t *testing.T) {
	for name, tc := range map[string]struct {
		host    string
		trusted bool
		allowed bool
	}{
		"loopback":           {"127.0.0.1", false, true},
		"IPv6 loopback":      {"::1", false, true},
		"localhost":          {"localhost", false, true},
		"every interface":    {"0.0.0.0", false, false},
		"every IPv6":         {"::", false, false},
		"LAN address":        {"192.168.1.20", false, false},
		"hostname":           {"seanime.lan", false, false},
		"LAN, acknowledged":  {"0.0.0.0", true, true},
		"loopback lookalike": {"localhost.example.com", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := &Config{}
			cfg.Server.Host = tc.host
			cfg.Server.TrustedNetwork = tc.trusted
			if tc.allowed {
				require.NoError(t, validateExposure(cfg))
			} else {
				require.Error(t, validateExposure(cfg))
			}
		})
	}
}

func TestExposureAllowsInsecureLoginOnLocalhostOnly(t *testing.T) {
	cfg := publicTestConfig()
	cfg.Server.Oidc.AllowInsecure = true
	cfg.Server.ExternalURL = "http://localhost:43211"
	cfg.Server.Oidc.IssuerURL = "http://localhost:8080/realms/home"
	cfg.Server.TrustedProxies = nil
	require.NoError(t, validateExposure(cfg))
}

func loadTestConfig(t *testing.T, content string, mode os.FileMode) (cfg *Config, configPath string, err error) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	unsetenv(t, "SEANIME_SERVER_HOST")
	unsetenv(t, "SEANIME_SERVER_PORT")
	dataDir := t.TempDir()
	configPath = filepath.Join(dataDir, "config.toml")
	require.NoError(t, os.WriteFile(configPath, []byte(content), mode))
	logger := zerolog.Nop()
	cfg, err = NewConfig(&ConfigOptions{Flags: SeanimeFlags{DataDir: dataDir}}, &logger)
	return cfg, configPath, err
}

const publicTestConfigFile = `
[server]
host = "0.0.0.0"
externalurl = "https://seanime.example.com"
trustedproxies = ["10.42.0.0/16"]

[server.oidc]
issuerurl = "https://idp.example.com/realms/home"
clientid = "seanime"
clientsecret = "stale-secret-from-an-old-version"
allowedsubjects = ["11111111-1111-4111-8111-111111111111"]
`

func TestSecretsFromTheEnvironmentStayOutOfTheConfigFile(t *testing.T) {
	t.Setenv("SEANIME_OIDC_CLIENT_SECRET", "client-secret-from-env")
	t.Setenv("SEANIME_STEALTH_TOKEN", "stealth-token-from-env")

	cfg, configPath, err := loadTestConfig(t, publicTestConfigFile, 0600)
	require.NoError(t, err)
	require.Equal(t, "client-secret-from-env", cfg.Server.Oidc.ClientSecret)
	require.Equal(t, "stealth-token-from-env", cfg.Stealth.Token)

	written, err := os.ReadFile(configPath)
	require.NoError(t, err)
	for _, secret := range []string{"client-secret-from-env", "stealth-token-from-env", "stale-secret-from-an-old-version"} {
		require.False(t, strings.Contains(string(written), secret), "%s was written to config.toml", secret)
	}
}

func TestReadOnlyConfigFileIsEnough(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes")
	}
	cfg, _, err := loadTestConfig(t, publicTestConfigFile, 0400)
	require.NoError(t, err)
	require.Equal(t, "https://seanime.example.com", cfg.Server.ExternalURL)
}

func TestServerRefusesToStartPublishedWithoutLogin(t *testing.T) {
	_, _, err := loadTestConfig(t, "[server]\nhost = \"0.0.0.0\"\n", 0600)
	require.ErrorContains(t, err, "server.oidc")
}
