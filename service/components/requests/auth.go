package requests

import (
	"regexp"
)
type LoginRequest struct {
	Name string `json:"name"`
}

func (l *LoginRequest) IsValid() bool {
	match, _ := regexp.MatchString(`^[a-zA-Z0-9_]{1,16}$`, l.Name)
	return match
}

type RegisterRequest struct {
	Name  string `json:"name"`
	Photo []byte `json:"photo,omitempty"`
}

func (r *RegisterRequest) IsValid() bool {
	match, _ := regexp.MatchString(`^[a-zA-Z0-9_]{1,16}$`, r.Name)
	return match
}

type SearchRequest struct {
	User         string `json:"user,omitempty"`
	Conversation string `json:"conversation,omitempty"`
}

func (s *SearchRequest) IsValid() bool {
	if s.User != "" {
		match, _ := regexp.MatchString(`^[a-zA-Z0-9_]{1,100}$`, s.User)
		if !match {
			return false
		}
	}
	if s.Conversation != "" {
		match, _ := regexp.MatchString(`^[a-zA-Z0-9_ ]{1,100}$`, s.Conversation)
		if !match {
			return false
		}
	}
	return s.User != "" || s.Conversation != ""
}
