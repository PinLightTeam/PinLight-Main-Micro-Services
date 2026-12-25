package user

import (
	"context"
	"errors"
	"strings"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

type ProfileEditor interface {
	GetProfile(context.Context, uint) (Profile, error)
	UpdateProfile(context.Context, uint, string, string) error
}

type Profile struct {
	Username string `json:"username"`
	Tag      string `json:"tag"`
	Avatar   string `json:"avatar"`
}

type UpdateProfileHandler struct{ editor ProfileEditor }

func NewUpdateProfileHandler(editor ProfileEditor) *UpdateProfileHandler {
	return &UpdateProfileHandler{editor: editor}
}

func (h *UpdateProfileHandler) Get(ctx context.Context, id uint) (Profile, error) {
	if h.editor == nil {
		return Profile{}, pnlapperror.NewServiceUnavailableError("social-service", errors.New("profile service is not configured"))
	}
	return h.editor.GetProfile(ctx, id)
}

func (h *UpdateProfileHandler) Handle(ctx context.Context, id uint, username, tag string) error {
	if h.editor == nil {
		return pnlapperror.NewServiceUnavailableError("social-service", errors.New("profile service is not configured"))
	}
	username, tag = strings.TrimSpace(username), strings.TrimSpace(tag)
	if username == "" || tag == "" {
		return pnlapperror.NewFieldValidationError("profile", "username and tag are required", "value_error", nil)
	}
	return h.editor.UpdateProfile(ctx, id, username, tag)
}
