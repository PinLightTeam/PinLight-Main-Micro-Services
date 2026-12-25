package user

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrUserNotFound = func(id int64) error {
		return pnlapperror.NewNotFoundErrorByID("user", id)
	}
	ErrAuthUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("auth-service", cause)
	}
)
