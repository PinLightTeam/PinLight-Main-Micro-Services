package comment

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/comment"
)

// Provider — comment-service, владелец комментариев. Источник
// обязательный: без него раздел не имеет смысла, и ошибку надо
// показать, а не прятать.
type Provider interface {
	List(ctx context.Context, params comment.ListParams) (comment.Page, error)
	// Remove снимает комментарий и отдаёт его в новом состоянии:
	// панель перерисовывает строку по ответу.
	Remove(ctx context.Context, id, moderatorID uint) (comment.Comment, error)
	Restore(ctx context.Context, id uint) (comment.Comment, error)
}
