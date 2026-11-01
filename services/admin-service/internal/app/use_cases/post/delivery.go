package post

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// ReportDeliveryHandler запоминает, чем закончилась отправка в канал.
// Событий не выпускает: бот сам источник отчёта, а новая версия поста
// вернулась бы к нему правкой.
type ReportDeliveryHandler struct {
	repo   Repository
	tx     TxManager
	logger *zap.Logger
}

func NewReportDeliveryHandler(repo Repository, tx TxManager, logger *zap.Logger) *ReportDeliveryHandler {
	return &ReportDeliveryHandler{repo: repo, tx: tx, logger: logger}
}

func (h *ReportDeliveryHandler) Handle(ctx context.Context, report post.DeliveryReport) error {
	return h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, report.PostID)
		if err != nil {
			return err
		}
		if !p.ApplyDelivery(report, time.Now().UTC()) {
			return nil
		}
		if !report.Delivered {
			h.logger.Warn("post delivery failed",
				zap.Uint("post_id", p.ID), zap.Uint("version", report.Version), zap.String("error", p.Delivery.Error))
		}
		return h.repo.UpdateDelivery(ctx, p.ID, p.Delivery)
	})
}

// RetryDeliveryHandler отдаёт боту отвергнутую версию ещё раз.
type RetryDeliveryHandler struct {
	repo   Repository
	events Events
	tx     TxManager
}

func NewRetryDeliveryHandler(repo Repository, ev Events, tx TxManager) *RetryDeliveryHandler {
	return &RetryDeliveryHandler{repo: repo, events: ev, tx: tx}
}

// Handle выпускает post.updated с той же версией: бот сохраняет версию только
// после успеха, поэтому не примет её за повтор и отправит или поправит пост.
func (h *RetryDeliveryHandler) Handle(ctx context.Context, params post.VersionedParams) (*post.Post, error) {
	var result *post.Post
	err := h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, params.ID)
		if err != nil {
			return err
		}
		if err := checkVersion(params.Version, p.Version); err != nil {
			return err
		}
		if err := p.RetryDelivery(); err != nil {
			return err
		}
		if err := h.repo.UpdateDelivery(ctx, p.ID, p.Delivery); err != nil {
			return err
		}
		result = p
		return h.events.Enqueue(ctx, events.PostUpdated, p)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
