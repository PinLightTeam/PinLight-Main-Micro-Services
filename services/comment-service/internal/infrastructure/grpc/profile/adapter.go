package profile

import (
	"context"
	"errors"

	pnlplnprofile "github.com/PinLightTeam/pnl-pkg/grpcclients/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/domainerrors"
)

type Adapter struct {
	client *pnlplnprofile.Client
}

func NewAdapter(client *pnlplnprofile.Client) *Adapter {
	return &Adapter{
		client: client,
	}
}

func (a *Adapter) GetUserProfileByID(ctx context.Context, id uint) (*comment.UserProfile, error) {
	p, err := a.client.GetUserProfileByID(ctx, id)
	if err != nil {
		return nil, mapError(err)
	}
	return toProfile(p), nil
}

func (a *Adapter) GetUserProfileByIDs(ctx context.Context, ids []uint) ([]*comment.UserProfile, error) {
	ps, err := a.client.GetUserProfileByIDs(ctx, ids)
	if err != nil {
		return nil, mapError(err)
	}
	out := make([]*comment.UserProfile, 0, len(ps))
	for _, p := range ps {
		out = append(out, toProfile(p))
	}
	return out, nil
}

func mapError(err error) error {
	if errors.Is(err, pnlplnprofile.ErrUnavailable) {
		return domainerrors.ProfileUnavailable(err)
	}
	return err
}

func toProfile(p *pnlplnprofile.UserProfile) *comment.UserProfile {
	return &comment.UserProfile{
		ID:       p.ID,
		Username: p.Username,
		Tag:      p.Tag,
		Avatar:   p.Avatar,
		IsAdmin:  p.IsAdmin,
	}
}
