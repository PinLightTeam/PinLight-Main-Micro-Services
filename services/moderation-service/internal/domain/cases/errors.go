package cases

import (
	"fmt"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
)

var (
	ErrCaseNotFound = func(id uint) error {
		return apperror.NewNotFoundErrorByID("moderation case", id)
	}
	ErrCaseRequired = func() error {
		return apperror.NewRequiredError("case")
	}
	ErrCaseVerdictInvalid = func() error {
		return apperror.NewFieldValidationError("verdict", "must contain 1 to 2000 characters", "value_error", nil)
	}
	ErrCaseSnapshotInvalid = func() error {
		return apperror.NewFieldValidationError(
			"snapshot", "must be valid JSON", "value_error.json", nil,
		)
	}
	ErrCaseStatusUnavailable = func(status string) error {
		return apperror.NewFieldValidationError(
			"status", "status is not allowed", "value_error", status,
		)
	}
	ErrCaseEntityUnsupported = func(entityType string) error {
		return apperror.NewFieldValidationError("entityType", "moderation of this entity type is not supported", "value_error", entityType)
	}
	ErrCaseAlreadyReviewed = func(id uint, status Status) error {
		return apperror.NewConflictError(
			"status",
			fmt.Sprintf("moderation case %d is already %s", id, status),
			string(status),
		)
	}
	ErrContentUnavailable = func(entityType string, cause error) error {
		return apperror.NewServiceUnavailableError(entityType+"-service", cause)
	}
	ErrCaseDatabase = func(operation string, cause error) error {
		return apperror.WrapInternalError(
			fmt.Sprintf("moderation case %s failed", operation),
			cause,
		)
	}
)

var (
	ErrAssigneeNotModerator = func(userID uint) error {
		return apperror.NewFieldValidationError(
			"moderatorId", "user must have moderator role or higher", "value_error.role", userID,
		)
	}
	ErrAccessUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("auth-service", cause)
	}
	ErrCaseModeratorRequired = func() error {
		return apperror.NewRequiredError("moderatorId")
	}
	ErrReassignmentForbidden = func() error {
		return apperror.NewForbiddenError("reassignment requires permission and a higher rank")
	}
	ErrModeratorRequired = func() error {
		return apperror.NewForbiddenError("moderator role or higher is required")
	}
)
