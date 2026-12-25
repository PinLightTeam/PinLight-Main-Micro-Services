package cases

import (
	"fmt"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

var (
	ErrCaseNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("moderation case", id)
	}
	ErrCaseRequired = func() error {
		return pnlapperror.NewRequiredError("case")
	}
	ErrCaseVerdictInvalid = func() error {
		return pnlapperror.NewFieldValidationError("verdict", "must contain 1 to 2000 characters", "value_error", nil)
	}
	ErrCaseSnapshotInvalid = func() error {
		return pnlapperror.NewFieldValidationError(
			"snapshot", "must be valid JSON", "value_error.json", nil,
		)
	}
	ErrCaseStatusUnavailable = func(status string) error {
		return pnlapperror.NewFieldValidationError(
			"status", "status is not allowed", "value_error", status,
		)
	}
	ErrCaseEntityUnsupported = func(entityType string) error {
		return pnlapperror.NewFieldValidationError("entityType", "moderation of this entity type is not supported", "value_error", entityType)
	}
	ErrCaseAlreadyReviewed = func(id uint, status Status) error {
		return pnlapperror.NewConflictError(
			"status",
			fmt.Sprintf("moderation case %d is already %s", id, status),
			string(status),
		)
	}
	ErrContentUnavailable = func(entityType string, cause error) error {
		return pnlapperror.NewServiceUnavailableError(entityType+"-service", cause)
	}
	ErrCaseDatabase = func(operation string, cause error) error {
		return pnlapperror.WrapInternalError(
			fmt.Sprintf("moderation case %s failed", operation),
			cause,
		)
	}
)

var (
	ErrAssigneeNotModerator = func(userID uint) error {
		return pnlapperror.NewFieldValidationError(
			"moderatorId", "user must have moderator role or higher", "value_error.role", userID,
		)
	}
	ErrAccessUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("auth-service", cause)
	}
	ErrCaseModeratorRequired = func() error {
		return pnlapperror.NewRequiredError("moderatorId")
	}
	ErrReassignmentForbidden = func() error {
		return pnlapperror.NewForbiddenError("reassignment requires permission and a higher rank")
	}
	ErrModeratorRequired = func() error {
		return pnlapperror.NewForbiddenError("moderator role or higher is required")
	}
)
