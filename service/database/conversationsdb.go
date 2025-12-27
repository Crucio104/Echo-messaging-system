package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
	"github.com/gofrs/uuid"
)

func (db *appdbimpl) GetMyConversations(userID string) ([]*schema.Conversation, error) {
	query := `
		SELECT c.id, c.name, c.is_group, c.created_at, c.group_photo, c.created_by
		FROM conversations c
		JOIN conversation_members cm ON cm.conversationId = c.id
		WHERE cm.userId = ?`

	rows, err := db.c.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query conversations: %w", err)
	}
	defer rows.Close()

	var conversations []*schema.Conversation

	for rows.Next() {
		var conv schema.Conversation
		var groupPhoto []byte
		var isGroup bool
		var createdBy sql.NullString

		if err := rows.Scan(&conv.ID, &conv.Name, &isGroup, &conv.CreatedAt, &groupPhoto, &createdBy); err != nil {
			return nil, err
		}
		conv.IsGroup = isGroup
		if createdBy.Valid {
			conv.CreatedBy = createdBy.String
		}

		if !conv.IsGroup {
			err = db.c.QueryRow(`
				SELECT u.username, u.photo
				FROM users u
				JOIN conversation_members cm ON cm.userId = u.id
				WHERE cm.conversationId = ? AND cm.userId != ?
			`, conv.ID, userID).Scan(&conv.Name, &conv.ProfilePhoto)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("failed to get peer info: %w", err)
			}
		} else {
			conv.ProfilePhoto = groupPhoto
		}

		lastMsg, err := db.GetLastMessageByConversationID(conv.ID)
		if err == nil {
			conv.LastMessage = lastMsg
		}

		conversations = append(conversations, &conv)
	}
	return conversations, nil
}

func (db *appdbimpl) GetConversationByID(userID, conversationID string) (*schema.Conversation, error) {
	query := `
		SELECT c.id, c.name, c.is_group, c.created_at, c.group_photo, c.created_by
		FROM conversations c
		JOIN conversation_members cm ON cm.conversationId = c.id
		WHERE c.id = ? AND cm.userId = ?`

	var conv schema.Conversation
	var groupPhoto []byte
	var isGroup bool
	var createdBy sql.NullString

	err := db.c.QueryRow(query, conversationID, userID).Scan(&conv.ID, &conv.Name, &isGroup, &conv.CreatedAt, &groupPhoto, &createdBy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, schema.ErrConversationDoesNotExist
		}
		return nil, err
	}
	conv.IsGroup = isGroup
	if createdBy.Valid {
		conv.CreatedBy = createdBy.String
	}

	if !conv.IsGroup {
		_ = db.c.QueryRow(`
			SELECT u.username, u.photo FROM users u
			JOIN conversation_members cm ON cm.userId = u.id
			WHERE cm.conversationId = ? AND cm.userId != ?
		`, conv.ID, userID).Scan(&conv.Name, &conv.ProfilePhoto)
	} else {
		conv.ProfilePhoto = groupPhoto
	}

	members, err := db.GetConversationMembers(conv.ID)
	if err == nil {
		conv.Participants = members
	}

	return &conv, nil
}

