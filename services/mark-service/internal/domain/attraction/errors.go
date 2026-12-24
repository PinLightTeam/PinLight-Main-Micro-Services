package attraction

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var ErrAlreadyExist = func(slug string) error {
	return pnlerror.NewConflictError("slug", "attraction already exist", slug)
}

var ErrNotFound = func(id any) error {
	return pnlerror.NewNotFoundErrorByID("attraction", id)
}

var (
	ErrRequired = func(field string) pnlerror.DomainError {
		return pnlerror.NewRequiredError(field)
	}

	ErrTooLong = func(field string, max int, value string) pnlerror.DomainError {
		return pnlerror.NewTooLongError(field, max, value)
	}

	ErrSlugInvalid = func(slug string) pnlerror.DomainError {
		return pnlerror.NewInvalidFormatError("slug", "lowercase latin, digits and '-'", slug)
	}

	ErrGeomInvalid = func(lon, lat float64) pnlerror.DomainError {
		return pnlerror.NewInvalidFormatError("geom", "lon [-180..180], lat [-90..90]", []float64{lon, lat})
	}

	// ErrUnknownSortField — панель прислала поле, по которому сортировать
	// нельзя. Отвечаем ошибкой, а не молча сортируем по умолчанию:
	// иначе пользователь увидит не тот порядок, который выбрал.
	ErrUnknownSortField = func(field string) pnlerror.DomainError {
		return pnlerror.NewFieldValidationError(
			"sortBy", "unknown sort field", "invalid_value", field,
		)
	}

	ErrStatusInvalid = func(value string) pnlerror.DomainError {
		return pnlerror.NewInvalidFormatError("status", "draft|published|archived", value)
	}

	ErrBlockTypeInvalid = func(field, value string) pnlerror.DomainError {
		return pnlerror.NewInvalidFormatError(field, "attribute|static", value)
	}

	ErrDurationInvalid = func(field string) pnlerror.DomainError {
		return pnlerror.NewFieldValidationError(field, "must be greater than 0", "value_error.number.not_gt", 0)
	}

	ErrPositionDuplicate = func(field string, position uint) pnlerror.DomainError {
		return pnlerror.NewFieldValidationError(field, "duplicate position", "value_error.duplicate", position)
	}
)

// ErrCoordinatesIncomplete — пришла одна координата из двух. Точку по ней
// не собрать, а подставить прежнюю значило бы передвинуть объект не туда,
// куда просили.
var ErrCoordinatesIncomplete = func() pnlerror.DomainError {
	return pnlerror.NewFieldValidationError(
		"latitude", "latitude and longitude must be sent together", "value_error.incomplete", nil,
	)
}
