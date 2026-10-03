package category

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
)

// Provider — mark-service, владелец категорий. В отличие от статистики
// карточки этот источник обязательный: без него раздел не имеет смысла,
// и ошибку надо показать, а не прятать.
type Provider interface {
	List(ctx context.Context) ([]category.Category, error)
	// Search — отбор по названию для выпадающего списка.
	Search(ctx context.Context, query string, limit int) ([]category.Category, error)
	Get(ctx context.Context, id uint) (category.Category, error)
	Create(ctx context.Context, params category.CreateParams) (category.Category, error)
	Update(ctx context.Context, id uint, params category.UpdateParams) (category.Category, error)
	Delete(ctx context.Context, id uint) error
}
