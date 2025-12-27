package requests

type SendMessageRequest struct {
	Content MessageContent `json:"content"`
}

func (s *SendMessageRequest) IsValid() bool {
	return s.Content.IsValid()
}

type MessageContent struct {
	Type  string `json:"type"` 
	Value string `json:"value"` 
}

func (c *MessageContent) IsValid() bool {
	if c.Type == "text" {
		return len(c.Value) >= 1 && len(c.Value) <= 1000 
	}
	if c.Type == "photo" {
		return len(c.Value) > 0 
	}
	return false
}

type ForwardMessageRequest struct {
	TargetConversationId string `json:"targetConversationId"`
}

func (f *ForwardMessageRequest) IsValid() bool {
	return len(f.TargetConversationId) > 0
}
