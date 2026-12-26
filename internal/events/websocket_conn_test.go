package events

import (
	"net/http"
	"net/http/httptest"
	"seanime/internal/util"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func connectClient(t *testing.T, manager *WSEventManager, id string) (client *websocket.Conn, server *websocket.Conn) {
	t.Helper()
	accepted := make(chan *websocket.Conn, 1)
	upgrader := websocket.Upgrader{WriteBufferSize: 1024}
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		manager.AddConn(id, conn)
		accepted <- conn
	}))
	t.Cleanup(httpServer.Close)
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return client, <-accepted
}

func TestStalledClientDoesNotHoldUpTheOthers(t *testing.T) {
	previous := writeTimeout
	writeTimeout = 200 * time.Millisecond
	t.Cleanup(func() { writeTimeout = previous })
	manager := NewWSEventManager(util.NewLogger())
	connectClient(t, manager, "stalled")
	reader, _ := connectClient(t, manager, "reader")
	go func() {
		for {
			if _, _, err := reader.ReadMessage(); err != nil {
				return
			}
		}
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		payload := strings.Repeat("x", 1<<20)
		for range 20 {
			manager.SendEvent("test", payload)
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a client that reads nothing blocks every event")
	}
}

func TestClosingOneTabKeepsTheOtherWithTheSameID(t *testing.T) {
	manager := NewWSEventManager(util.NewLogger())
	_, first := connectClient(t, manager, "same")
	_, second := connectClient(t, manager, "same")

	manager.RemoveConn(second)
	require.Len(t, manager.Conns, 1)
	require.Same(t, first, manager.Conns[0].Conn)
}

func TestConnectionsChangeConcurrently(t *testing.T) {
	manager := NewWSEventManager(util.NewLogger())
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			conn := &websocket.Conn{}
			manager.AddConn("client", conn)
			manager.GetClientIds()
			manager.RemoveConn(conn)
		})
	}
	wg.Wait()
	require.Empty(t, manager.Conns)
}
