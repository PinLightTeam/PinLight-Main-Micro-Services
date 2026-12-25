// Package notificationadmin — клиент push-уведомлений notification-service
// для admin-service.
package notificationadmin

import (
	"context"
	"errors"
	"strings"

	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/notificationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/push"
)

// Pushes адаптирует общий клиент к порту use case.
type Pushes struct {
	client *pnlclient.Client
}

func NewPushes(c *pnlclient.Client) *Pushes {
	return &Pushes{client: c}
}

func (p *Pushes) SendToUser(ctx context.Context, userID uint, msg push.Push) (push.Result, error) {
	res, err := p.client.SendToUser(ctx, userID, toClient(msg))
	if err != nil {
		return push.Result{}, wrapErr(err, userID)
	}
	return push.Result{
		Devices: res.Devices,
		Sent:    res.Sent,
		Failed:  res.Failed,
		Skipped: res.Skipped,
	}, nil
}

func (p *Pushes) Broadcast(ctx context.Context, msg push.Push) (int, error) {
	devices, err := p.client.Broadcast(ctx, toClient(msg))
	if err != nil {
		return 0, wrapErr(err, 0)
	}
	return devices, nil
}

func toClient(p push.Push) pnlclient.Push {
	return pnlclient.Push{Title: p.Title, Body: p.Body, Data: p.Data}
}

// wrapErr переводит ошибки клиента в доменные: по ним транспорт
// выбирает HTTP-код.
func wrapErr(err error, userID uint) error {
	switch {
	case errors.Is(err, pnlclient.ErrNoDevices):
		return push.ErrNoDevices(userID)
	case errors.Is(err, pnlclient.ErrBroadcastInProgress):
		return push.ErrBroadcastInProgress(detail(err, pnlclient.ErrBroadcastInProgress))
	case errors.Is(err, pnlclient.ErrInvalidRequest):
		return push.ErrInvalidPush(detail(err, pnlclient.ErrInvalidRequest))
	case errors.Is(err, pnlclient.ErrServiceUnavailable):
		return push.ErrNotificationUnavailable(err)
	default:
		return err
	}
}

// detail отбрасывает префикс сторожевой ошибки, оставляя сообщение сервиса.
func detail(err, sentinel error) string {
	message := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if message == "" {
		return sentinel.Error()
	}
	return message
}
