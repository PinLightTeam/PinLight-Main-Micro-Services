package attraction

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
)

// Provider — mark-service, владелец справочника. Источник обязательный:
// без него раздел не имеет смысла, и ошибку надо показать, а не прятать.
type Provider interface {
	List(ctx context.Context, params attraction.ListParams) (attraction.Page, error)
	Get(ctx context.Context, id string) (attraction.Detail, error)
	Create(ctx context.Context, params attraction.CreateParams) (attraction.Detail, error)
	Update(ctx context.Context, id string, params attraction.UpdateParams) (attraction.Detail, error)
	Delete(ctx context.Context, id string) error
}
