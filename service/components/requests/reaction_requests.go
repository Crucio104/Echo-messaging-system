package requests

type AddReactionRequest struct {
	Type string `json:"type"`
}

func (r *AddReactionRequest) IsValid() bool {
	switch r.Type {
	case "like", "heart", "laugh", "sad_face", "angry_face":
		return true
	default:
		return false
	}
}

type RemoveReactionRequest struct {
	Type string `json:"type"`
}

func (r *RemoveReactionRequest) IsValid() bool {
	return (&AddReactionRequest{Type: r.Type}).IsValid()
}
