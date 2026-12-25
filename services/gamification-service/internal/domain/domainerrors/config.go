package domainerrors

import pnlerror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ErrConfigNotFount = func(event string) error {
		return pnlerror.NewNotFoundError("config", "event", event)
	}
	ErrRuleNotFount = func(event string) error {
		return pnlerror.NewNotFoundError("event_rule", "event_type", event)
	}
	ErrConfigNotActive = func(event string) error {
		return pnlerror.NewFieldValidationError("event", "eventConfig is not active", "value_error.event.inactive", event)
	}

	ErrDailyLimitReached = func(limit uint) error {
		return pnlerror.NewFieldValidationError("dailyLimit", "daily limit reached", "value_error.dailyLimit.reached", limit)
	}
	ErrAlreadyEarnedForSource = func() error {
		return pnlerror.NewFieldValidationError("sourceID", "xp already earned for this source", "value_error.source_id.earned", "")
	}
)
