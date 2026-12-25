package domainerrors

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	FriendRequestNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundError("friend_request", "friend_id", id)
	}
	FriendshipNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundError("friendship", "friend_id", id)
	}
	RequestAlreadyExists = func(id uint) error {
		return pnlapperror.NewConflictError("friend_id", "friend request already exists", id)
	}
	AlreadyFriends = func(id uint) error {
		return pnlapperror.NewConflictError("friend_id", "users are already friends", id)
	}
	CantFriendYourSelf = func(id uint) error {
		return pnlapperror.NewConflictError("friend_id", "user can't friend yourself", id)
	}
	FriendshipBlocked = func() error {
		return pnlapperror.NewForbiddenError("friendship is not allowed due to a block between users")
	}
)
