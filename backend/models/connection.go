package models

import (
	"fmt"
	"backend/db"
	"errors"
	"time"
)

type Connection struct {
	ID       int    `json:"id"`
	UserID   int    `json:"userId"`
	Username string `json:"username"`
}
func DeleteConnection(userID, targetID int) error {
	// Check reverse request
	var existingID int
	err := db.DB.QueryRow(`
		SELECT id FROM connections
		WHERE ((requester_id = $1 AND receiver_id = $2)
		OR (receiver_id = $1 AND requester_id = $2))
		AND status = 'connected'
	`, userID, targetID).Scan(&existingID)

	if err == nil {
		// Reverse exists → auto accept
		_, err = db.DB.Exec(`
			UPDATE connections
			SET status = 'dismissed'
			WHERE id = $1
		`, existingID)
		return err
	}

	// Otherwise create new pending
	_, err = db.DB.Exec(`
		INSERT INTO connections (requester_id, receiver_id status)
		VALUES ($1, $2, 'dismissed')
	`, userID, targetID)
	return err
}
func GetConnectionUsers(connectionID int) (int, int, error) {
	var u1, u2 int
	err := db.DB.QueryRow(`
		SELECT requester_id, receiver_id
		FROM connections
		WHERE id = $1
	`, connectionID).Scan(&u1, &u2)

	return u1, u2, err
}
// // ConnectionExists Function (Important)

func ConnectionExists(a, b int) (bool, error) {

	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM connections
			WHERE (requester_id = $1 AND receiver_id = $2)
			OR (requester_id = $2 AND receiver_id = $1)
		)
	`, a, b).Scan(&exists)
	return exists, err
}

// Get Incoming Pending
func GetPendingConnections(userID int) ([]Connection, error) {
	rows, err := db.DB.Query(`
		SELECT c.id, u.id, u.username
		FROM connections c
		JOIN users u ON u.id = c.requester_id
		WHERE c.receiver_id = $1
		AND c.status = 'pending'
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.ID, &c.UserID, &c.Username); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, nil
}

// Auto-Accept Reverse Request
func CreateConnection(currentUser, targetUser int) error {

	// Check reverse request
	var existingID int
	err := db.DB.QueryRow(`
		SELECT id FROM connections
		WHERE requester_id = $1
		AND receiver_id = $2
		AND status = 'pending'
	`, targetUser, currentUser).Scan(&existingID)

	if err == nil {
		// Reverse exists → auto accept
		_, err = db.DB.Exec(`
			UPDATE connections
			SET status = 'connected'
			WHERE id = $1
		`, existingID)
		return err
	}

	// Otherwise create new pending
	_, err = db.DB.Exec(`
		INSERT INTO connections (requester_id, receiver_id)
		VALUES ($1, $2)
	`, currentUser, targetUser)
	return err
}

// Auto-Accept Reverse Request
func UpdateConnection(id int, status string, userID int) error {

	if status == "dismissed" {
		var sentUserID int
		err := db.DB.QueryRow(`
			SELECT requester_id FROM connections
			WHERE id = $1
			AND receiver_id = $2
		`, id, userID).Scan(&sentUserID)
		_, err = db.DB.Exec(`
			INSERT INTO dismiss_recommendation (user_id, dismiss_user_id)
			VALUES ($1, $2)
		`, sentUserID, userID)
		_, err = db.DB.Exec(`
			DELETE FROM connections
			WHERE id = $1
			AND receiver_id = $2
		`, id, userID)
		return err
	}

	if status == "connected" {
		var requesterID int
		var createAt time.Time 
		err := db.DB.QueryRow(`
			UPDATE connections
			SET status = 'connected'
			WHERE id = $1
			AND receiver_id = $2 RETURNING requester_id, created_at
		`, id, userID).Scan(&requesterID , &createAt)
		if err != nil {
			return err
		}
		chatID, err := GetOrCreateChat(userID, requesterID)
		if err != nil {
			return err
		}
		messageID, err := AddMessageTimeRID(chatID, requesterID, "requested connection!!", createAt)
		if err != nil {
			return err
		}
		nowTime := time.Now()
		_, err = AddMessageTimeRID(chatID, userID, "accepted connection!!",nowTime)
		if err != nil {
			return err
		}
		err = AddCountUnread(chatID, requesterID, messageID)
		if err != nil {
			return err
		}
		return nil
	}
	return errors.New("invalid status")
}


func GetConnections(userID int) ([]Connection, error) {
	fmt.Println("user id", userID)
	rows, err := db.DB.Query(`
		SELECT 
			c.id,
			CASE 
				WHEN c.requester_id = $1 THEN c.receiver_id
				ELSE c.requester_id
			END AS user_id,
			CASE 
				WHEN c.requester_id = $1 THEN u2.username
				ELSE u1.username
			END AS username
		FROM connections c
		JOIN users u1 ON u1.id = c.requester_id
		JOIN users u2 ON u2.id = c.receiver_id
		WHERE (c.requester_id = $1 OR c.receiver_id = $1)
		AND c.status = 'connected'
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.ID, &c.UserID, &c.Username); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	fmt.Println("Connection:", results)
	return results, nil
}

func IsNotConnections(id int) (bool, error) {
	query := `
		SELECT NOT EXISTS (
			SELECT 1
			FROM connections
			WHERE requester_id = $1
			   OR receiver_id = $1
		)
	`

	var notExists bool
	err := db.DB.QueryRow(query, id).Scan(&notExists)
	if err != nil {
		return false, err
	}

	return notExists, nil
}