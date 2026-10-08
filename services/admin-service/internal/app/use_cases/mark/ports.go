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

	// SetHidden снимает метку с карты или возвращает обратно и отдаёт её
	// в новом состоянии: панель перерисовывает строку по ответу.
	SetHidden(ctx context.Context, id uint, hidden bool) (mark.Mark, error)
	// Delete — мягкое удаление: данные остаются, метку можно вернуть.
	Delete(ctx context.Context, id uint) error
	Restore(ctx context.Context, id uint) (mark.Mark, error)
}
