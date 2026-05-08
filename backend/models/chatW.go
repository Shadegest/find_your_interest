
package models

import (
	"database/sql"
	"backend/db"
	"fmt"
	"time"

)


// ---------------- Direct Messages ----------------

func GetUnreadCount(chatID, userID int) (int, error) {
	var count int

	err := db.DB.QueryRow(`
		SELECT COUNT(*)
		FROM messages
		WHERE chat_id = $1
		AND sender_id <> $2
		AND seen = false
	`, chatID, userID).Scan(&count)

	return count, err
}

func GetOrCreateChatW(user1, user2 int) (int, error) {
	if user1 <= 0 || user2 <= 0 {
		return 0, fmt.Errorf("invalid user IDs: %d, %d", user1, user2)
	}
	var chatID int
	query := `SELECT id FROM chats WHERE (user1_id=$1 AND user2_id=$2) OR (user1_id=$2 AND user2_id=$1)`
	err := db.DB.QueryRow(query, user1, user2).Scan(&chatID)
	if err == sql.ErrNoRows {
		// Create new chat
		err = db.DB.QueryRow(
			"INSERT INTO chats (user1_id,user2_id,created_at) VALUES ($1,$2,$3) RETURNING id",
			user1, user2, time.Now(),
		).Scan(&chatID)
	}
	return chatID, err
}

func AddMessageW(chatID, senderID int, content string) (int, error) {
	var messageID int
	err := db.DB.QueryRow(
		`INSERT INTO messages (chat_id, sender_id, content, created_at, delivered, seen)
		 VALUES ($1,$2,$3,$4,false,false) RETURNING id`,
		chatID, senderID, content, time.Now(),
	).Scan(&messageID)
	return messageID, err
}

type MessageW struct {
	ID        int       `json:"id"`
	ChatID    int       `json:"chat_id"`
	SenderID  int       `json:"sender_id"`
	Content   string    `json:"content"`
	CreateAt  time.Time `json:"create_at"`
	Status    string    `json:"status,omitempty"`
	Delivered bool      `json:"delivered"`
	Seen      bool      `json:"seen"`
}

func GetMessagesW(chatID, offset, limit int) ([]MessageW, error) {
	rows, err := db.DB.Query(
		`SELECT id, chat_id, sender_id, content, created_at, delivered, seen 
		 FROM messages WHERE chat_id=$1 ORDER BY id DESC LIMIT $2 OFFSET $3`,
		chatID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []MessageW
	for rows.Next() {
		var m MessageW
		err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Content, &m.CreateAt, &m.Delivered, &m.Seen)
		if err != nil {
			return nil, err
		}
		if m.Seen {
			m.Status = "seen"
		} else if m.Delivered {
			m.Status = "delivered"
		} else {
			m.Status = "sent"
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}

func MarkChatReadW(chatID, userID int) error {
	if chatID == 0 {
		return nil // or return error
	}

	// mark seen
	_, err := db.DB.Exec(
		`UPDATE messages 
		 SET seen=true 
		 WHERE chat_id=$1 AND sender_id<>$2`,
		chatID, userID,
	)
	if err != nil {
		return err
	}

	var lastMessageID int
	err = db.DB.QueryRow(`
		SELECT COALESCE(MAX(id),0)
		FROM messages
		WHERE chat_id=$1
	`, chatID).Scan(&lastMessageID)

	if err != nil {
		return err
	}

	// if no messages → skip insert
	if lastMessageID == 0 {
		return nil
	}

	_, err = db.DB.Exec(`
		INSERT INTO count_unread 
			(chat_id, sender_id, last_read_message_id, last_read_message_at)
		VALUES ($1,$2,$3,NOW())
		ON CONFLICT (chat_id, sender_id)
		DO UPDATE SET
			last_read_message_id = EXCLUDED.last_read_message_id,
			last_read_message_at = NOW()
	`, chatID, userID, lastMessageID)

	return err
}


// ---------------- Room / Group Chat ----------------

func AddRoomMessageW(roomID, senderID int, content string) (int, error) {
	var messageID int
	err := db.DB.QueryRow(
		`INSERT INTO room_messages (room_id, sender_id, content, created_at)
		 VALUES ($1,$2,$3,$4) RETURNING id`,
		roomID, senderID, content, time.Now(),
	).Scan(&messageID)
	return messageID, err
}

func GetRoomMessagesW(roomID, offset, limit int) ([]MessageW, error) {
	rows, err := db.DB.Query(
		`SELECT id, room_id as chat_id, sender_id, content, created_at, true as delivered, false as seen
		 FROM room_messages WHERE room_id=$1 ORDER BY id ASC LIMIT $2 OFFSET $3`,
		roomID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []MessageW
	for rows.Next() {
		var m MessageW
		err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Content, &m.CreateAt, &m.Delivered, &m.Seen)
		if err != nil {
			return nil, err
		}
		m.Status = "sent"
		msgs = append(msgs, m)
	}
	return msgs, nil
}

