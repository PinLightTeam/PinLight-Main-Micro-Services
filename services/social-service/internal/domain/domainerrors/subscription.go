package domainerrors

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	SubscriptionNotFound = func(id uint) error {
		return pnlapperror.NewNotFoundError("subscription", "target_id", id)
	}
	AlreadySubscribed = func(id uint) error {
		return pnlapperror.NewConflictError("target_id", "already subscribed to user", id)
	}
	CantSubscribeYourSelf = func(id uint) error {
		return pnlapperror.NewConflictError("target_id", "user can't subscribe to yourself", id)
	}
	SubscriptionBlocked = func() error {
		return pnlapperror.NewForbiddenError("subscription is not allowed due to a block between users")
	}
)
