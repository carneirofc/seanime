package nakama

import (
	"net/http"
	"net/http/httptest"
	"seanime/internal/database/models"
	"seanime/internal/events"
	"seanime/internal/security"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestHostMessageCannotCrashThePeer(t *testing.T) {
	logger := zerolog.Nop()
	manager := NewManager(&NewManagerOptions{Logger: &logger, WSEventManager: events.NewMockWSEventManager(&logger)})
	manager.settings = &models.NakamaSettings{Enabled: true}
	manager.hostConnection = &HostConnection{PeerId: "peer", Authenticated: true}

	for name, payload := range map[string]any{
		"participant is null": map[string]any{"session": map[string]any{
			"participants":     map[string]any{"peer": nil},
			"currentMediaInfo": map[string]any{"mediaId": 1},
		}},
		"everything is null": nil,
	} {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				_ = manager.handleMessage(&Message{Type: MessageTypeWatchPartyStateChanged, Payload: payload}, "host")
			})
		})
	}
}

func TestPeerDoesNotDialPrivateHostInStrictMode(t *testing.T) {
	security.SetSecureMode(security.SecureModeStrict)
	t.Cleanup(func() { security.SetSecureMode("") })
	var contacts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { contacts.Add(1) }))
	t.Cleanup(server.Close)

	logger := zerolog.Nop()
	manager := NewManager(&NewManagerOptions{Logger: &logger, WSEventManager: events.NewMockWSEventManager(&logger)})
	manager.settings = &models.NakamaSettings{Enabled: true, RemoteServerURL: server.URL, RemoteServerPassword: "password"}

	require.Error(t, manager.attemptHostConnection(t.Context()))
	_, err := manager.reqClient.R().Get(server.URL)
	require.Error(t, err)
	time.Sleep(50 * time.Millisecond)
	require.Zero(t, contacts.Load())
}
