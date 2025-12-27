package schema

type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Photo       []byte `json:"photo,omitempty"`
	Description string `json:"description,omitempty"`
}

type LoginRequest struct {
	Username string `json:"name"`
}

type LoginResponse struct {
	User  User   `json:"user"`
	Token string `json:"identifier"`
}

type UsernameUpdateResponse = User

type ProfilePhotoUpdateResponse struct {
	Photo []byte `json:"photo"`
}
