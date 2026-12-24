package progress

import (
	"context"
	"errors"

	pnlpkgprogress "github.com/PinLightTeam/pnl-pkg/grpcclients/progress"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/domainerrors"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/model"
)

type Adapter struct {
	client *pnlpkgprogress.Client
}

func NewAdapter(client *pnlpkgprogress.Client) *Adapter {
	return &Adapter{
		client: client,
	}
}

func (a *Adapter) GetUserProgress(ctx context.Context, userID uint) (*model.Progress, error) {
	up, err := a.client.GetUserProgress(ctx, userID)
	if err != nil {
		return nil, mapError(err)
	}
	return toProgress(up), nil
}

func mapError(err error) error {
	if errors.Is(err, pnlpkgprogress.ErrUnavailable) {
		return domainerrors.ProgressServiceUnavailable(err)
	}
	return err
}

func toProgress(p *pnlpkgprogress.UserExpProgress) *model.Progress {
	return &model.Progress{
		CurrentLevel:     p.CurrentLevel,
		CurrentLevelName: p.CurrentLevelName,
		CurrentXP:        p.CurrentXP,
		XPForNextLevel:   p.XPForNextLevel,
		ProgressPercent:  p.ProgressPercent,
		NextLevel: model.NextLevel{
			Level:     p.NextLevel.Level,
			LevelName: p.NextLevel.LevelName,
		},
	}
}
