package models

import (
	"backend/db"
)
type Dismiss struct {
	DismissUserID   int    `json:"dismissUserId"`
}


func InsertRecommendation(userID, recomID int) error {
	// Check reverse request
	var existingID int
	err := db.DB.QueryRow(`
		SELECT id FROM recommendation
		WHERE ((user_id = $1 AND recomment_user_id = $2)
		OR (recomment_user_id = $1 AND user_id = $2))
	`, userID, recomID).Scan(&existingID)

	if err != nil {
		// Insert recommendation
		_, err := db.DB.Exec(`
			INSERT INTO recommendation (user_id, recomment_user_id)
			VALUES ($1, $2)
		`, userID, recomID)
		if err != nil {
			return err
		}
		}
	return nil	
}

func IsRecommendationBetween(userID, otherID int) (bool, error) {
	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM recommendation
			WHERE (
				(user_id = $1 AND recomment_user_id = $2)
				OR
				(user_id = $2 AND recomment_user_id = $1)
			)
		)
	`, userID, otherID).Scan(&exists)
	return exists, err
}

// AND (status = 'pending' OR status = 'connected') if allow dismiss 
func IsPendingConnectionBetween(userID, otherID int) (bool, error) {
	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM connections
			WHERE (
				(requester_id = $1 AND receiver_id = $2)
				OR
				(requester_id = $2 AND receiver_id = $1)
			)
		)
	`, userID, otherID).Scan(&exists)

	return exists, err
}
func IsPendingBetween(userID, otherID int) (bool, error) {
	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM connections
			WHERE (
				(requester_id = $1 AND receiver_id = $2)
				OR
				(requester_id = $2 AND receiver_id = $1)
			)
			AND status = 'pending'
		)
	`, userID, otherID).Scan(&exists)

	return exists, err
}
func IsConnectionBetween(userID, otherID int) (bool, error) {
	var exists bool
	err := db.DB.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM connections
			WHERE (
				(requester_id = $1 AND receiver_id = $2)
				OR
				(requester_id = $2 AND receiver_id = $1)
			)
			AND status = 'connected'
		)
	`, userID, otherID).Scan(&exists)

	return exists, err
}
func GetDismissRecommendations(userID int) ([]Dismiss, error) {
	rows, err := db.DB.Query(`
		WHERE u.id NOT IN (
			SELECT dismiss_user_id 
			FROM dismiss_recommendation 
			WHERE user_id = $1
			)
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Dismiss
	for rows.Next() {
		var c Dismiss
		if err := rows.Scan(&c.DismissUserID); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, nil
}
func IsNotDismissRecommendation(userID, candidateID int) (bool, error) { // we check if the candidate is in the dismiss list for the user
	query := `
		SELECT NOT EXISTS (
			SELECT 1
			FROM dismiss_recommendation
			WHERE user_id = $1
			  AND dismiss_user_id = $2 
		)`
	var notExists bool
	err := db.DB.QueryRow(query, userID, candidateID).Scan(&notExists)
	if err != nil {
		return false, err
	}
	return notExists, nil
}

func InsertDismiss(userID, dismissID int) error {
	_, err := db.DB.Exec(`
		INSERT INTO dismiss_recommendation (user_id, dismiss_user_id)
		VALUES ($1, $2)
	`, userID, dismissID)
	return err	
}

func RemoveRecommendation(userID, recomID int) error {
	_, err := db.DB.Exec(`
		DELETE FROM recommendation
		WHERE user_id = $1 AND recomment_user_id = $2
	`, userID, recomID)
	return err
}


func GetRecommendations(userID int) ([]Connection, error) {
	rows, err := db.DB.Query(`
	SELECT u.id, u.username
		FROM users u
		WHERE u.id != $1

		-- exclude connections
		AND NOT EXISTS (
			SELECT 1 FROM connections c
			WHERE (
				(c.requester_id = $1 AND c.receiver_id = u.id)
				OR
				(c.requester_id = u.id AND c.receiver_id = $1)
			)
		)

		-- exclude dismissed users
		AND NOT EXISTS (
			SELECT 1 FROM dismiss_recommendation d
			WHERE d.user_id = $1
			AND d.dismiss_user_id = u.id
		)

		LIMIT 10
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.UserID, &c.Username); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, nil
}