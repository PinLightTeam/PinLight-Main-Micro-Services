package key

import pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"

var (
	ApiKeyUnavailable = func() error {
		return pnlapperror.NewForbiddenError("API key unavailable")
	}
	ApiKeyRequired = func() error {
		return pnlapperror.NewForbiddenError("API key required")
	}
	ApiKeyExpired = func() error {
		return pnlapperror.NewForbiddenError("API key was expired")
	}
	ApiKeyNotFound = func() error {
		return pnlapperror.NewNotFoundError("api_key", "X-Api-Key", "Not found")
	}
)
