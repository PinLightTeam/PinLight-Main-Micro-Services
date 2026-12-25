package domainerrors

import (
	"fmt"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
)

// Mark validation errors
var (
	ErrMarkNotFound = func(id int) error {
		return pnlerror.NewNotFoundErrorByID("mark_action", id)
	}
	ErrMarkNameRequired = func() error {
		return pnlerror.NewRequiredError("markName")
	}

	ErrMarkNameTooShort = func(name string) error {
		return pnlerror.NewFieldValidationError(
			"markName",
			"must be at least 3 characters",
			"value_error.any_str.min_length",
			name,
		)
	}

	ErrMarkNameTooLong = func(name string) error {
		return pnlerror.NewTooLongError("markName", 100, name)
	}

	ErrInvalidDuration = func(duration int) error {
		return pnlerror.NewFieldValidationError(
			"duration",
			"must be one of: 12, 24, 36, 48 hours",
			"value_error.invalid_choice",
			duration,
		)
	}

	ErrStartAtTooOld = func(maxDays int) error {
		return pnlerror.NewFieldValidationError(
			"startAt",
			fmt.Sprintf("cannot be more than %d days in the past", maxDays),
			"value_error.date.past_limit",
			nil,
		)
	}

	ErrStartAtTooFuture = func(maxDays int) error {
		return pnlerror.NewFieldValidationError(
			"startAt",
			fmt.Sprintf("cannot be more than %d days in the future", maxDays),
			"value_error.date.future_limit",
			nil,
		)
	}

	ErrPhotosRequired = func() error {
		return pnlerror.NewRequiredError("photos")
	}

	ErrTooManyPhotos = func(count, max int) error {
		return pnlerror.NewFieldValidationError(
			"photos",
			fmt.Sprintf("maximum %d photos allowed, got %d", max, count),
			"value_error.list.max_length",
			count,
		)
	}

	ErrPhotoInvalidMimeType = func(index int, mimeType string) error {
		return pnlerror.NewFieldValidationError(
			fmt.Sprintf("photos[%d]", index),
			"must be image/jpeg, image/png, or image/webp",
			"value_error.mime_type",
			mimeType,
		)
	}

	ErrPhotoInvalidImage = func(index int) error {
		return pnlerror.NewFieldValidationError(
			fmt.Sprintf("photos[%d]", index),
			"file is not a valid image",
			"value_error.image",
			nil,
		)
	}

	ErrCategoryNotActive = func(categoryId uint) error {
		return pnlerror.NewFieldValidationError(
			"categoryId",
			"category is not active",
			"value_error.category.inactive",
			categoryId,
		)
	}
	ErrLikeAlreadySet = func() error {
		return pnlerror.NewConflictError("like", "like for this mark_action already set", "")
	}
)

// Mark business errors

var (
	ErrDailyMarkLimitExceeded = func(limit int) error {
		return pnlerror.NewConflictError(
			"userId",
			fmt.Sprintf("daily mark_action creation limit exceeded (%d marks per day)", limit),
			nil,
		)
	}
)
