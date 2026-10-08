package comment

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	ErrNotFound = func(id uint) error {
		return apperror.NewNotFoundErrorByID("comment", id)
	}
	// ErrConflict — комментарий уже снят либо восстанавливать нечего:
	// исходный текст не сохранён. Состояние, а не плохой запрос.
	ErrConflict = func(id uint, detail string) error {
		return apperror.NewConflictError("commentId", detail, id)
	}
	ErrCommentUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("comment-service", cause)
	}
)
