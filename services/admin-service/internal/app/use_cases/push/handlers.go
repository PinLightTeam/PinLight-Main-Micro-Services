package push

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/push"
)

// Хендлеры тонкие: доставка и правила устройств живут в notification-service.
// Здесь только журнал — кто и что отправил.

type SendToUserHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewSendToUserHandler(provider Provider, logger *zap.Logger) *SendToUserHandler {
	return &SendToUserHandler{provider: provider, logger: logger}
}

func (h *SendToUserHandler) Handle(ctx context.Context, senderID, userID uint, p push.Push) (push.Result, error) {
	res, err := h.provider.SendToUser(ctx, userID, p)
	if err != nil {
		return push.Result{}, err
	}

	h.logger.Info("admin push sent to user",
		zap.Uint("sender_id", senderID), zap.Uint("user_id", userID),
		zap.String("title", p.Title), zap.Int("sent", res.Sent), zap.Int("devices", res.Devices))
	return res, nil
}

type BroadcastHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewBroadcastHandler(provider Provider, logger *zap.Logger) *BroadcastHandler {
	return &BroadcastHandler{provider: provider, logger: logger}
}

func (h *BroadcastHandler) Handle(ctx context.Context, senderID uint, p push.Push) (int, error) {
	devices, err := h.provider.Broadcast(ctx, p)
	if err != nil {
		return 0, err
	}

	h.logger.Info("admin broadcast started",
		zap.Uint("sender_id", senderID), zap.String("title", p.Title), zap.Int("devices", devices))
	return devices, nil
}
