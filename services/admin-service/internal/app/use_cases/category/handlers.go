package category

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
	"go.uber.org/zap"
)

// Хендлеры тонкие: вся логика (валидация, уникальность, запрет удаления
// занятой категории) живёт в mark-service — владельце данных. Дублировать
// её здесь значило бы разъезжаться с ним при каждой правке.

type ListHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewListHandler(provider Provider, logger *zap.Logger) *ListHandler {
	return &ListHandler{provider: provider, logger: logger}
}

// Handle: пустой query и limit 0 отдают справочник целиком — так работает
// раздел «Категории». Выпадающему списку хватает первых совпадений.
func (h *ListHandler) Handle(ctx context.Context, query string, limit int) ([]category.Category, error) {
	if query == "" && limit <= 0 {
		return h.provider.List(ctx)
	}
	return h.provider.Search(ctx, query, limit)
}

type GetHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewGetHandler(provider Provider, logger *zap.Logger) *GetHandler {
	return &GetHandler{provider: provider, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id uint) (category.Category, error) {
	return h.provider.Get(ctx, id)
}

type CreateHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewCreateHandler(provider Provider, logger *zap.Logger) *CreateHandler {
	return &CreateHandler{provider: provider, logger: logger}
}

func (h *CreateHandler) Handle(ctx context.Context, params category.CreateParams) (category.Category, error) {
	h.logger.Info("create category", zap.String("name", params.CategoryName))
	return h.provider.Create(ctx, params)
}

type UpdateHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewUpdateHandler(provider Provider, logger *zap.Logger) *UpdateHandler {
	return &UpdateHandler{provider: provider, logger: logger}
}

func (h *UpdateHandler) Handle(ctx context.Context, id uint, params category.UpdateParams) (category.Category, error) {
	h.logger.Info("update category", zap.Uint("id", id))
	return h.provider.Update(ctx, id, params)
}

type DeleteHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewDeleteHandler(provider Provider, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{provider: provider, logger: logger}
}

func (h *DeleteHandler) Handle(ctx context.Context, id uint) error {
	h.logger.Info("delete category", zap.Uint("id", id))
	return h.provider.Delete(ctx, id)
}
