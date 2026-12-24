package moderation

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("moderation case", id)
	}
	// ErrConflict — тикет уже закрыт решением: назначать его некому.
	ErrConflict = func(id uint, detail string) error {
		return pnlapperror.NewConflictError("caseId", detail, id)
	}
	// ErrInvalidAssignee — исполнитель не модератор или выше.
	ErrInvalidAssignee = func(moderatorID uint, detail string) error {
		return pnlapperror.NewFieldValidationError("moderatorId", detail, "invalid_assignee", moderatorID)
	}
	ErrModerationUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("moderation-service", cause)
	}
)
