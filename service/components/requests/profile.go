package requests

import (
	"encoding/base64"
	"strings"
)

type UsernameUpdateRequest struct {
	Name string `json:"name"`
}

func (u *UsernameUpdateRequest) IsValid() bool {
	return strings.TrimSpace(u.Name) != ""
}

type ProfilePhotoUpdateRequest struct {
	Photo string `json:"photo"`
}

func (u *ProfilePhotoUpdateRequest) IsValid() bool {
	return len(strings.TrimSpace(u.Photo)) > 0
}

func (u *ProfilePhotoUpdateRequest) DecodePhoto() ([]byte, error) {
	return base64.StdEncoding.DecodeString(u.Photo)
}

type DescriptionUpdateRequest struct {
	Description string `json:"description"`
}

func (d *DescriptionUpdateRequest) IsValid() bool {
	return len(strings.TrimSpace(d.Description)) <= 100
}