func (db *appdbimpl) CreateConversation(conversation *schema.Conversation) error {
	query := `INSERT INTO conversations (id, name, is_group, group_photo, created_by) VALUES (?, ?, ?, ?, ?)`

	_, err := db.c.Exec(query, conversation.ID, conversation.Name, conversation.IsGroup, conversation.ProfilePhoto, conversation.CreatedBy)
	if err != nil {
		return err
	}

	for _, p := range conversation.Participants {
		_, err = db.c.Exec(`INSERT INTO conversation_members (conversationId, userId) VALUES (?, ?)`, conversation.ID, p.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (db *appdbimpl) GetLastMessageByConversationID(conversationID string) (*schema.Message, error) {
	query := `
		SELECT m.id, m.content_type, m.content_value, m.timestamp, m.senderId, u.username, u.photo
		FROM messages m
		JOIN users u ON m.senderId = u.id
		WHERE m.conversationId = ?
		ORDER BY m.timestamp DESC LIMIT 1`

	var msg schema.Message
	err := db.c.QueryRow(query, conversationID).Scan(
		&msg.ID, &msg.Content.Type, &msg.Content.Value, &msg.Timestamp, &msg.Sender.ID, &msg.Sender.Username, &msg.Sender.Photo,
	)
	if err != nil {
		return nil, err
	}
	msg.ConversationID = conversationID
	return &msg, nil
}

func (db *appdbimpl) GetConversationMembers(conversationID string) ([]schema.User, error) {
	rows, err := db.c.Query(`
		SELECT u.id, u.username, u.photo FROM users u
		JOIN conversation_members cm ON cm.userId = u.id
		WHERE cm.conversationId = ?`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []schema.User
	for rows.Next() {
		var u schema.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Photo); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return members, nil
}

func (db *appdbimpl) DeleteConversation(userID, conversationID string) error {
	if userID == "" || conversationID == "" {
		return schema.ErrInternal
	}

	var isGroup bool
	err := db.c.QueryRow(`
		SELECT c.is_group
		FROM conversations c
		JOIN conversation_members cm ON cm.conversationId = c.id AND cm.userId = ?
		WHERE c.id = ?
	`, userID, conversationID).Scan(&isGroup)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return schema.ErrConversationDoesNotExist
		}
		return err
	}

	if isGroup {
		return schema.ErrUnsupportedForGroup
	}

	if _, err := db.c.Exec(`DELETE FROM conversations WHERE id = ?`, conversationID); err != nil {
		return err
	}

	return nil
}
func (db *appdbimpl) SearchConversationByName(name string) ([]schema.Conversation, error) {
	rows, err := db.c.Query(`
		SELECT id, name, is_group, created_at, group_photo
		FROM conversations
		WHERE name LIKE ?`, "%"+name+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []schema.Conversation
	for rows.Next() {
		var conv schema.Conversation
		var photo []byte
		if err := rows.Scan(&conv.ID, &conv.Name, &conv.IsGroup, &conv.CreatedAt, &photo); err != nil {
			return nil, err
		}
		conv.ProfilePhoto = photo
		res = append(res, conv)
	}
	return res, nil
}

func (db *appdbimpl) EnsureDirectConversation(userID, peerUserID string) (*schema.Conversation, error) {
	if userID == "" || peerUserID == "" {
		return nil, schema.ErrInternal
	}

	const q = `
		SELECT c.id, c.name, c.created_at
		FROM conversations c
		JOIN conversation_members cm1 ON cm1.conversationId = c.id AND cm1.userId = ?
		JOIN conversation_members cm2 ON cm2.conversationId = c.id AND cm2.userId = ?
		WHERE c.is_group = 0
		LIMIT 1`

	var conv schema.Conversation
	if err := db.c.QueryRow(q, userID, peerUserID).Scan(&conv.ID, &conv.Name, &conv.CreatedAt); err == nil {
		conv.IsGroup = false
		conv.Participants, _ = db.GetConversationMembers(conv.ID)
		return &conv, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	newID, _ := uuid.NewV4()
	conv = schema.Conversation{
		ID:        newID.String(),
		Name:      "",
		IsGroup:   false,
		CreatedAt: time.Now(),
	}

	tx, err := db.c.Begin()
	if err != nil {
		return nil, err
	}

	if _, err = tx.Exec(`INSERT INTO conversations (id, name, is_group) VALUES (?, ?, 0)`, conv.ID, conv.Name); err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	for _, uid := range []string{userID, peerUserID} {
		if _, err = tx.Exec(`INSERT INTO conversation_members (conversationId, userId) VALUES (?, ?)`, conv.ID, uid); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	conv.Participants, _ = db.GetConversationMembers(conv.ID)
	return &conv, nil
}
