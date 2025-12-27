package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
)

func (db *appdbimpl) SendMessage(message *schema.Message) error {
	if message == nil {
		return schema.ErrInternal
	}
	query := `INSERT INTO messages (id, conversationId, senderId, content_type, content_value, timestamp, status, forwarded_from) 
              VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.c.Exec(query,
		message.ID,
		message.ConversationID,
		message.Sender.ID,
		message.Content.Type,
		message.Content.Value,
		message.Timestamp,
		message.MessageStatus,
		message.ForwardedFrom,
	)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

func (db *appdbimpl) ForwardMessage(message *schema.Message, userID string) error {
	if message == nil {
		return schema.ErrInternal
	}
	message.ForwardedFrom = userID
	return db.SendMessage(message)
}

func (db *appdbimpl) GetMessagesByConversationID(conversationID, userID string) ([]*schema.Message, error) {
	query := `
	    SELECT 
	      m.id, m.content_type, m.content_value, m.timestamp, m.status, m.forwarded_from,
	      u.id, u.username, u.photo,
	      m.senderId,
	      COUNT(DISTINCT CASE WHEN ms.readAt IS NOT NULL THEN ms.userId ELSE NULL END) as read_count,
	      COUNT(DISTINCT CASE WHEN ms.deliveredAt IS NOT NULL OR ms.readAt IS NOT NULL THEN ms.userId ELSE NULL END) as delivered_count,
	      (SELECT COUNT(DISTINCT userId) FROM conversation_members WHERE conversationId = ? AND userId != m.senderId) as total_group_members
	    FROM messages m
	    JOIN users u ON m.senderId = u.id
	    LEFT JOIN message_status ms ON m.id = ms.messageId AND ms.userId != m.senderId
	    WHERE m.conversationId = ?
	    GROUP BY m.id
	    ORDER BY m.timestamp ASC`

	rows, err := db.c.Query(query, conversationID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*schema.Message
	idx := make(map[string]*schema.Message)
	var ids []interface{}

	for rows.Next() {
		var msg schema.Message
		var senderID string
		var readCount, deliveredCount, totalGroupMembers int
		if err := rows.Scan(
			&msg.ID, &msg.Content.Type, &msg.Content.Value, &msg.Timestamp, &msg.MessageStatus, &msg.ForwardedFrom,
			&msg.Sender.ID, &msg.Sender.Username, &msg.Sender.Photo,
			&senderID,
			&readCount, &deliveredCount, &totalGroupMembers,
		); err != nil {
			return nil, err
		}
		msg.ConversationID = conversationID

		if senderID == userID {
			if totalGroupMembers > 0 {
				if readCount == totalGroupMembers {
					msg.MessageStatus = "read"
				} else if deliveredCount > 0 {
					msg.MessageStatus = "delivered"
				} else {
					msg.MessageStatus = "sent"
				}
			} else {
				if readCount > 0 {
					msg.MessageStatus = "read"
				} else if deliveredCount > 0 {
					msg.MessageStatus = "delivered"
				} else {
					msg.MessageStatus = "sent"
				}
			}
		}

		messages = append(messages, &msg)
		idx[msg.ID] = &msg
		ids = append(ids, msg.ID)
	}
	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for i := range ids {
			placeholders[i] = "?"
		}

		q := fmt.Sprintf("SELECT messageId, userId, type FROM reactions WHERE messageId IN (%s)", strings.Join(placeholders, ","))
		rRows, err := db.c.Query(q, ids...)
		if err == nil {
			defer rRows.Close()
			for rRows.Next() {
				var mid, uid, rtype string
				if err := rRows.Scan(&mid, &uid, &rtype); err == nil {
					if m, ok := idx[mid]; ok {
						m.Reactions = append(m.Reactions, schema.Reaction{
							Type:     rtype,
							AuthorID: uid,
						})
					}
				}
			}
		}
	}

	return messages, nil
}

func (db *appdbimpl) GetMessageByID(messageID string) (*schema.Message, error) {
	query := `SELECT m.id, m.conversationId, m.content_type, m.content_value, m.timestamp, m.status, m.forwarded_from,
				 u.id, u.username, u.photo
			FROM messages m
			JOIN users u ON u.id = m.senderId
			WHERE m.id = ?`

	var msg schema.Message
	err := db.c.QueryRow(query, messageID).Scan(
		&msg.ID, &msg.ConversationID, &msg.Content.Type, &msg.Content.Value, &msg.Timestamp, &msg.MessageStatus, &msg.ForwardedFrom,
		&msg.Sender.ID, &msg.Sender.Username, &msg.Sender.Photo,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, schema.ErrMessageDoesNotExist
		}
		return nil, err
	}
	rows, _ := db.c.Query(`SELECT userId, type FROM reactions WHERE messageId = ?`, messageID)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var r schema.Reaction
			if err := rows.Scan(&r.AuthorID, &r.Type); err == nil {
				msg.Reactions = append(msg.Reactions, r)
			}
		}
	}

	return &msg, nil
}

func (db *appdbimpl) DeleteMessage(conversationID, messageID, userID string) error {
	query := `DELETE FROM messages WHERE id = ? AND conversationId = ? AND senderId = ?`
	result, err := db.c.Exec(query, messageID, conversationID, userID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return schema.ErrUnauthorizedToDeleteMessage
	}
	return nil
}

func (db *appdbimpl) MarkMessageStatus(messageID, userID, status string) error {
	now := time.Now()
	switch status {
	case "delivered":
		_, err := db.c.Exec(`
			INSERT INTO message_status (messageId, userId, deliveredAt)
			VALUES (?, ?, ?)
			ON CONFLICT(messageId, userId) DO UPDATE SET deliveredAt = excluded.deliveredAt`,
			messageID, userID, now)
		return err
	case "read":
		_, err := db.c.Exec(`
			INSERT INTO message_status (messageId, userId, readAt)
			VALUES (?, ?, ?)
			ON CONFLICT(messageId, userId) DO UPDATE SET readAt = excluded.readAt`,
			messageID, userID, now)
		return err
	default:
		return schema.ErrInternal
	}
}
