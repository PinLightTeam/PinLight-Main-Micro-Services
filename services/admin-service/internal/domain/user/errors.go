package user

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	ErrUserNotFound = func(id int64) error {
		return apperror.NewNotFoundErrorByID("user", id)
	}
	ErrAuthUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("auth-service", cause)
	}
)
