// Package integration — настройки бота Telegram-канала из панели.
package integration

import (
	"context"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/integration"
)

// Repository хранит настройки зашифрованными и отдаёт расшифрованными.
// nil без ошибки — интеграция не подключена.
type Repository interface {
	GetTelegram(ctx context.Context) (*integration.Telegram, error)
	// GetTelegramForUpdate блокирует запись до конца транзакции.
	GetTelegramForUpdate(ctx context.Context) (*integration.Telegram, error)
	SaveTelegram(ctx context.Context, t *integration.Telegram) error
	DeleteTelegram(ctx context.Context) error
}

// Events сообщает боту, что настройки сменились. Секреты в событие
// не попадают.
type Events interface {
	EnqueueIntegration(ctx context.Context, kind string, version uint, configured bool) error
}

type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Application struct {
	Get        *GetHandler
	Save       *SaveHandler
	Disconnect *DisconnectHandler
}

func New(repo Repository, ev Events, tx TxManager) *Application {
	return &Application{
		Get:        &GetHandler{repo: repo},
		Save:       &SaveHandler{repo: repo, events: ev, tx: tx},
		Disconnect: &DisconnectHandler{repo: repo, events: ev, tx: tx},
	}
}

type GetHandler struct {
	repo Repository
}

// Handle отдаёт настройки целиком, с токеном. Наружу из панели токен
// уходит только маской — это решает транспорт.
func (h *GetHandler) Handle(ctx context.Context) (*integration.Telegram, error) {
	t, err := h.repo.GetTelegram(ctx)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, integration.ErrNotConfigured()
	}
	return t, nil
}

type SaveHandler struct {
	repo   Repository
	events Events
	tx     TxManager
}

func (h *SaveHandler) Handle(ctx context.Context, params integration.TelegramParams, by integration.Actor) (*integration.Telegram, error) {
	var saved *integration.Telegram
	err := h.tx.WithTx(ctx, func(ctx context.Context) error {
		current, err := h.repo.GetTelegramForUpdate(ctx)
		if err != nil {
			return err
		}
		next, err := integration.Apply(current, params, by, time.Now().UTC())
		if err != nil {
			return err
		}
		if err := h.repo.SaveTelegram(ctx, next); err != nil {
			return err
		}
		saved = next
		return h.events.EnqueueIntegration(ctx, integration.KindTelegram, next.Version, true)
	})
	return saved, err
}

type DisconnectHandler struct {
	repo   Repository
	events Events
	tx     TxManager
}

// Handle удаляет настройки: бот перестаёт публиковать, пока его
// не подключат снова. Посты при этом копятся в Kafka, а не теряются.
func (h *DisconnectHandler) Handle(ctx context.Context) error {
	return h.tx.WithTx(ctx, func(ctx context.Context) error {
		current, err := h.repo.GetTelegramForUpdate(ctx)
		if err != nil {
			return err
		}
		if current == nil {
			return integration.ErrNotConfigured()
		}
		if err := h.repo.DeleteTelegram(ctx); err != nil {
			return err
		}
		return h.events.EnqueueIntegration(ctx, integration.KindTelegram, current.Version+1, false)
	})
}
