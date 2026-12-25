package domainerrors

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrLevelNotFount = func(level uint) error {
		return pnlerror.NewNotFoundError("levels", "level", level)
	}
)
