package category

import (
	"fmt"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
)

var (
	ErrNotFound = func(id uint) error {
		return apperror.NewNotFoundErrorByID("category", id)
	}
	ErrMarkUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("mark-service", cause)
	}
	// Категорию с метками удалить нельзя — её выключают через isActive.
	ErrInUse = func(id uint, detail string) error {
		return apperror.NewConflictError("categoryId", detail, id)
	}
	ErrAlreadyExists = func(name string) error {
		return apperror.NewAlreadyExistsError("categoryName", name)
	}
	ErrInvalid = func(detail string) error {
		return apperror.NewInvalidFormatError("category", "valid category", fmt.Sprint(detail))
	}
)
