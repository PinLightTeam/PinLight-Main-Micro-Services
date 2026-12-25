package domainerrors

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	XPRewardNotFoundError = func(id uint) error {
		return pnlerror.NewNotFoundErrorByID("xp_reward", id)
	}
)
