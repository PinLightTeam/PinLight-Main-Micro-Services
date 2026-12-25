package chat

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrChatNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundErrorByID("chat", id)
	}
	ErrSelfDirectChat = func(id uint) error {
		return pnlapperror.NewConflictError("user_id", "can't open self chat", id)
	}
	ErrLowMembers = func(min uint) error {
		return pnlapperror.NewConflictError("peersIds", "can't open low members", min)

	}
	ErrDuplicateMembers = func(ids []uint) error {
		return pnlapperror.NewConflictError("peersIds", "can't open duplicate members", ids)
	}
	ErrNotParticipant = func() error {
		return pnlapperror.NewForbiddenError("You are not a participant in this chat.")
	}
	ErrBlocked = func() error {
		return pnlapperror.NewForbiddenError("chat is not allowed due to a block between users")
	}
	ErrNotChatOwner = func() error {
		return pnlapperror.NewForbiddenError("only the owner can delete a group chat; use leave instead")
	}
	ErrCantLeaveDirect = func() error {
		return pnlapperror.NewConflictError("chat_id", "can't leave a direct chat", 0)
	}
	ErrEmptyMessage = func() error {
		return pnlapperror.NewRequiredError("content")
	}
	ErrMessageTooLong = func(maxLen int, value string) error {
		return pnlapperror.NewTooLongError("content", maxLen, value)
	}
)
