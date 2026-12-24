package stats

import (
	"context"

	pnlprogressclient "github.com/PinLightTeam/pnl-pkg/grpcclients/progress"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

// Progress адаптирует клиент ProgressService к порту use case.
type Progress struct {
	client *pnlprogressclient.Client
}

func NewProgress(client *pnlprogressclient.Client) *Progress {
	return &Progress{client: client}
}

func (p *Progress) Progress(ctx context.Context, userID int64) (*user.Progress, error) {
	res, err := p.client.GetUserProgress(ctx, uint(userID))
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}

	return &user.Progress{
		Level:       int(res.CurrentLevel),
		LevelName:   res.CurrentLevelName,
		CurrentExp:  int(res.CurrentXP),
		ExpToNext:   int(res.XPForNextLevel),
		ProgressPct: res.ProgressPercent,
	}, nil
}
