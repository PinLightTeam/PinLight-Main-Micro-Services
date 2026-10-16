package push

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	// ErrNoDevices — доставлять некуда: пользователь не входил с устройства
	// с включёнными push либо удалил приложение.
	ErrNoDevices = func(userID uint) error {
		return apperror.NewNotFoundError("devices", "userId", userID)
	}
	// ErrBroadcastInProgress — прошлая рассылка ещё идёт. Состояние,
	// а не плохой запрос: повторить можно, когда она закончится.
	ErrBroadcastInProgress = func(detail string) error {
		return apperror.NewConflictError("broadcast", detail, nil)
	}
	ErrInvalidPush = func(detail string) error {
		return apperror.NewFieldValidationError("push", detail, "value_error", nil)
	}
	ErrNotificationUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("notification-service", cause)
	}
)
