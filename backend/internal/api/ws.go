package api

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"guidelocal/backend/internal/orchestrator"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Localhost development origins allowed
		return true
	},
}

func (s *Server) handleSessionWebSocket(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "session id is required")
		return
	}

	detail, err := s.orch.GetSessionDetail(sessionID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	sub := s.orch.Subscribe(sessionID)
	defer s.orch.Unsubscribe(sessionID, sub)

	// Send initial status snapshot on connection
	_ = conn.WriteJSON(orchestrator.WSMessage{
		Type:      "status",
		SessionID: sessionID,
		Timestamp: time.Now().UTC(),
		Payload: map[string]interface{}{
			"state":     "idle",
			"mode":      detail.Session.Mode,
			"status":    detail.Session.Status,
			"goal":      detail.Session.Goal,
			"telemetry": detail.Telemetry,
		},
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		case msg, ok := <-sub:
			if !ok {
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
		}
	}
}
