package schema

import "time"

type Conversation struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ProfilePhoto []byte    `json:"profilePhoto,omitempty"`
	IsGroup      bool      `json:"isGroup"`
	CreatedAt    time.Time `json:"createdAt"`
	CreatedBy    string    `json:"createdBy,omitempty"`
	Participants []User    `json:"participants"`
	LastMessage  *Message  `json:"lastMessage,omitempty"`
	Messages     []Message `json:"messages,omitempty"`
}

type SetGroupNameRequest struct {
	Name string `json:"name"`
}

type SetGroupPhotoRequest struct {
	Photo []byte `json:"photo"`
}
type Group struct {
	ID         string   `json:"id"`
	GroupName  string   `json:"group_name"`
	GroupPhoto []byte   `json:"group_photo"`
	Members    []string `json:"members"`
	CreatedAt  string   `json:"createdAt"`
	CreatedBy  string   `json:"createdBy,omitempty"`
}
