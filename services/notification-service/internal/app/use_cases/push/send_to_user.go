package push

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
)

type DeviceGetter interface {
	GetUserDevices(ctx context.Context, userID uint) ([]token.Model, error)
}

// SendToUserHandler шлёт уведомление одному пользователю и ждёт итога:
// устройств у человека единицы, панели важно сразу увидеть результат.
type SendToUserHandler struct {
	devices DeviceGetter
	sender  Sender
	cleaner Cleaner

	logger *zap.Logger
}

func NewSendToUserHandler(devices DeviceGetter, sender Sender, cleaner Cleaner, logger *zap.Logger) *SendToUserHandler {
	return &SendToUserHandler{devices: devices, sender: sender, cleaner: cleaner, logger: logger}
}

func (h *SendToUserHandler) Handle(ctx context.Context, userID uint, p Push) (Result, error) {
	if err := p.validate(); err != nil {
		return Result{}, err
	}

	// Нет устройств — NotFound из token.Service: панель покажет, что
	// доставлять некуда, а не «отправлено 0».
	devices, err := h.devices.GetUserDevices(ctx, userID)
	if err != nil {
		return Result{}, err
	}

	res, invalid, err := deliver(ctx, h.sender, devices, p)
	revoke(ctx, h.cleaner, invalid, h.logger)
	if err != nil {
		return res, err
	}

	h.logger.Info("admin push sent to user",
		zap.Uint("user_id", userID),
		zap.Int("devices", res.Devices), zap.Int("sent", res.Sent),
		zap.Int("failed", res.Failed), zap.Int("skipped", res.Skipped))
	return res, nil
}

// revoke удаляет мёртвые токены. Сбой не роняет отправку: уведомление
// уже ушло, а токены отзовутся при следующей.
func revoke(ctx context.Context, cleaner Cleaner, tokens []string, logger *zap.Logger) {
	if len(tokens) == 0 {
		return
	}
	deleted, err := cleaner.DeleteByTokens(ctx, tokens)
	if err != nil {
		logger.Warn("failed to revoke invalid tokens", zap.Int("count", len(tokens)), zap.Error(err))
		return
	}
	logger.Info("invalid tokens revoked", zap.Int64("deleted", deleted))
}
