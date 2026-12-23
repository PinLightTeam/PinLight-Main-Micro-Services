package reaction

import pnlerrors "github.com/PinLightTeam/pnl-pkg/errors"

var (
	AlreadyReacted = func(userID uint) error {
		return pnlerrors.NewConflictError("reaction", "user already liked this comment", userID)
	}
)
