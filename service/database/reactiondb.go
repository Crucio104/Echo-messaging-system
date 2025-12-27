package database

import (
	"fmt"
	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
)

func (db *appdbimpl) AddReactionToMessage(messageID, userID, reactionType string) error {
	if messageID == "" || userID == "" || reactionType == "" {
		return schema.ErrInternal 
	}

	query := `
		INSERT OR IGNORE INTO reactions (messageId, userId, type)
		VALUES (?, ?, ?)`
	
	_, err := db.c.Exec(query, messageID, userID, reactionType)
	if err != nil {
		return fmt.Errorf("failed to add reaction: %w", err)
	}
	return nil
}

func (db *appdbimpl) DeleteReactionFromMessage(messageID, userID, reactionType string) error {
	if messageID == "" || userID == "" || reactionType == "" {
		return schema.ErrInternal
	}

	query := `DELETE FROM reactions WHERE messageId = ? AND userId = ? AND type = ?`
	
	result, err := db.c.Exec(query, messageID, userID, reactionType)
	if err != nil {
		return fmt.Errorf("failed to remove reaction: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return schema.ErrReactionDoesNotExist
	}
	return nil
}