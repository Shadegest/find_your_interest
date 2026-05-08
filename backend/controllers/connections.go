package controllers

import (
	"backend/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"fmt"
	//"time"
)

type createConnectionRequest struct {
	UserID int `json:"userId"`
}

type updateConnectionRequest struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
}

func ConnectionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {

	// =========================
	// GET: Fetch connections
	// =========================
	case http.MethodGet:

		connected, err := models.GetConnections(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		pending, err := models.GetPendingConnections(userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}


		json.NewEncoder(w).Encode(map[string]interface{}{
			"connections": connected,
			"pending":     pending,
		})
	
	case http.MethodPost:
		var req createConnectionRequest
		

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Prevent self connection
		if req.UserID == userID {
			http.Error(w, "Cannot connect to yourself", http.StatusBadRequest)
			return
		}
		fmt.Println("Check if connection already exists:",userID, req.UserID)
		// Check if connection already exists
		exists, err := models.ConnectionExists(userID, req.UserID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, "Connection already exists", http.StatusBadRequest)
			return
		}
		fmt.Println("Create pending connection:",userID, req.UserID)
		// Create pending connection
		if err := models.CreateConnection(userID, req.UserID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := models.RemoveRecommendation(userID, req.UserID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// send live update to receiver (pending list)
		pending, err := models.GetPendingConnections(req.UserID)
		if err != nil {
			http.Error(w, "Get Pending failed ", http.StatusBadRequest)
			return
		}

		sendToUser(req.UserID, map[string]interface{}{
			"type": "pending_update",
			"pending": pending,
		})

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Connection request sent",
		})

	// =========================
	// PATCH: Accept / Dismiss
	// =========================
	case http.MethodPatch:
		var req updateConnectionRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if req.Status != "connected" && req.Status != "dismissed" {
			http.Error(w, "Invalid status", http.StatusBadRequest)
			return
		}

		if err := models.UpdateConnection(req.ID, req.Status, userID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// invalidate BOTH users
		_, _, err := models.GetConnectionUsers(req.ID)
		if err != nil {
			http.Error(w, "Connection not found", http.StatusBadRequest)
			return
		}

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func UpdateConnectionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// URL example: /connections/12
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	idStr := parts[2]

	connectionID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Status != "connected" && req.Status != "dismissed" {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	if err := models.UpdateConnection(connectionID, req.Status, userID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Connection updated",
	})
}
