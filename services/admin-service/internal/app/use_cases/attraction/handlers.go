package attraction

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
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

func (h *ListHandler) Handle(ctx context.Context, params attraction.ListParams) (attraction.Page, error) {
	return h.provider.List(ctx, params)
}

type GetHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewGetHandler(provider Provider, logger *zap.Logger) *GetHandler {
	return &GetHandler{provider: provider, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id string) (attraction.Detail, error) {
	return h.provider.Get(ctx, id)
}

type CreateHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewCreateHandler(provider Provider, logger *zap.Logger) *CreateHandler {
	return &CreateHandler{provider: provider, logger: logger}
}

func (h *CreateHandler) Handle(ctx context.Context, params attraction.CreateParams) (attraction.Detail, error) {
	return h.provider.Create(ctx, params)
}

type UpdateHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewUpdateHandler(provider Provider, logger *zap.Logger) *UpdateHandler {
	return &UpdateHandler{provider: provider, logger: logger}
}

func (h *UpdateHandler) Handle(
	ctx context.Context,
	id string,
	params attraction.UpdateParams,
) (attraction.Detail, error) {
	return h.provider.Update(ctx, id, params)
}

type DeleteHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewDeleteHandler(provider Provider, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{provider: provider, logger: logger}
}

func (h *DeleteHandler) Handle(ctx context.Context, id string) error {
	return h.provider.Delete(ctx, id)
}
