package category

import (
	"fmt"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

var (
	ErrNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("category", id)
	}
	ErrMarkUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("mark-service", cause)
	}
	// Категорию с метками удалить нельзя — её выключают через isActive.
	ErrInUse = func(id uint, detail string) error {
		return pnlapperror.NewConflictError("categoryId", detail, id)
	}
	ErrAlreadyExists = func(name string) error {
		return pnlapperror.NewAlreadyExistsError("categoryName", name)
	}
	ErrInvalid = func(detail string) error {
		return pnlapperror.NewInvalidFormatError("category", "valid category", fmt.Sprint(detail))
	}
)
