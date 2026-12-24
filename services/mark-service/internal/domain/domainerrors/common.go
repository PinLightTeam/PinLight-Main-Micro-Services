package domainerrors

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrPermissionDenied = func() error {
		return pnlerror.NewForbiddenError("forbidden")
	}
	ProfileUnavailable = func(cause error) error {
		return pnlerror.NewServiceUnavailableError("profile-service", cause)
	}
)
