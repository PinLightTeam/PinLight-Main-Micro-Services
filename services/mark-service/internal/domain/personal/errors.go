package personal

import (
	"fmt"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/google/uuid"
)

var (
	ErrPhotosLimit = func(photos int) error {
		return pnlerror.NewFieldValidationError(
			"photos",
			fmt.Sprintf("maximum photos %d", maxPhotos),
			"value_error.photos.limit",
			photos,
		)
	}
	ErrGroupsRequired = func(ids []uuid.UUID) error {
		return pnlerror.NewFieldValidationError(
			"groups",
			"minimum 1 groups required",
			"value_error.groups.required",
			ids,
		)
	}
	ErrStorageOperation = func(operation string, cause error) error {
		return pnlerror.WrapInternalError(
			fmt.Sprintf("storage %s failed", operation),
			cause,
		)
	}

	ErrAlreadyExistGroup = func(name string) error {
		return pnlerror.NewAlreadyExistsError("name", name)
	}

	ErrNotFoundGroup = func(val any) error {
		return pnlerror.NewNotFoundErrorByID("group", val)
	}
	ErrNotFoundMark = func(val any) error {
		return pnlerror.NewNotFoundErrorByID("personal_mark", val)
	}
	ErrOwnerShip = func() error {
		return pnlerror.NewForbiddenError("you are not owner")
	}
	ErrGroupColorInvalid = func(color string) error {
		return pnlerror.NewFieldValidationError(
			"color",
			"color must be a hex code like #RRGGBB",
			"value_error.color.invalid",
			color,
		)
	}
	ErrGroupIconInvalid = func(icon string) error {
		return pnlerror.NewFieldValidationError(
			"icon",
			fmt.Sprintf("icon name must be at most %d characters", maxGroupIconLen),
			"value_error.icon.invalid",
			icon,
		)
	}
	// ErrGroupIDTaken — переданный клиентом UUID уже занят. Отдаётся как
	// конфликт: повторная отправка той же офлайн-группы не должна молча
	// подменять существующую запись.
	ErrGroupIDTaken = func(id uuid.UUID) error {
		return pnlerror.NewAlreadyExistsError("id", id.String())
	}
	ErrGroupIDGeneration = func(cause error) error {
		return pnlerror.WrapInternalError("generate group id failed", cause)
	}
	ErrGroupNotEmpty = func(marks int64) error {
		return pnlerror.NewFieldValidationError(
			"group",
			fmt.Sprintf("group still contains %d mark(s)", marks),
			"value_error.group.not_empty",
			marks,
		)
	}
)
