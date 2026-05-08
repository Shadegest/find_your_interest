package controllers

import (
	"backend/models"
	"encoding/json"
	"net/http"
	"sync"
	"time"
	"strconv"
)

var (
	// Stores typing status: map[chatID][userID]timeOfLastTyping
	typingStatus = make(map[int]map[int]time.Time)
	statusMutex  = sync.Mutex{}
	typingTimeout = 1 * time.Second // typing disappears after 5s
)
// create MarkReadHandler
func MarkReadHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	recipientStr := r.URL.Query().Get("recipient_id")
	if recipientStr == "" {
        http.Error(w, "recipient_id required", http.StatusBadRequest)
        return
    }
	recipientID, err := strconv.Atoi(recipientStr)
    if err != nil {
        http.Error(w, "invalid recipient_id", http.StatusBadRequest)
        return
    }

	chatID, err := models.GetOrCreateChat(userID, recipientID)
	if err != nil {
		http.Error(w, "Failed to get chat", http.StatusInternalServerError)
		return
	}

	err = models.MarkChatRead(chatID, userID)
	if err != nil {
		http.Error(w, "Failed to mark read", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// TypingHandler handles typing POST & GET
func TypingHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {

	case "POST":
		var req struct {
			To int `json:"to"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		chatID, err := models.GetOrCreateChat(userID, req.To)
		if err != nil {
			http.Error(w, "Failed to get chat", http.StatusInternalServerError)
			return
		}

		// Save typing status
		statusMutex.Lock()
		if typingStatus[chatID] == nil {
			typingStatus[chatID] = make(map[int]time.Time)
		}
		typingStatus[chatID][userID] = time.Now()
		statusMutex.Unlock()

		w.WriteHeader(http.StatusOK)

	case "GET":
		recipientStr := r.URL.Query().Get("user_id")
		if recipientStr == "" {
			http.Error(w, "user_id required", http.StatusBadRequest)
			return
		}

		recipientID := 0
		if n, err := strconv.Atoi(recipientStr); err == nil {
			recipientID = n
		} else {
			http.Error(w, "Invalid user_id", http.StatusBadRequest)
			return
		}

		chatID, err := models.GetOrCreateChat(userID, recipientID)
		if err != nil {
			http.Error(w, "Failed to get chat", http.StatusInternalServerError)
			return
		}

		statusMutex.Lock()
		defer statusMutex.Unlock()

		var typingUser string
		for uid, t := range typingStatus[chatID] {
			if uid != userID && time.Since(t) < typingTimeout {
				// Only show other users
				typingUser, _ = models.GetUsernameByID(uid)
				break
			}
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"typing":   typingUser != "",
			"username": typingUser,
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}


func ChatHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {

	case "POST": // send message POST
		var req struct {
			To      int    `json:"to"`
			Content string `json:"content"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.Content == "" {
			http.Error(w, "Message cannot be empty", http.StatusBadRequest)
			return
		}

		chatID, err := models.GetOrCreateChat(userID, req.To)
		if err != nil {
			http.Error(w, "Failed to create chat", http.StatusInternalServerError)
			return
		}

		if err := models.AddMessage(chatID, userID, req.Content); err != nil {
			http.Error(w, "Failed to send message", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)

	case "GET": // get messages GET
		recipientStr := r.URL.Query().Get("recipient_id")
		sinceStr := r.URL.Query().Get("since_id")


		if recipientStr == "" {
			http.Error(w, "recipient_id required", http.StatusBadRequest)
			return
		}

		recipientID, err := strconv.Atoi(recipientStr)
		if err != nil {
			http.Error(w, "invalid recipient_id", http.StatusBadRequest)
			return
		}

		sinceID, _ := strconv.Atoi(sinceStr)

		chatID, err := models.GetOrCreateChat(userID, recipientID)
		if err != nil {
			http.Error(w, "Failed to get chat", http.StatusInternalServerError)
			return
		}

		msgs, err := models.GetMessages(chatID, sinceID)
		if err != nil {
			http.Error(w, "Failed to load messages", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(msgs)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func ChatConnectionsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	connections, err := models.GetConnections(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(connections)
}

func ChatsListHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	chatsList, err := models.GetChatsList(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chatsList)
}
