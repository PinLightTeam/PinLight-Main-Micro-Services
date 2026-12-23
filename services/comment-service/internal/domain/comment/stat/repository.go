package stat

import (
	"context"

	pnlutils "github.com/PinLightTeam/pnl-pkg/utils/date"
)

type Repository interface {
	GetCountsByPeriod(ctx context.Context, userID uint, params pnlutils.Resolved) (int64, int64, error)
	GetAllUsersComments(ctx context.Context, userID uint) (int64, error)
}
