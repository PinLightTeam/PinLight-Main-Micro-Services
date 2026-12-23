package domainerrors

import (
	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
)

var (
	ContentSooLong = func(inputLength int) error {
		return pnlerror.NewFieldValidationError("context", "content soo long", "value_error.content.max_length", inputLength)
	}

	CommentNotFound = func(id uint) error {
		return pnlerror.NewNotFoundError("comment", "id", id)
	}

	CommentMaxDepthReached = func() error {
		return pnlerror.NewConflictError("comment.depth", "reach max depth for reply", "")
	}

	EntityTypeNotAllowed = func(entity string) error {
		return pnlerror.NewFieldValidationError("entityType", "entity not allowed", "value_error.entityType", entity)
	}

	CommentIsDeleted = func() error {
		return pnlerror.NewConflictError("comment.status", "is deleted", "")
	}

	// CommentContentLost — восстанавливать нечего: комментарий удалили
	// до того, как сервис начал сохранять исходный текст.
	CommentContentLost = func(id uint) error {
		return pnlerror.NewConflictError("comment.content", "original content is not stored", id)
	}

	NotCommentOwner = func() error {
		return pnlerror.NewForbiddenError("you are not the owner")
	}

	ProfileUnavailable = func(cause error) error {
		return pnlerror.NewServiceUnavailableError("profile-service", cause)
	}
)
