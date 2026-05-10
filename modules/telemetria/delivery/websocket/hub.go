// Package websocket implements the real-time GPS broadcast hub.
// Conductors POST telemetría via HTTP; the use case calls Publish which fans
// out the JSON payload to every subscribed WebSocket client in that jornada.
package websocket

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
	maxMsgSize = 512 * 1024
)

type message struct {
	jornadaID int
	data      []byte
}

// Hub manages per-jornada subscriber channels and broadcasts messages.
type Hub struct {
	mu    sync.RWMutex
	rooms map[int]map[chan []byte]bool
	pub   chan message
}

func NewHub() *Hub {
	h := &Hub{
		rooms: make(map[int]map[chan []byte]bool),
		pub:   make(chan message, 256),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for m := range h.pub {
		h.mu.RLock()
		for ch := range h.rooms[m.jornadaID] {
			select {
			case ch <- m.data:
			default:
			}
		}
		h.mu.RUnlock()
	}
}

// Publish satisfies application.Publisher — called after telemetría is persisted.
func (h *Hub) Publish(jornadaID int, data []byte) {
	h.pub <- message{jornadaID: jornadaID, data: data}
}

// ServeWS registers the connection as a subscriber for the given jornada,
// sends GPS updates until the client disconnects, then cleans up.
func (h *Hub) ServeWS(jornadaID int, conn *websocket.Conn) {
	send := make(chan []byte, 16)

	h.mu.Lock()
	if h.rooms[jornadaID] == nil {
		h.rooms[jornadaID] = make(map[chan []byte]bool)
	}
	h.rooms[jornadaID][send] = true
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.rooms[jornadaID], send)
		if len(h.rooms[jornadaID]) == 0 {
			delete(h.rooms, jornadaID)
		}
		h.mu.Unlock()
		close(send)
		conn.Close()
	}()

	conn.SetReadLimit(maxMsgSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	go func() {
		for {
			select {
			case msg, ok := <-send:
				conn.SetWriteDeadline(time.Now().Add(writeWait))
				if !ok {
					conn.WriteMessage(websocket.CloseMessage, []byte{})
					return
				}
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					return
				}
			case <-ticker.C:
				conn.SetWriteDeadline(time.Now().Add(writeWait))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}
