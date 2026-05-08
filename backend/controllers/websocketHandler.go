package controllers

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"backend/models"
)

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Connection represents a single user's WebSocket connection
type Connection struct {
	UserID int
	WS     *websocket.Conn
	Queue  []interface{}      // offline message queue
	Rooms  map[int]bool       // roomID -> true
	mu     sync.Mutex         // protects Queue
	lastPong time.Time        // last pong timestamp
}

var (
	connections      = make(map[int]*Connection) // userID -> connection
	connMutex        = sync.Mutex{}
	rooms            = make(map[int]map[int]bool) // roomID -> userIDs
	presenceInterval = 10 * time.Second           // broadcast presence every 1s
	pingInterval     = 20 * time.Second           // send ping to check alive
	pongWait         = 30 * time.Second           // max allowed time without pong
)

type WSMessage struct {
	Type      string `json:"type"`
	To        int    `json:"to,omitempty"`
	RoomID    int    `json:"room_id,omitempty"`
	Content   string `json:"content,omitempty"`
	MessageID int    `json:"message_id,omitempty"`
	ChatID    int    `json:"chat_id,omitempty"`
	Recipient int    `json:"recipient_id,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
}


func disconnect(conn *Connection) {
	connMutex.Lock()
	_, exists := connections[conn.UserID]
	if !exists {
		connMutex.Unlock()
		return // already disconnected
	}
	delete(connections, conn.UserID)
	connMutex.Unlock()

	conn.WS.Close()
	broadcastPresence()
}

// ==============================
// WebSocket Handler
// ==============================
func WSHandler(w http.ResponseWriter, r *http.Request) {
	// Extract token
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID, err := models.ValidateToken(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}

	conn := &Connection{
		UserID: userID,
		WS:     ws,
		Queue:  []interface{}{},
		Rooms:  make(map[int]bool),
		lastPong: time.Now(),
	}
	
	// Add proper pong handler
	ws.SetPongHandler(func(string) error {
		conn.lastPong = time.Now()
		return nil
	})
	// Add proper pong handler

	connMutex.Lock()
	connections[userID] = conn
	connMutex.Unlock()

	// broadcast online presence
	broadcastPresence()

	// Flush offline queue
	conn.mu.Lock()
	for _, msg := range conn.Queue {
		ws.WriteJSON(msg)
	}
	conn.Queue = nil
	conn.mu.Unlock()

	// Start heartbeat
	go heartbeat(conn)

	defer disconnect(conn)


	// Read messages
	for {
		_, data, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
			) {
				// silent or debug-level log
				log.Printf("User %d disconnected normally", userID)
			} 
			break
		}

		var msg WSMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Println("JSON parse error:", err)
			continue
		}

		handleWSMessage(userID, conn, msg)
	}
}

// ==============================
// Heartbeat
// ==============================
func heartbeat(conn *Connection) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for range ticker.C {

		if time.Since(conn.lastPong) > pongWait {
			disconnect(conn)
			return
		}

		// Send ping
		if err := conn.WS.WriteMessage(websocket.PingMessage, nil); err != nil {
			log.Printf("Ping failed for user %d: %v", conn.UserID, err)
			return // exit heartbeat
		}
	}
}

// ==============================
// Presence Broadcasting
// ==============================
func broadcastPresence() {
	connMutex.Lock()
	defer connMutex.Unlock()

	users := []int{}
	for uid := range connections {
		users = append(users, uid)
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"type":  "presence",
		"users": users,
	})

	for _, conn := range connections {
		conn.WS.WriteMessage(websocket.TextMessage, payload)
	}
}

// ==============================
// Handle Incoming WS Messages
// ==============================
func handleWSMessage(userID int, conn *Connection, msg WSMessage) {
	switch msg.Type {
	// Handle "logout" instantly in backend
	case "logout":
		disconnect(conn)
		return
	case "pong":
		conn.lastPong = time.Now()

	case "message":
		if msg.To <= 0 { return }
		chatID, err := models.GetOrCreateChatW(userID, msg.To)
		if err != nil || chatID == 0 { return }

		messageID, err := models.AddMessageW(chatID, userID, msg.Content)
		if err != nil { return }

		payload := map[string]interface{}{
			"type":      "message",
			"id":        messageID,
			"chat_id":   chatID,
			"sender_id": userID,
			"content":   msg.Content,
			"status":    "sent",
			"create_at": time.Now().Format(time.RFC3339),
		}

		sendToUser(userID, payload)   // back to sender
		sendToUser(msg.To, payload)   // to recipient

		// update unread count
		unreadCount, _ := models.GetUnreadCount(chatID, msg.To)
		sendToUser(msg.To, map[string]interface{}{
			"type":         "unread_update",
			"chat_id":      chatID,
			"count_unread": unreadCount,
		})

		// Update chat lists
		senderChats, _ := models.GetChatsList(userID)
		receiverChats, _ := models.GetChatsList(msg.To)
		sendToUser(userID, map[string]interface{}{
			"type":  "chat_list",
			"chats": senderChats,
		})
		sendToUser(msg.To, map[string]interface{}{
			"type":  "chat_list",
			"chats": receiverChats,
		})

	case "typing":
		if msg.To > 0 {
			sendToUser(msg.To, map[string]interface{}{"type": "typing"})
		}

	case "seen":
		if msg.To <= 0 { return }
		chatID, err := models.GetOrCreateChatW(userID, msg.To)
		if err != nil { return }
		models.MarkChatReadW(chatID, userID)
		sendToUser(userID, map[string]interface{}{
			"type":         "unread_update",
			"chat_id":      chatID,
			"count_unread": 0,
		})

	case "chat_list":
		chats, _ := models.GetChatsList(userID)
		conn.WS.WriteJSON(map[string]interface{}{"type": "chat_list", "chats": chats})

	case "history":
		if msg.Recipient <= 0 { return }
		var messages []models.MessageW
		chatID, _ := models.GetOrCreateChatW(userID, msg.Recipient)
		messages, _ = models.GetMessagesW(chatID, msg.Offset, msg.Limit)
		if messages == nil { messages = []models.MessageW{} }
		conn.WS.WriteJSON(map[string]interface{}{"type": "history", "messages": messages})
	}
}

// ==============================
// Send to User (with offline queue)
// ==============================
func sendToUser(userID int, payload interface{}) {
	connMutex.Lock()
	c, ok := connections[userID]
	connMutex.Unlock()

	if ok {
		if err := c.WS.WriteJSON(payload); err != nil {
			log.Println("Send error:", err)
			c.mu.Lock()
			c.Queue = append(c.Queue, payload) // queue for offline delivery
			c.mu.Unlock()
		}
	}
}

// ==============================
// Rooms / Group Chat
// ==============================
func createRoom(roomID int, members []int) {
	connMutex.Lock()
	defer connMutex.Unlock()
	if _, exists := rooms[roomID]; !exists {
		rooms[roomID] = make(map[int]bool)
	}
	for _, uid := range members {
		rooms[roomID][uid] = true
		if c, ok := connections[uid]; ok {
			c.Rooms[roomID] = true
		}
	}
}
