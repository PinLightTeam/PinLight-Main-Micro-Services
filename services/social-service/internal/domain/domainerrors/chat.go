package domainerrors

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ChatAlreadyExist = func() error {
		return pnlapperror.NewConflictError("user_id", "chat already exist", nil)
	}
)
