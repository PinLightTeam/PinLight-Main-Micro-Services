package attraction

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"

var (
	ErrNotFound = func(id string) error {
		return apperror.NewNotFoundErrorByID("attraction", id)
	}
	ErrUnavailable = func(cause error) error {
		return apperror.NewServiceUnavailableError("mark-service", cause)
	}
	// Slug уникален среди неудалённых: он попадает в публичные ссылки.
	ErrSlugTaken = func(slug string) error {
		return apperror.NewConflictError("slug", "attraction slug already taken", slug)
	}
	// ErrInvalid — mark-service отверг данные. Проверки живут там, поэтому
	// текст берём его: дублировать правила здесь значило бы разъезжаться
	// с ним при каждой правке.
	ErrInvalid = func(detail string) error {
		return apperror.NewInvalidFormatError("attraction", "valid attraction", detail)
	}
)
