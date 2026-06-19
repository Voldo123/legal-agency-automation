package ws

import (
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

func jsonMarshalWS(t string, payload any) ([]byte, error) {
	return json.Marshal(map[string]any{"type": t, "payload": payload})
}

type Hub struct {
	mu    sync.RWMutex
	subs  map[int64]map[*websocket.Conn]struct{}
}

func NewHub() *Hub {
	return &Hub{subs: make(map[int64]map[*websocket.Conn]struct{})}
}

func (h *Hub) Register(userID int64, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.subs[userID]
	if m == nil {
		m = make(map[*websocket.Conn]struct{})
		h.subs[userID] = m
	}
	m[c] = struct{}{}
}

func (h *Hub) Unregister(userID int64, c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m := h.subs[userID]; m != nil {
		delete(m, c)
		if len(m) == 0 {
			delete(h.subs, userID)
		}
	}
}

func (h *Hub) SendToUser(userID int64, msgType string, payload any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	m := h.subs[userID]
	if m == nil {
		return
	}
	out, err := jsonMarshalWS(msgType, payload)
	if err != nil {
		return
	}
	for conn := range m {
		_ = conn.WriteMessage(websocket.TextMessage, out)
	}
}
