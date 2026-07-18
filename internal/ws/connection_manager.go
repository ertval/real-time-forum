package ws

import (
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
)

// client wraps a websocket connection with a dedicated send channel so that
// all writes to the connection are serialized through a single goroutine.
// Username is resolved once at upgrade time and reused for every outbound
// dm.message — avoids a DB round-trip per send on the chat hot path.
type Client struct {
	Conn     *websocket.Conn
	Send     chan []byte
	Username string
}

func NewClient(conn *websocket.Conn) *Client {
	return &Client{
		Conn: conn,
		Send: make(chan []byte, 64),
	}
}

type Hub struct {
	mu sync.RWMutex

	connections map[int64]map[*Client]bool
}

func NewHub() *Hub {
	return &Hub{
		connections: make(map[int64]map[*Client]bool),
	}
}

// Add registers a new client for the given user. Returns the client and whether
// this is the user's first connection.
func (h *Hub) Add(userID int64, conn *websocket.Conn) (*Client, bool) {
	c := NewClient(conn)

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[userID] == nil {
		h.connections[userID] = make(map[*Client]bool)
	}

	firstConnection := len(h.connections[userID]) == 0
	h.connections[userID][c] = true

	return c, firstConnection
}

// Remove unregisters a client. Deletes the user entry when the last connection
// closes so that IsUserOnline never reports stale disconnected users. Returns the
// number of remaining connections for the user.
func (h *Hub) Remove(userID int64, c *Client) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.connections[userID] == nil {
		return 0
	}

	delete(h.connections[userID], c)
	remaining := len(h.connections[userID])

	if remaining == 0 {
		delete(h.connections, userID)
	}

	return remaining
}

func (h *Hub) IsUserOnline(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections[userID]) > 0
}

// BroadcastPresenceUpdate enqueues a presence.update message for every connected
// client via their send channels — never writes to connections directly.
func (h *Hub) BroadcastPresenceUpdate(userID int64, isOnline bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	msg := WSMessage{
		Type: "presence.update",
		Payload: json.RawMessage(
			`{"user_id":` + int64ToJSON(userID) + `,"is_online":` + boolToJSON(isOnline) + `}`,
		),
	}
	data, _ := json.Marshal(msg)

	for _, clients := range h.connections {
		for c := range clients {
			select {
			case c.Send <- data:
			default:
				// slow client — drop rather than block
			}
		}
	}
}

// SendToUser enqueues data for every connection belonging to the given user.
// The read lock is held for the entire iteration because the channel sends are
// non-blocking (select/default), making it safe to hold a read lock here — and
// necessary to prevent a concurrent Remove from mutating the clients map while
// we iterate it.
func (h *Hub) SendToUser(userID int64, data []byte) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients := h.connections[userID]
	if len(clients) == 0 {
		return ErrUserOffline
	}

	for c := range clients {
		select {
		case c.Send <- data:
		default:
		}
	}
	return nil
}

// SendSnapshotToClient enqueues a presence.snapshot to a single client.
// Call this immediately after Add so the connecting client learns who is online.
// Using the Client directly (rather than a userID) ensures only the new
// connection receives the snapshot — not any existing tabs for the same user.
func (h *Hub) SendSnapshotToClient(c *Client) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	users := make([]json.RawMessage, 0, len(h.connections))
	for uid := range h.connections {
		users = append(users, json.RawMessage(
			`{"user_id":`+int64ToJSON(uid)+`,"is_online":true}`,
		))
	}

	payload, _ := json.Marshal(map[string]any{"users": users})
	msg := WSMessage{
		Type:    "presence.snapshot",
		Payload: payload,
	}
	data, _ := json.Marshal(msg)

	select {
	case c.Send <- data:
	default:
	}
}

type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

var ErrUserOffline = fmt.Errorf("user offline")

func int64ToJSON(v int64) string {
	return strconv.FormatInt(v, 10)
}

func boolToJSON(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
