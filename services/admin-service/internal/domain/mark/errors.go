package mark

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	ErrNotFound = func(id uint) error {
		return apperror.NewNotFoundErrorByID("mark", id)
	}
	ErrMarkUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("mark-service", cause)
	}
)
