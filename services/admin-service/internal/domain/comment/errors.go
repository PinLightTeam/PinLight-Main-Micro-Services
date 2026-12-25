package comment

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("comment", id)
	}
	// ErrConflict — комментарий уже снят либо восстанавливать нечего:
	// исходный текст не сохранён. Состояние, а не плохой запрос.
	ErrConflict = func(id uint, detail string) error {
		return pnlapperror.NewConflictError("commentId", detail, id)
	}
	ErrCommentUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("comment-service", cause)
	}
)
