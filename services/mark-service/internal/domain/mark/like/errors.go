package like

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	AlreadyReacted = func(userID uint) error {
		return pnlerror.NewConflictError("like", "user already like this object", userID)
	}
)
