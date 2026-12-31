package nakama

import (
	"io"
	"net/http"
	"net/http/httptest"
	"seanime/internal/constants"
	"seanime/internal/database/models"
	"seanime/internal/events"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func dialTestHost(t *testing.T, headers http.Header) (*http.Response, error) {
	t.Helper()
	logger := zerolog.Nop()
	manager := NewManager(&NewManagerOptions{Logger: &logger, WSEventManager: events.NewMockWSEventManager(&logger)})
	manager.settings = &models.NakamaSettings{Enabled: true, IsHost: true}
	manager.connectionMode = ConnectionModeDirect
	server := httptest.NewServer(http.HandlerFunc(manager.HandlePeerConnection))
	t.Cleanup(server.Close)

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), headers)
	if err == nil {
		t.Cleanup(func() { _ = conn.Close() })
	}
	return resp, err
}

// A refused peer has to get the reason. After the upgrade it would get an open connection
// that never answers.
func TestHostRefusesPeerBeforeTheUpgrade(t *testing.T) {
	for name, tt := range map[string]struct{ peerID, version, reason string }{
		"no peer ID":    {"", constants.UpstreamVersion, "Missing PeerID header"},
		"other version": {"peer", "0.0.1", "Server version mismatch"},
	} {
		t.Run(name, func(t *testing.T) {
			headers := http.Header{}
			headers.Set("X-Seanime-Nakama-Peer-Id", tt.peerID)
			headers.Set("X-Seanime-Nakama-Server-Version", tt.version)
			resp, err := dialTestHost(t, headers)
			require.ErrorIs(t, err, websocket.ErrBadHandshake)
			require.Equal(t, http.StatusBadRequest, resp.StatusCode)
			body, _ := io.ReadAll(resp.Body)
			require.Contains(t, string(body), tt.reason)
		})
	}
}
