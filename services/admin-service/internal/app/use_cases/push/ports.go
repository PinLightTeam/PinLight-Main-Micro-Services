package push

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/push"
)

// Provider — notification-service, владелец устройств и доставки.
type Provider interface {
	SendToUser(ctx context.Context, userID uint, p push.Push) (push.Result, error)
	// Broadcast запускает рассылку и возвращает число устройств
	// с включёнными уведомлениями; доставка идёт в фоне.
	Broadcast(ctx context.Context, p push.Push) (int, error)
}
