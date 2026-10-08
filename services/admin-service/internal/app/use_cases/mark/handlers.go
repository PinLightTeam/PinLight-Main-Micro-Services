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

// Модерация тоже тонкая: проверки состояния живут в mark-service —
// владельце данных, который один видит метку целиком.

type SetHiddenHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewSetHiddenHandler(provider Provider, logger *zap.Logger) *SetHiddenHandler {
	return &SetHiddenHandler{provider: provider, logger: logger}
}

func (h *SetHiddenHandler) Handle(ctx context.Context, id uint, hidden bool) (mark.Mark, error) {
	return h.provider.SetHidden(ctx, id, hidden)
}

type DeleteHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewDeleteHandler(provider Provider, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{provider: provider, logger: logger}
}

func (h *DeleteHandler) Handle(ctx context.Context, id uint) error {
	return h.provider.Delete(ctx, id)
}

type RestoreHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewRestoreHandler(provider Provider, logger *zap.Logger) *RestoreHandler {
	return &RestoreHandler{provider: provider, logger: logger}
}

func (h *RestoreHandler) Handle(ctx context.Context, id uint) (mark.Mark, error) {
	return h.provider.Restore(ctx, id)
}
