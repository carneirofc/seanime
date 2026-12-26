//go:build e2e

package e2e

import (
	"context"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type environment struct {
	seanime  *seanimeServer
	keycloak *keycloak
	browsers int
}

type seanimeServer struct {
	owner   *testing.T
	proxy   *httptest.Server
	binary  string
	dataDir string
	port    int
	env     []string
	command *exec.Cmd
}

func newEnvironment(t *testing.T) *environment {
	t.Helper()
	seanimeBackend, seanimeProxy := newTLSProxy(t)
	keycloakBackend, keycloakProxy := newTLSProxy(t)

	idp := startKeycloak(t, keycloakProxy, keycloakBackend, seanimeProxy.URL)
	server := &seanimeServer{
		owner:   t,
		proxy:   seanimeProxy,
		binary:  buildServer(t),
		dataDir: t.TempDir(),
		port:    freePort(t),
	}
	seanimeBackend.set(fmt.Sprintf("http://127.0.0.1:%d", server.port))

	certificates := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(certificates, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: keycloakProxy.Certificate().Raw}), 0o600))
	server.env = append(os.Environ(), "SSL_CERT_FILE="+certificates, "SEANIME_OIDC_CLIENT_SECRET="+idp.clientSecret)
	server.writeConfig(t, idp)
	server.start(t)
	return &environment{seanime: server, keycloak: idp}
}

type proxyBackend struct{ target *url.URL }

func (b *proxyBackend) set(raw string) {
	target, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	b.target = target
}

func newTLSProxy(t *testing.T) (*proxyBackend, *httptest.Server) {
	t.Helper()
	backend := &proxyBackend{}
	server := httptest.NewTLSServer(&httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(backend.target)
			r.Out.Host = r.In.Host
			r.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) { w.WriteHeader(http.StatusBadGateway) },
	})
	t.Cleanup(server.Close)
	return backend, server
}

func buildServer(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(root, "web", "index.html"), "build the web UI first: pnpm run build:web && pnpm run build:embed")
	binary := filepath.Join(t.TempDir(), "seanime")
	build := exec.CommandContext(t.Context(), "go", "build", "-tags=nosystray", "-o", binary, ".")
	build.Dir = root
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	output, err := build.CombinedOutput()
	require.NoError(t, err, string(output))
	return binary
}

func (s *seanimeServer) writeConfig(t *testing.T, idp *keycloak) {
	t.Helper()
	config := fmt.Sprintf(`
[server]
host = "127.0.0.1"
port = %d
externalurl = %q
trustedproxies = ["127.0.0.1/32"]

[server.oidc]
issuerurl = %q
clientid = %q
allowedsubjects = [%q]
providername = "Test provider"
`, s.port, s.proxy.URL, idp.issuer(), idp.clientID, idp.allowed.id)
	require.NoError(t, os.WriteFile(filepath.Join(s.dataDir, "config.toml"), []byte(config), 0o600))
}

func (s *seanimeServer) start(t *testing.T) {
	t.Helper()
	logFile, err := os.CreateTemp(s.owner.TempDir(), "seanime-*.log")
	require.NoError(t, err)
	s.command = exec.Command(s.binary, "--datadir", s.dataDir)
	s.command.Env = s.env
	s.command.Stdout, s.command.Stderr = logFile, logFile
	require.NoError(t, s.command.Start())
	s.owner.Cleanup(func() {
		s.stop()
		_ = logFile.Close()
		if s.owner.Failed() {
			log, _ := os.ReadFile(logFile.Name())
			s.owner.Logf("server log:\n%s", log[max(0, len(log)-8000):])
		}
	})
	waitUntilOK(t, s.proxy.Client(), s.proxy.URL+"/api/v1/status", 60*time.Second)
}

func (s *seanimeServer) stop() {
	if s.command == nil {
		return
	}
	_ = s.command.Process.Signal(syscall.SIGTERM)
	exited := make(chan struct{})
	go func() {
		_ = s.command.Wait()
		close(exited)
	}()
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		_ = s.command.Process.Kill()
		<-exited
	}
	s.command = nil
}

func waitUntilOK(t *testing.T, client *http.Client, target string, timeout time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		require.NoError(t, err)
		if res, err := client.Do(req); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s did not answer within %s", target, timeout)
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	listener := httptest.NewServer(http.NotFoundHandler())
	defer listener.Close()
	address, err := url.Parse(listener.URL)
	require.NoError(t, err)
	var port int
	_, err = fmt.Sscan(address.Port(), &port)
	require.NoError(t, err)
	return port
}

func randomSecret() string { return rand.Text() }
