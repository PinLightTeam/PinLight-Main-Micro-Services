package moderation

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Хендлеры тонкие: правила назначения (статус тикета, роль исполнителя)
// живут в moderation-service — владельце данных.

type QueueHandler struct{ provider Provider }

func NewQueueHandler(provider Provider) *QueueHandler { return &QueueHandler{provider: provider} }

func (h *QueueHandler) List(ctx context.Context, params moderation.ListParams) (moderation.QueuePage, error) {
	return h.provider.ListQueue(ctx, params)
}

func (h *QueueHandler) Take(ctx context.Context, id, moderatorID uint) (moderation.Case, error) {
	return h.provider.TakeQueue(ctx, id, moderatorID)
}

type ListHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewListHandler(provider Provider, logger *zap.Logger) *ListHandler {
	return &ListHandler{provider: provider, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, params moderation.ListParams) (moderation.Page, error) {
	return h.provider.List(ctx, params)
}

type GetHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewGetHandler(provider Provider, logger *zap.Logger) *GetHandler {
	return &GetHandler{provider: provider, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id uint) (moderation.Case, error) {
	return h.provider.Get(ctx, id)
}

type AssignHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewAssignHandler(provider Provider, logger *zap.Logger) *AssignHandler {
	return &AssignHandler{provider: provider, logger: logger}
}

func (h *AssignHandler) Handle(ctx context.Context, id, moderatorID, assignedBy uint) (moderation.Case, error) {
	return h.provider.Assign(ctx, id, moderatorID, assignedBy)
}

type ReviewHandler struct {
	provider Provider
}

func NewReviewHandler(provider Provider) *ReviewHandler {
	return &ReviewHandler{provider: provider}
}

func (h *ReviewHandler) Handle(ctx context.Context, id, moderatorID uint, status, verdict string) (moderation.Case, error) {
	return h.provider.Review(ctx, id, moderatorID, status, verdict)
}
