package models

import (
	"backend/db"
	"time"
	//"database/sql"
)

type Message struct {
	ID       int    `json:"id"`
	ChatID   int    `json:"chat_id"`
	SenderID int    `json:"sender_id"`
	Username string `json:"username"`
	Content  string `json:"content"`
	CreateAt time.Time `json:"create_at"`

}

type ChatsList struct {
	ChatID        int       `json:"chat_id"`
	Username      string    `json:"username"`
	User1ID     int       `json:"user1_id"`
	User2ID     int       `json:"user2_id"`
	CountUnread   int       `json:"count_unread"`
	LastMessageAt time.Time `json:"last_message_at"`
}

// update last read message
func MarkChatRead(chatID int, userID int) error {

	var lastMessageID int

	err := db.DB.QueryRow(`
		SELECT COALESCE(MAX(id),0)
		FROM messages
		WHERE chat_id=$1
	`, chatID).Scan(&lastMessageID)

	if err != nil {
		return err
	}

	// // Use SQL quyery to update data
	_, err = db.DB.Exec(`
		INSERT INTO count_unread (chat_id, sender_id, last_read_message_id, last_read_message_at)
		VALUES ($1,$2,$3,NOW())
		ON CONFLICT (chat_id, sender_id)
		DO UPDATE SET
			last_read_message_id = EXCLUDED.last_read_message_id,
			last_read_message_at = NOW()
	`, chatID, userID, lastMessageID)

	return err
}

func AddCountUnread(chatID, senderID, messageID int) error {

	_, err := db.DB.Exec(`
	INSERT INTO count_unread
	(chat_id, sender_id, last_read_message_id, last_read_message_at)
	VALUES ($1, $2, $3, NOW())
	ON CONFLICT (chat_id, sender_id)
	DO UPDATE SET
		last_read_message_id = EXCLUDED.last_read_message_id,
		last_read_message_at = NOW()
	`, chatID, senderID, messageID)

	return err
}

func GetChatsList(userID int) ([]*ChatsList, error) {
	rows, err := db.DB.Query(`
	SELECT
		c.id,
		u.username,
		c.user1_id,
		c.user2_id,
		COALESCE((
			SELECT COUNT(*)
			FROM messages m
			WHERE m.chat_id = c.id
			AND m.sender_id != $1
			AND m.id > cu.last_read_message_id
		),0) AS unread_count,
		COALESCE(cu.last_read_message_at, NOW())
	FROM chats c
	LEFT JOIN count_unread cu 
		ON cu.chat_id = c.id AND cu.sender_id = $1
	JOIN users u 
		ON u.id = CASE
			WHEN c.user1_id = $1 THEN c.user2_id
			ELSE c.user1_id
		END
	WHERE c.user1_id = $1 OR c.user2_id = $1
	ORDER BY COALESCE(cu.last_read_message_at, NOW()) DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []*ChatsList

	for rows.Next() {
		m := &ChatsList{}

		err := rows.Scan(
			&m.ChatID,
			&m.Username,
			&m.User1ID,
			&m.User2ID,
			&m.CountUnread,
			&m.LastMessageAt,
		)

		if err != nil {
			return nil, err
		}

		chats = append(chats, m)
	}

	return chats, nil
}


func GetMessages(chatID int, sinceID int) ([]*Message, error) {
	rows, err := db.DB.Query(`
		SELECT m.id, m.chat_id, m.sender_id, u.username, m.content, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.sender_id
		WHERE m.chat_id=$1 AND m.id > $2
		ORDER BY m.id ASC
	`, chatID, sinceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		m := &Message{}
		if err := rows.Scan(&m.ID, &m.ChatID, &m.SenderID, &m.Username, &m.Content, &m.CreateAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, nil
}

////////////////
//// THIS FUNCTION WORKS WELL
///////////////

func GetOrCreateChat(user1, user2 int) (int, error) {

	if user1 > user2 {
		user1, user2 = user2, user1
	}

	var chatID int

	err := db.DB.QueryRow(`
		INSERT INTO chats(user1_id, user2_id)
		VALUES($1,$2)
		ON CONFLICT (user1_id,user2_id)
		DO UPDATE SET user1_id = EXCLUDED.user1_id
		RETURNING id
	`, user1, user2).Scan(&chatID)

	return chatID, err
}

// Add message
func AddMessage(chatID, senderID int, content string) error {
	_, err := db.DB.Exec(`INSERT INTO messages(chat_id,sender_id,content,created_at) VALUES($1,$2,$3,NOW())`, chatID, senderID, content)
	return err
}
func AddMessageTime(chatID, senderID int, content string, at time.Time) error {
	_, err := db.DB.Exec(`INSERT INTO messages(chat_id,sender_id,content,created_at) VALUES($1,$2,$3,$4)`, chatID, senderID, content, at)
	return err
}
// Add message
func AddMessageRID(chatID, senderID int, content string) (int, error) {
	var ID int
	err := db.DB.QueryRow(`INSERT INTO messages(chat_id,sender_id,content,created_at) VALUES($1,$2,$3,NOW()) RETURNING id`, chatID, senderID, content).Scan(&ID)
	if err != nil {
		return 0, err
	}
	return ID, nil
}
func AddMessageTimeRID(chatID, senderID int, content string, at time.Time) (int, error) {
	var ID int
	err := db.DB.QueryRow(`INSERT INTO messages(chat_id,sender_id,content,created_at) VALUES($1,$2,$3,$4) RETURNING id`, chatID, senderID, content, at).Scan(&ID)
	if err != nil {
		return 0, err
	}
	return ID, nil
}
