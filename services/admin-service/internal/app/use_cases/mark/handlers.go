package mark

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
)

// Хендлеры тонкие: фильтрация и постраничность живут в mark-service —
// владельце данных. Дублировать их здесь значило бы разъезжаться с ним
// при каждой правке.

type ListHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewListHandler(provider Provider, logger *zap.Logger) *ListHandler {
	return &ListHandler{provider: provider, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, params mark.ListParams) (mark.Page, error) {
	return h.provider.List(ctx, params)
}

type GetHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewGetHandler(provider Provider, logger *zap.Logger) *GetHandler {
	return &GetHandler{provider: provider, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id uint) (mark.Mark, error) {
	return h.provider.Get(ctx, id)
}
