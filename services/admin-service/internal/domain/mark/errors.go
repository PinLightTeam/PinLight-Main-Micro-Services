package mark

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("mark", id)
	}
	ErrMarkUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("mark-service", cause)
	}
	// ErrDeleted — удалённую метку нельзя скрыть или показать:
	// сначала её нужно восстановить.
	ErrDeleted = func(id uint) error {
		return pnlapperror.NewConflictError("markId", "mark is deleted", id)
	}
)
