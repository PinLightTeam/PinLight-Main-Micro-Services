package domainerrors

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ProfileNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundError("profile", "user_id", id)
	}
	ProfileAlreadyExists = func(id uint) error {
		return pnlapperror.NewConflictError("profile", "user_id", id)
	}
	TagAlreadyTaken = func(tag string) error {
		return pnlapperror.NewConflictError("profile", "tag", tag)
	}
	ProgressServiceUnavailable = func(err error) error {
		return pnlapperror.NewServiceUnavailableError("gamification-service", err)
	}
	MarkServiceUnavailable = func(err error) error {
		return pnlapperror.NewServiceUnavailableError("mark_action-service", err)
	}
	DateValidationErr = func(field, message string, value interface{}) error {
		return pnlapperror.NewFieldValidationError(field, message, "value_error", value)
	}
)
