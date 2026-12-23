package domainerrors

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrProgressNotFount = func(userID uint) error {
		return pnlerror.NewNotFoundError("user_progress", "user_id", userID)
	}
)
