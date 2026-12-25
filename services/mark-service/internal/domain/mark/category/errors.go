package category

import (
	"fmt"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
)

// Category validation domainerrors
var (
	ErrCategoryNameRequired = func() error {
		return pnlerror.NewRequiredError("categoryName")
	}

	ErrCategoryNameTooLong = func(name string) error {
		return pnlerror.NewTooLongError("categoryName", 64, name)
	}

	ErrCategoryAlreadyExists = func(name string) error {
		return pnlerror.NewAlreadyExistsError("categoryName", name)
	}

	// Категорию с метками не удаляем: ссылки остались бы битыми.
	ErrCategoryInUse = func(id uint, marks int64) error {
		return pnlerror.NewConflictError(
			"categoryId",
			fmt.Sprintf("категория используется в %d метках", marks),
			id,
		)
	}

	ErrCategoryColorRequired = func() error {
		return pnlerror.NewRequiredError("color")
	}

	ErrCategoryColorInvalid = func(color string) error {
		return pnlerror.NewInvalidFormatError("color", "hex (#RRGGBB)", color)
	}

	ErrCategoryIconRequired = func() error {
		return pnlerror.NewRequiredError("icon")
	}

	ErrCategoryIconInvalid = func() error {
		return pnlerror.NewInvalidImageError("icon")
	}

	ErrCategoryIconMimeType = func(mimeType string) error {
		return pnlerror.NewInvalidMimeTypeError(
			"icon",
			[]string{"image/jpeg", "image/png", "image/webp", "image/svg+xml"},
			mimeType,
		)
	}

	ErrCategoryNotFound = func(value any) error {
		return pnlerror.NewNotFoundError("category", "categoryId", value)
	}
)

// Business domain errors

var (
	ErrCannotDeleteActiveCategory = func(categoryName string, markCount int) error {
		return pnlerror.NewConflictError(
			"categoryId",
			fmt.Sprintf("cannot delete category '%s' with %d active marks", categoryName, markCount),
			nil,
		)
	}
)

// Infrastructure domainerrors
var (
	ErrDatabaseQuery = func(operation string, cause error) error {
		return pnlerror.WrapInternalError(
			fmt.Sprintf("database %s failed", operation),
			cause,
		)
	}

	ErrStorageOperation = func(operation string, cause error) error {
		return pnlerror.WrapInternalError(
			fmt.Sprintf("storage %s failed", operation),
			cause,
		)
	}
)
