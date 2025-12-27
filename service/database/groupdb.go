package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
)

func (db *appdbimpl) GetGroupByID(groupID string) (*schema.Group, error) {
	var g schema.Group
	err := db.c.QueryRow(`SELECT id, name, group_photo, created_at FROM conversations WHERE id = ? AND is_group = 1`, groupID).
		Scan(&g.ID, &g.GroupName, &g.GroupPhoto, &g.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, schema.ErrGroupDoesNotExist
		}
		return nil, fmt.Errorf("error retrieving group: %w", err)
	}
	return &g, nil
}

func (db *appdbimpl) GetMyGroups(userID string) ([]*schema.Group, error) {
	rows, err := db.c.Query(`
        SELECT c.id, c.name, c.group_photo, c.created_at
        FROM conversations c
        JOIN conversation_members cm ON cm.conversationId = c.id
        WHERE cm.userId = ? AND c.is_group = 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("error retrieving groups for user %s: %w", userID, err)
	}
	defer rows.Close()

	var groups []*schema.Group
	for rows.Next() {
		var g schema.Group
		if err := rows.Scan(&g.ID, &g.GroupName, &g.GroupPhoto, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("error scanning group row: %w", err)
		}
		groups = append(groups, &g)
	}
	return groups, nil
}

func (db *appdbimpl) CreateGroup(group *schema.Group) error {
	createdAt := time.Now()
	if group.CreatedAt != "" {
		if t, err := time.Parse(time.RFC3339, group.CreatedAt); err == nil {
			createdAt = t
		}
	}

	conv := &schema.Conversation{
		ID:           group.ID,
		Name:         group.GroupName,
		IsGroup:      true,
		CreatedAt:    createdAt,
		ProfilePhoto: group.GroupPhoto,
		CreatedBy:    group.CreatedBy,
	}
	for _, mID := range group.Members {
		conv.Participants = append(conv.Participants, schema.User{ID: mID})
	}

	return db.CreateConversation(conv)
}

func (db *appdbimpl) UpdateGroupName(groupID, newName string) error {
	_, err := db.c.Exec(`UPDATE conversations SET name = ? WHERE id = ? AND is_group = 1`, newName, groupID)
	if err != nil {
		return fmt.Errorf("error updating group name: %w", err)
	}
	return nil
}

func (db *appdbimpl) UpdateGroupPhoto(groupID string, photo []byte) error {
	_, err := db.c.Exec(`UPDATE conversations SET group_photo = ? WHERE id = ? AND is_group = 1`, photo, groupID)
	if err != nil {
		return fmt.Errorf("error updating group photo: %w", err)
	}
	return nil
}

func (db *appdbimpl) AddUserToGroup(groupID, userID string) error {
	_, err := db.c.Exec(`INSERT INTO conversation_members (conversationId, userId) VALUES (?, ?)`, groupID, userID)
	if err != nil {
		return fmt.Errorf("error adding user %s to group %s: %w", userID, groupID, err)
	}
	return nil
}

func (db *appdbimpl) LeaveGroup(groupID, userID string) error {
	result, err := db.c.Exec(`DELETE FROM conversation_members WHERE conversationId = ? AND userId = ?`, groupID, userID)
	if err != nil {
		return fmt.Errorf("error leaving group %s: %w", groupID, err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return schema.ErrUserNotInGroup
	}
	return nil
}
