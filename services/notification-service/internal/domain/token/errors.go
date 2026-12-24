package token

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrAlreadyExist = func(val string) error {
		return pnlapperror.NewAlreadyExistsError("token", val)
	}
	ErrNotFoundUserToken = func(userID uint) error {
		return pnlapperror.NewNotFoundError("user_devices", "user_id", userID)
	}
	ErrNotFoundDevice = func(deviceID string) error {
		return pnlapperror.NewNotFoundError("user_devices", "device_id", deviceID)
	}
	ErrInvalidPlatform = func(val string) error {
		return pnlapperror.NewInvalidFormatError("platform", "android|ios|web", val)
	}
	ErrUnknownKind = func(val string) error {
		return pnlapperror.NewInvalidFormatError("kind", "chat|comment|subscriber", val)
	}
)
