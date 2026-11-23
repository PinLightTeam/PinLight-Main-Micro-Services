package profile

import (
	"context"
	"errors"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Editor struct{ client *client.Client }

func NewEditor(c *client.Client) *Editor { return &Editor{client: c} }

func (e *Editor) GetProfile(ctx context.Context, id uint) (user.Profile, error) {
	p, err := e.client.GetUserProfileByID(ctx, id)
	if errors.Is(err, client.ErrNotFound) {
		return user.Profile{}, apperror.NewNotFoundErrorByID("profile", id)
	}
	if err != nil {
		return user.Profile{}, apperror.NewServiceUnavailableError("social-service", err)
	}
	return user.Profile{Username: p.Username, Tag: p.Tag, Avatar: p.Avatar}, nil
}

func (e *Editor) UpdateProfile(ctx context.Context, id uint, username, tag string) error {
	_, err := e.client.UpdateUserProfile(ctx, id, username, tag)
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, client.ErrNotFound):
		return apperror.NewNotFoundErrorByID("profile", id)
	case errors.Is(err, client.ErrUnavailable):
		return apperror.NewServiceUnavailableError("social-service", err)
	case status.Code(err) == codes.InvalidArgument:
		return apperror.NewFieldValidationError("profile", status.Convert(err).Message(), "value_error", nil)
	case status.Code(err) == codes.AlreadyExists:
		return apperror.NewConflictError("tag", status.Convert(err).Message(), tag)
	default:
		return err
	}
}
