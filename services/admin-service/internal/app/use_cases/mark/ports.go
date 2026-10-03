package mark

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
)

// Provider — mark-service, владелец меток. Источник обязательный:
// без него раздел не имеет смысла, и ошибку надо показать, а не прятать.
type Provider interface {
	List(ctx context.Context, params mark.ListParams) (mark.Page, error)
	Get(ctx context.Context, id uint) (mark.Mark, error)
}
