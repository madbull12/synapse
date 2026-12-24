package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type MessagePayload struct {
	ChannelID string      `json:"channel_id"`
	Event     string      `json:"event"`
	Data      interface{} `json:"data"`
}

type Client struct {
	Hub       *Hub
	Conn      *websocket.Conn
	Send      chan []byte
	UserID    string
	ChannelID string
}

type Hub struct {
	Rooms     map[string]map[*Client]bool
	Broadcast chan MessagePayload
	pending   map[*Client]bool
	Mu        sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		Rooms:     make(map[string]map[*Client]bool),
		Broadcast: make(chan MessagePayload),
		pending:   make(map[*Client]bool),
	}
}

// BeginJoin tracks a handshake before the database check. Pending clients receive no messages.
func (h *Hub) BeginJoin(userID, channelID string) *Client {
	c := &Client{Hub: h, UserID: userID, ChannelID: channelID}
	h.Mu.Lock()
	h.pending[c] = true
	h.Mu.Unlock()
	return c
}

func (c *Client) CancelJoin() {
	c.Hub.Mu.Lock()
	delete(c.Hub.pending, c)
	c.Hub.Mu.Unlock()
}

func (h *Hub) register(c *Client) bool {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	if !h.pending[c] {
		return false
	}
	delete(h.pending, c)
	if h.Rooms[c.ChannelID] == nil {
		h.Rooms[c.ChannelID] = make(map[*Client]bool)
	}
	h.Rooms[c.ChannelID][c] = true
	return true
}

// Caller holds Mu. ReadPump may unregister a client already removed by revocation.
func (h *Hub) remove(c *Client) {
	room := h.Rooms[c.ChannelID]
	if !room[c] {
		return
	}
	delete(room, c)
	close(c.Send)
	if len(room) == 0 {
		delete(h.Rooms, c.ChannelID)
	}
}

func (h *Hub) RevokeChannels(userID uuid.UUID, channelIDs []uuid.UUID) {
	user := userID.String()
	rooms := make(map[string]bool, len(channelIDs))
	for _, id := range channelIDs {
		rooms[id.String()] = true
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()
	for c := range h.pending {
		if c.UserID == user && rooms[c.ChannelID] {
			delete(h.pending, c)
		}
	}
	for id := range rooms {
		for c := range h.Rooms[id] {
			if c.UserID == user {
				// Close the transport first so the writer cannot drain buffered messages.
				c.Conn.Close()
				h.remove(c)
			}
		}
	}
}

func (h *Hub) unregister(c *Client) {
	h.Mu.Lock()
	defer h.Mu.Unlock()
	h.remove(c)
}

func (h *Hub) Run() {
	for message := range h.Broadcast {
		payload, err := json.Marshal(message)
		if err != nil {
			log.Printf("Failed to marshal broadcast payload: %v", err)
			continue
		}
		h.Mu.Lock()
		for client := range h.Rooms[message.ChannelID] {
			select {
			case client.Send <- payload:
			default:
				client.Conn.Close()
				h.remove(client)
			}
		}
		h.Mu.Unlock()
	}
}
