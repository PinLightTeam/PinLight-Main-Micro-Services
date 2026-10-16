// Package me — текущий пользователь панели: профиль из social-service
// и права из заголовков gateway.
package me

import (
	"context"
	"errors"

	"go.uber.org/zap"
)

// Profile — публичный профиль пользователя.
type Profile struct {
	Username string
	Tag      string
	Avatar   string
	IsAdmin  bool
}

// ErrProfileNotFound — профиль ещё не заведён: он создаётся событием
// регистрации и может отставать.
var ErrProfileNotFound = errors.New("profile not found")

// ProfileProvider — social-service, владелец профилей.
type ProfileProvider interface {
	GetProfile(ctx context.Context, userID uint) (Profile, error)
}

type Query struct {
	UserID uint
	// Username из заголовка gateway — запасное имя, если social молчит.
	Username    string
	Roles       []string
	Permissions []string
}

type Result struct {
	UserID  uint
	Profile Profile
	// ProfileLoaded — false, если social недоступен или профиля нет:
	// шапка покажет имя из токена, а права всё равно придут.
	ProfileLoaded bool
	Roles         []string
	Permissions   []string
}

type Handler struct {
	profiles ProfileProvider
	logger   *zap.Logger
}

// NewHandler принимает nil-провайдер: без адреса social панель
// продолжает работать с именем из токена.
func NewHandler(profiles ProfileProvider, logger *zap.Logger) *Handler {
	return &Handler{profiles: profiles, logger: logger}
}

// Handle не падает из-за social: без прав панель бесполезна, а без
// аватара — нет.
func (h *Handler) Handle(ctx context.Context, q Query) Result {
	res := Result{
		UserID:      q.UserID,
		Profile:     Profile{Username: q.Username},
		Roles:       q.Roles,
		Permissions: q.Permissions,
	}
	if h.profiles == nil {
		return res
	}

	profile, err := h.profiles.GetProfile(ctx, q.UserID)
	switch {
	case err == nil:
		res.Profile = profile
		res.ProfileLoaded = true
	case errors.Is(err, ErrProfileNotFound):
		h.logger.Info("profile not found for admin user", zap.Uint("user_id", q.UserID))
	default:
		h.logger.Warn("profile unavailable for admin user", zap.Uint("user_id", q.UserID), zap.Error(err))
	}
	return res
}
