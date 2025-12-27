package database

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Crucio104/fantastic-coffee-decaffeinated/service/components/schema"
)

var ErrUserDoesNotExist = schema.ErrUserDoesNotExist

func (db *appdbimpl) CreateUser(u *schema.User) error {
	_, err := db.c.Exec("INSERT INTO users(id, username, photo) VALUES (?, ?, ?)", u.ID, u.Username, u.Photo)
	if err != nil {
		return fmt.Errorf("failed to create user %s: %w", u.Username, err)
	}
	return nil
}

func (db *appdbimpl) GetUserByName(username string) (*schema.User, error) {
	var u schema.User
	err := db.c.QueryRow("SELECT id, username, photo, description FROM users WHERE username = ?", username).Scan(&u.ID, &u.Username, &u.Photo, &u.Description)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, schema.ErrUserDoesNotExist
		}
		return nil, err
	}
	return &u, nil
}

func (db *appdbimpl) GetUserById(userID string) (*schema.User, error) {
	var user schema.User
	err := db.c.QueryRow("SELECT id, username, photo, description FROM users WHERE id = ?", userID).Scan(&user.ID, &user.Username, &user.Photo, &user.Description)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, schema.ErrUserDoesNotExist
		}
		return nil, err
	}
	return &user, nil
}

func (db *appdbimpl) SearchUserByUsername(username string) ([]schema.User, error) {
	var users []schema.User
	rows, err := db.c.Query("SELECT id, username, photo, description FROM users WHERE username LIKE ?", "%"+username+"%")
	if err != nil {
		return nil, fmt.Errorf("failed to search users by username: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var u schema.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Photo, &u.Description); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func (db *appdbimpl) GetAllUsers() ([]schema.User, error) {
	rows, err := db.c.Query("SELECT id, username, photo, description FROM users ORDER BY username COLLATE NOCASE")
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []schema.User
	for rows.Next() {
		var u schema.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Photo, &u.Description); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}

	return users, nil
}

func (db *appdbimpl) UpdateUsername(userId, newName string) error {
	res, err := db.c.Exec(`UPDATE users SET username=? WHERE id=?`, newName, userId)
	if err != nil {
		return fmt.Errorf("failed to update username: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return schema.ErrUserDoesNotExist
	}
	return nil
}

func (db *appdbimpl) UpdateUserPhoto(userID string, photo []byte) error {
	res, err := db.c.Exec(`UPDATE users SET photo=? WHERE id=?`, photo, userID)
	if err != nil {
		return fmt.Errorf("failed to update user photo: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return schema.ErrUserDoesNotExist
	}
	return nil
}

func (db *appdbimpl) UpdateDescription(userID string, description string) error {
	res, err := db.c.Exec(`UPDATE users SET description=? WHERE id=?`, description, userID)
	if err != nil {
		return fmt.Errorf("failed to update user description: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return schema.ErrUserDoesNotExist
	}
	return nil
}
