package requests

type GroupCreateRequest struct {
	Name         string   `json:"name"`
	Photo        []byte   `json:"photo"`
	Participants []string `json:"participants"`
}

func (g *GroupCreateRequest) IsValid() bool {
	return len(g.Name) >= 3 && len(g.Name) <= 50 && len(g.Participants) > 0
}

type SetGroupNameRequest struct {
	Name string `json:"name"`
}

func (u *SetGroupNameRequest) IsValid() bool {
	return len(u.Name) >= 3 && len(u.Name) <= 50
}

type SetGroupPhotoRequest struct {
	Photo []byte `json:"photo"`
}

func (p *SetGroupPhotoRequest) IsValid() bool {
	return len(p.Photo) > 0
}

type AddMemberRequest struct {
	Username string `json:"username"`
}

type LeaveGroupRequest struct {
	UserID string `json:"userId"`
}
