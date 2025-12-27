package requests

type GetConversationByIDRequest struct {
	ConversationID string `json:"-"`
}

type CreateConversationRequest struct {
	Name         string   `json:"name"`
	IsGroup      bool     `json:"isGroup"`
	Participants []string `json:"participants"`
}

type GetAllConversationsRequest struct {
	UserID string `json:"-"`
}