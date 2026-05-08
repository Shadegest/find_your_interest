package models

import (
	"backend/db"
	"crypto/rand"
	"encoding/base64"
	"time"
	"database/sql"
	"fmt"
)

// Session token struct
type Session struct {
	Token  string
	UserID int
}

// Generate random token
func GenerateToken() (string, error) {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b), nil
}

// Create session
func CreateSession(userID int) (string, error) {
	token, err := GenerateToken()
	if err != nil {
		return "", err
	}

	//expires := time.Now().Add(1 * 24 * time.Hour)
	expires := time.Now().Add(1 * time.Hour)

	_, err = db.DB.Exec(`
	INSERT INTO sessions(token,user_id,created_at,expires_at)
	VALUES($1,$2,$3,$4)
	`, token, userID, time.Now(), expires)

	return token, err
}

// Validate token
func ValidateToken(token string) (int, error) {
	var userID int

	err := db.DB.QueryRow(`
		SELECT user_id
		FROM sessions
		WHERE token = $1
		AND expires_at > NOW()
	`, token).Scan(&userID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("invalid or expired token")
		}
		return 0, err
	}

	return userID, nil
}

// Delete token (logout)
func DeleteToken(token string) error {
	_, err := db.DB.Exec(`DELETE FROM sessions WHERE token=$1`, token)
	return err
}
