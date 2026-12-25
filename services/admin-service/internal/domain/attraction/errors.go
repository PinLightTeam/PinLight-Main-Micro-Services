package attraction

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrNotFound = func(id string) error {
		return pnlapperror.NewNotFoundErrorByID("attraction", id)
	}
	ErrUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("mark-service", cause)
	}
	// Slug уникален среди неудалённых: он попадает в публичные ссылки.
	ErrSlugTaken = func(slug string) error {
		return pnlapperror.NewConflictError("slug", "attraction slug already taken", slug)
	}
	// ErrInvalid — mark-service отверг данные. Проверки живут там, поэтому
	// текст берём его: дублировать правила здесь значило бы разъезжаться
	// с ним при каждой правке.
	ErrInvalid = func(detail string) error {
		return pnlapperror.NewInvalidFormatError("attraction", "valid attraction", detail)
	}
)
