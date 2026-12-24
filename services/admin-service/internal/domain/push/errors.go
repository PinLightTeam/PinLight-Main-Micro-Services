package push

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	// ErrNoDevices — доставлять некуда: пользователь не входил с устройства
	// с включёнными push либо удалил приложение.
	ErrNoDevices = func(userID uint) error {
		return pnlapperror.NewNotFoundError("devices", "userId", userID)
	}
	// ErrBroadcastInProgress — прошлая рассылка ещё идёт. Состояние,
	// а не плохой запрос: повторить можно, когда она закончится.
	ErrBroadcastInProgress = func(detail string) error {
		return pnlapperror.NewConflictError("broadcast", detail, nil)
	}
	ErrInvalidPush = func(detail string) error {
		return pnlapperror.NewFieldValidationError("push", detail, "value_error", nil)
	}
	ErrNotificationUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("notification-service", cause)
	}
)
