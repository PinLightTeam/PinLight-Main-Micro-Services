// Package profile — профили social-service для admin-service.
package profile

import (
	"context"
	"errors"

	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/me"
)

// Profiles адаптирует общий клиент к порту use case.
type Profiles struct {
	client *pnlclient.Client
}

func NewProfiles(c *pnlclient.Client) *Profiles {
	return &Profiles{client: c}
}

func (p *Profiles) GetProfile(ctx context.Context, userID uint) (me.Profile, error) {
	profile, err := p.client.GetUserProfileByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pnlclient.ErrNotFound) {
			return me.Profile{}, me.ErrProfileNotFound
		}
		return me.Profile{}, err
	}
	return me.Profile{
		Username: profile.Username,
		Tag:      profile.Tag,
		Avatar:   profile.Avatar,
		IsAdmin:  profile.IsAdmin,
	}, nil
}
