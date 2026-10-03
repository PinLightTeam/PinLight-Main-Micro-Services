package category

import (
	"context"

	cat "github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	"go.uber.org/zap"
)

// Administrator — операции управления категориями из админ-панели.
// Отделён от Getter/Creator: публичному API эти методы не нужны.
type Administrator interface {
	ListAll(ctx context.Context) ([]*cat.Category, error)
	Search(ctx context.Context, query string, limit int) ([]*cat.Category, error)
	GetByID(ctx context.Context, id uint) (*cat.Category, error)
	Update(ctx context.Context, input cat.UpdateCategoryParams) (*cat.Category, error)
	Delete(ctx context.Context, id uint) error
}

type ListAllCategoriesHandler struct {
	admin Administrator

	logger *zap.Logger
}

func NewListAllCategoriesHandler(admin Administrator, logger *zap.Logger) *ListAllCategoriesHandler {
	return &ListAllCategoriesHandler{admin: admin, logger: logger}
}

// Handle отдаёт категории вместе с выключенными: админке нужны все.
//
// Пустой query и limit 0 дают весь справочник — так работает раздел
// «Категории». Выпадающему списку хватает первых совпадений, он передаёт
// и то, и другое.
func (h *ListAllCategoriesHandler) Handle(ctx context.Context, query string, limit int) ([]CategoryResult, error) {
	if query == "" && limit <= 0 {
		objs, err := h.admin.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		return toMultiCategoryResult(objs), nil
	}

	objs, err := h.admin.Search(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	return toMultiCategoryResult(objs), nil
}

type GetCategoryHandler struct {
	admin Administrator

	logger *zap.Logger
}

func NewGetCategoryHandler(admin Administrator, logger *zap.Logger) *GetCategoryHandler {
	return &GetCategoryHandler{admin: admin, logger: logger}
}

func (h *GetCategoryHandler) Handle(ctx context.Context, id uint) (CategoryResult, error) {
	obj, err := h.admin.GetByID(ctx, id)
	if err != nil {
		return CategoryResult{}, err
	}
	return toCategoryResult(obj), nil
}

// UpdateCategoryCommand — изменение категории. nil означает «не трогать»:
// админка может прислать только цвет, не затрагивая имя и иконку.
type UpdateCategoryCommand struct {
	ID           uint
	CategoryName *string
	Color        *string
	Icon         *string
	IsActive     *bool
}

type UpdateCategoryHandler struct {
	admin Administrator

	logger *zap.Logger
}

func NewUpdateCategoryHandler(admin Administrator, logger *zap.Logger) *UpdateCategoryHandler {
	return &UpdateCategoryHandler{admin: admin, logger: logger}
}

func (h *UpdateCategoryHandler) Handle(ctx context.Context, cmd UpdateCategoryCommand) (CategoryResult, error) {
	h.logger.Info("update category", zap.Uint("id", cmd.ID))

	obj, err := h.admin.Update(ctx, cat.UpdateCategoryParams{
		ID:           cmd.ID,
		CategoryName: cmd.CategoryName,
		Color:        cmd.Color,
		Icon:         cmd.Icon,
		IsActive:     cmd.IsActive,
	})
	if err != nil {
		return CategoryResult{}, err
	}
	return toCategoryResult(obj), nil
}

type DeleteCategoryHandler struct {
	admin Administrator

	logger *zap.Logger
}

func NewDeleteCategoryHandler(admin Administrator, logger *zap.Logger) *DeleteCategoryHandler {
	return &DeleteCategoryHandler{admin: admin, logger: logger}
}

func (h *DeleteCategoryHandler) Handle(ctx context.Context, id uint) error {
	h.logger.Info("delete category", zap.Uint("id", id))
	return h.admin.Delete(ctx, id)
}
