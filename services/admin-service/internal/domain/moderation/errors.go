package moderation

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	ErrNotFound = func(id uint) error {
		return apperror.NewNotFoundErrorByID("moderation case", id)
	}
	// ErrConflict — тикет уже закрыт решением: назначать его некому.
	ErrConflict = func(id uint, detail string) error {
		return apperror.NewConflictError("caseId", detail, id)
	}
	// ErrInvalidAssignee — исполнитель не модератор или выше.
	ErrInvalidAssignee = func(moderatorID uint, detail string) error {
		return apperror.NewFieldValidationError("moderatorId", detail, "invalid_assignee", moderatorID)
	}
	ErrModerationUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("moderation-service", cause)
	}
)
