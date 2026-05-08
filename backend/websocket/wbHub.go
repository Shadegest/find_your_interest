package websocket

import (
	"sync"
	"github.com/gorilla/websocket"
)

type Client struct {
	UserID int
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	Clients map[int]*Client // userID -> client
	mu      sync.Mutex
}

var H = Hub{
	Clients: make(map[int]*Client),
}

func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.Clients[c.UserID] = c
}

func (h *Hub) Unregister(userID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.Clients, userID)
}

func (h *Hub) SendTo(userID int, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client, ok := h.Clients[userID]; ok {
		client.Send <- msg
	}
}

