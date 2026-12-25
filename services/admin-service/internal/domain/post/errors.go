package post

import (
	"fmt"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

var (
	ErrNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("post", id)
	}
	// ErrVersionConflict — пост успели изменить, пока его правили.
	ErrVersionConflict = func(expected, actual uint) error {
		return pnlapperror.NewConflictError("version",
			fmt.Sprintf("post was modified: expected version %d, current %d", expected, actual), actual)
	}
	ErrAlreadyPublished = func(id uint) error {
		return pnlapperror.NewConflictError("status", "post already published", id)
	}
	ErrNotScheduled = func(id uint) error {
		return pnlapperror.NewConflictError("status", "post is not scheduled", id)
	}
	ErrDeliveryNotFailed = func(id uint) error {
		return pnlapperror.NewConflictError("delivery", "post delivery has not failed", id)
	}
	ErrDeletePublished = func(id uint) error {
		return pnlapperror.NewConflictError("status", "published post cannot be deleted", id)
	}
	// ErrAttachmentsLocked — состав альбома в канале после отправки не
	// поменять: Telegram правит только подпись и отдельные медиа.
	ErrAttachmentsLocked = func() error {
		return pnlapperror.NewConflictError("attachments", "attachments of a published post cannot be changed", nil)
	}
	ErrEmptyPost = func() error {
		return pnlapperror.NewFieldValidationError("text", "post must have text or attachments", "value_error", nil)
	}
	ErrTextTooLong = func(limit, actual int) error {
		return pnlapperror.NewFieldValidationError("text",
			fmt.Sprintf("text is too long: %d characters, max %d", actual, limit), "string_too_long", actual)
	}
	ErrTitleTooLong = func(actual int) error {
		return pnlapperror.NewFieldValidationError("title",
			fmt.Sprintf("title is too long: %d characters, max %d", actual, MaxTitleLength), "string_too_long", actual)
	}
	ErrInvalidLayout = func(value string) error {
		return pnlapperror.NewInvalidFormatError("layout", "group or slider", value)
	}
	ErrSliderTooSmall = func(actual int) error {
		return pnlapperror.NewFieldValidationError("layout",
			fmt.Sprintf("slider needs at least %d attachments, got %d", MinSliderAttachments, actual), "value_error", actual)
	}
	// ErrLayoutLocked — сообщение в канале уже отправлено группой или
	// слайдером, превратить одно в другое Telegram не даёт.
	ErrLayoutLocked = func() error {
		return pnlapperror.NewConflictError("layout", "layout of a published post cannot be changed", nil)
	}
	ErrInvalidFormat = func(value string) error {
		return pnlapperror.NewInvalidFormatError("format", "html or markdown", value)
	}
	ErrInvalidButton = func(detail string) error {
		return pnlapperror.NewFieldValidationError("buttons", detail, "value_error", nil)
	}
	ErrTooManyButtonRows = func(actual int) error {
		return pnlapperror.NewFieldValidationError("buttons",
			fmt.Sprintf("too many button rows: %d, max %d", actual, MaxButtonRows), "too_many", actual)
	}
	// ErrButtonsInAlbum — к альбому Telegram кнопки не прикрепляет:
	// с кнопками несколько вложений отправляются слайдшоу.
	ErrButtonsInAlbum = func() error {
		return pnlapperror.NewFieldValidationError("buttons",
			"buttons cannot be attached to an album: use slider layout", "value_error", nil)
	}
	ErrInvalidEncoding = func(field string) error {
		return pnlapperror.NewFieldValidationError(field, "value must be valid UTF-8", "value_error", nil)
	}
	ErrInvalidMarkup = func(detail string) error {
		return pnlapperror.NewFieldValidationError("text", "invalid Telegram HTML: "+detail, "value_error", nil)
	}
	ErrTooManyAttachments = func(actual int) error {
		return pnlapperror.NewFieldValidationError("files",
			fmt.Sprintf("too many attachments: %d, max %d", actual, MaxAttachments), "too_many", actual)
	}
	ErrUnknownAttachment = func(id uint) error {
		return pnlapperror.NewFieldValidationError("order",
			fmt.Sprintf("attachment %d does not belong to the post", id), "value_error", id)
	}
	// ErrInvalidOrder — order ссылается на элемент дважды, на несуществующий
	// или забывает присланный: молча терять файлы нельзя.
	ErrInvalidOrder = func(detail string) error {
		return pnlapperror.NewFieldValidationError("order", detail, "value_error", nil)
	}
	ErrInvalidURL = func(value string) error {
		return pnlapperror.NewFieldValidationError("urls", "photo URL must be http(s)", "value_error", value)
	}
	ErrUnsupportedFile = func(fileName, mimeType string) error {
		return pnlapperror.NewInvalidMimeTypeError("files",
			[]string{"image/jpeg", "image/png", "image/webp", "video/mp4"}, fmt.Sprintf("%s: %s", fileName, mimeType))
	}
	ErrFileTooLarge = func(fileName string, limit int64) error {
		return pnlapperror.NewFieldValidationError("files",
			fmt.Sprintf("%s is larger than %d MB", fileName, limit>>20), "file_too_large", fileName)
	}
	ErrScheduleInPast = func() error {
		return pnlapperror.NewFieldValidationError("scheduledAt", "scheduled time must be in the future", "value_error", nil)
	}
	ErrScheduleTooFar = func() error {
		return pnlapperror.NewFieldValidationError("scheduledAt", "scheduled time is more than a year ahead", "value_error", nil)
	}
	ErrStorageUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("storage", cause)
	}
)
