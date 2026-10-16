package push

import (
	"context"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/notification"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
)

// broadcastTimeout — потолок одной рассылки, чтобы зависший FCM не
// держал флаг «идёт рассылка» вечно.
const broadcastTimeout = 30 * time.Minute

type DeviceSource interface {
	ListAfter(ctx context.Context, afterID uint, limit int) ([]token.Model, error)
	CountEnabled(ctx context.Context) (int64, error)
}

// BroadcastHandler рассылает уведомление всем устройствам в фоне.
type BroadcastHandler struct {
	source  DeviceSource
	sender  Sender
	cleaner Cleaner

	// running не даёт запустить вторую рассылку поверх идущей: двойной
	// клик в панели не должен дублировать пуш всей аудитории.
	running atomic.Bool

	logger *zap.Logger
}

func NewBroadcastHandler(source DeviceSource, sender Sender, cleaner Cleaner, logger *zap.Logger) *BroadcastHandler {
	return &BroadcastHandler{source: source, sender: sender, cleaner: cleaner, logger: logger}
}

// Start проверяет запрос, запускает рассылку и сразу отдаёт число
// устройств с включёнными уведомлениями.
func (h *BroadcastHandler) Start(ctx context.Context, p Push) (int64, error) {
	if err := p.validate(); err != nil {
		return 0, err
	}

	if !h.running.CompareAndSwap(false, true) {
		return 0, apperror.NewConflictError("broadcast", "broadcast is already in progress", nil)
	}

	devices, err := h.source.CountEnabled(ctx)
	if err != nil {
		h.running.Store(false)
		return 0, err
	}

	// Контекст запроса оборвётся с ответом, рассылка — нет.
	runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), broadcastTimeout)
	go func() {
		defer cancel()
		defer h.running.Store(false)
		h.run(runCtx, p)
	}()

	return devices, nil
}

func (h *BroadcastHandler) run(ctx context.Context, p Push) {
	started := time.Now()
	h.logger.Info("admin broadcast started")

	var (
		total  Result
		lastID uint
	)
	for {
		page, err := h.source.ListAfter(ctx, lastID, notification.MaxBatch)
		if err != nil {
			h.logger.Error("admin broadcast aborted: list devices", zap.Uint("after_id", lastID), zap.Error(err))
			break
		}
		if len(page) == 0 {
			break
		}
		lastID = page[len(page)-1].ID

		res, invalid, err := deliver(ctx, h.sender, page, p)
		total.add(res)
		revoke(ctx, h.cleaner, invalid, h.logger)
		if err != nil {
			// Пачка отвергнута целиком — следующая может пройти: сбой FCM
			// бывает кратким, а бросать рассылку на середине хуже.
			h.logger.Warn("admin broadcast batch failed", zap.Uint("last_id", lastID), zap.Error(err))
		}

		if ctx.Err() != nil {
			h.logger.Error("admin broadcast aborted: timeout", zap.Error(ctx.Err()))
			break
		}
	}

	h.logger.Info("admin broadcast finished",
		zap.Duration("took", time.Since(started)),
		zap.Int("devices", total.Devices), zap.Int("sent", total.Sent),
		zap.Int("failed", total.Failed), zap.Int("skipped", total.Skipped))
}
