package domainerrors

import (
	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
)

var (
	AchievementAlreadyExistError = func(code string) error {
		return pnlerror.NewAlreadyExistsError("code", code)
	}
	AchievementNotFoundError = func(field string, val interface{}) error {
		return pnlerror.NewNotFoundError("achievement", field, val)
	}
	AchievementAlreadyUnlockedError = func(id uint) error {
		return pnlerror.NewConflictError("achievement", "achievement already unlocked", id)
	}
	ErrAchievementIconRequired = func() error {
		return pnlerror.NewFieldValidationError(
			"icon",
			"field required",
			"value_error.icon.required",
			"",
		)
	}
	ErrAchievementIconInvalid = func(icon string) error {
		return pnlerror.NewFieldValidationError(
			"icon",
			"icon name must be at most 128 characters",
			"value_error.icon.invalid",
			icon,
		)
	}
)
