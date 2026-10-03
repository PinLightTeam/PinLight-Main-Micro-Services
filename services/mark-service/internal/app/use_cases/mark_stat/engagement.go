package mark_stat

import (
	"context"

	"go.uber.org/zap"
)

// EngagementGetter — реакции, полученные пользователем на его метках.
type EngagementGetter interface {
	GetUserLikesReceived(ctx context.Context, userID uint) (int64, error)
	GetUserSharesReceived(ctx context.Context, userID uint) (int64, error)
}

type LikesReceivedHandler struct {
	getter EngagementGetter

	logger *zap.Logger
}

func NewLikesReceivedHandler(getter EngagementGetter, logger *zap.Logger) *LikesReceivedHandler {
	return &LikesReceivedHandler{getter: getter, logger: logger}
}

func (h *LikesReceivedHandler) Handle(ctx context.Context, userID uint) (int64, error) {
	h.logger.Info("Handle likes received", zap.Uint("user_id", userID))
	return h.getter.GetUserLikesReceived(ctx, userID)
}

type SharesReceivedHandler struct {
	getter EngagementGetter

	logger *zap.Logger
}

func NewSharesReceivedHandler(getter EngagementGetter, logger *zap.Logger) *SharesReceivedHandler {
	return &SharesReceivedHandler{getter: getter, logger: logger}
}

func (h *SharesReceivedHandler) Handle(ctx context.Context, userID uint) (int64, error) {
	h.logger.Info("Handle shares received", zap.Uint("user_id", userID))
	return h.getter.GetUserSharesReceived(ctx, userID)
}
