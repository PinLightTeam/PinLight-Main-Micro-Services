package comment

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/comment"
)

// Хендлеры тонкие: фильтрация, постраничность и правила модерации живут
// в comment-service — владельце данных. Дублировать их здесь значило бы
// разъезжаться с ним при каждой правке.

type ListHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewListHandler(provider Provider, logger *zap.Logger) *ListHandler {
	return &ListHandler{provider: provider, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, params comment.ListParams) (comment.Page, error) {
	return h.provider.List(ctx, params)
}

type RemoveHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewRemoveHandler(provider Provider, logger *zap.Logger) *RemoveHandler {
	return &RemoveHandler{provider: provider, logger: logger}
}

func (h *RemoveHandler) Handle(ctx context.Context, id, moderatorID uint) (comment.Comment, error) {
	return h.provider.Remove(ctx, id, moderatorID)
}

type RestoreHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewRestoreHandler(provider Provider, logger *zap.Logger) *RestoreHandler {
	return &RestoreHandler{provider: provider, logger: logger}
}

func (h *RestoreHandler) Handle(ctx context.Context, id uint) (comment.Comment, error) {
	return h.provider.Restore(ctx, id)
}
