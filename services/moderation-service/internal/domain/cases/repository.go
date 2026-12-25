package cases

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
)

type Filter struct {
	Pagination pnlpagination.Params
	Status     *Status
	EntityType *string
}

type Repository interface {
	Create(ctx context.Context, obj *Model) error
	GetByID(ctx context.Context, id uint) (*Model, error)
	GetList(ctx context.Context, filter Filter) ([]Model, int64, error)
	Update(ctx context.Context, obj *Model) error
	Review(ctx context.Context, id uint, status Status, moderatorID uint, verdict string) error
	Reject(ctx context.Context, id uint, moderatorID uint, verdict string, deactivate func(*Model) error) (*Model, error)
	// Assign закрепляет незакрытый тикет за модератором и переводит его в pending.
	Assign(ctx context.Context, id uint, moderatorID uint, expectedModeratorID *uint) error
	Delete(ctx context.Context, id uint) error
}
