package domainerrors

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	BlockedUserNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundError("blocked_user", "blocked_user_id", id)
	}
	UserAlreadyBlocked = func(id uint) error {
		return pnlapperror.NewConflictError("blocked_user_id", "user already blocked", id)
	}
	CantBlockYourSelf = func(id uint) error {
		return pnlapperror.NewConflictError("blocked_user_id", "user can't block yourself", id)
	}
)
