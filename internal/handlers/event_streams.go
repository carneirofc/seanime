package handlers

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	maxClientEventBytes       = 8 << 20
	eventStreamSessionRecheck = 30 * time.Second
	eventStreamCloseTimeout   = 5 * time.Second
)

type eventStreamRegistry struct {
	mu        sync.Mutex
	bySession map[uint]map[*websocket.Conn]struct{}
}

var eventStreams = &eventStreamRegistry{bySession: make(map[uint]map[*websocket.Conn]struct{})}

func (r *eventStreamRegistry) add(sessionID uint, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bySession[sessionID] == nil {
		r.bySession[sessionID] = make(map[*websocket.Conn]struct{})
	}
	r.bySession[sessionID][conn] = struct{}{}
}

func (r *eventStreamRegistry) remove(sessionID uint, conn *websocket.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.bySession[sessionID], conn)
	if len(r.bySession[sessionID]) == 0 {
		delete(r.bySession, sessionID)
	}
}

func (r *eventStreamRegistry) closeSession(sessionID uint) {
	r.mu.Lock()
	conns := r.bySession[sessionID]
	delete(r.bySession, sessionID)
	r.mu.Unlock()
	for conn := range conns {
		closeUnauthorizedStream(conn)
	}
}

func closeUnauthorizedStream(conn *websocket.Conn) {
	message := websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "session ended")
	_ = conn.WriteControl(websocket.CloseMessage, message, time.Now().Add(eventStreamCloseTimeout))
	_ = conn.Close()
}

func (h *Handler) bindEventStream(sessionID uint, conn *websocket.Conn) (release func()) {
	eventStreams.add(sessionID, conn)
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(eventStreamSessionRecheck)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if !h.App.IsServerSessionLive(sessionID) {
					closeUnauthorizedStream(conn)
					return
				}
			}
		}
	}()
	return func() {
		close(done)
		eventStreams.remove(sessionID, conn)
	}
}
