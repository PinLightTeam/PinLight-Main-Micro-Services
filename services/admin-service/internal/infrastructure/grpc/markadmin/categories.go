// Package markadmin — клиент категорий mark-service для admin-service.
package markadmin

import (
	"context"
	"errors"
	"strings"

	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
)

// Categories адаптирует общий клиент к порту use case.
type Categories struct {
	client *client.Client
}

func NewCategories(c *client.Client) *Categories {
	return &Categories{client: c}
}

func (c *Categories) List(ctx context.Context) ([]category.Category, error) {
	items, err := c.client.ListCategories(ctx)
	if err != nil {
		return nil, wrapErr(err, 0)
	}

	result := make([]category.Category, 0, len(items))
	for _, item := range items {
		result = append(result, toDomain(item))
	}
	return result, nil
}

func (c *Categories) Search(ctx context.Context, query string, limit int) ([]category.Category, error) {
	items, err := c.client.SearchCategories(ctx, query, limit)
	if err != nil {
		return nil, wrapErr(err, 0)
	}

	result := make([]category.Category, 0, len(items))
	for _, item := range items {
		result = append(result, toDomain(item))
	}
	return result, nil
}

func (c *Categories) Get(ctx context.Context, id uint) (category.Category, error) {
	item, err := c.client.GetCategory(ctx, id)
	if err != nil {
		return category.Category{}, wrapErr(err, id)
	}
	return toDomain(item), nil
}

func (c *Categories) Create(ctx context.Context, params category.CreateParams) (category.Category, error) {
	item, err := c.client.CreateCategory(ctx, params.CategoryName, params.Color, params.Icon)
	if err != nil {
		return category.Category{}, wrapErr(err, 0)
	}
	return toDomain(item), nil
}

func (c *Categories) Update(ctx context.Context, id uint, params category.UpdateParams) (category.Category, error) {
	item, err := c.client.UpdateCategory(ctx, id, client.UpdateCategory{
		CategoryName: params.CategoryName,
		Color:        params.Color,
		Icon:         params.Icon,
		IsActive:     params.IsActive,
	})
	if err != nil {
		return category.Category{}, wrapErr(err, id)
	}
	return toDomain(item), nil
}

func (c *Categories) Delete(ctx context.Context, id uint) error {
	if err := c.client.DeleteCategory(ctx, id); err != nil {
		return wrapErr(err, id)
	}
	return nil
}

func toDomain(c client.Category) category.Category {
	return category.Category{
		ID:           c.ID,
		CategoryName: c.CategoryName,
		Color:        c.Color,
		Icon:         c.Icon,
		IsActive:     c.IsActive,
	}
}

// wrapErr переводит ошибки клиента в доменные: HandleError в транспорте
// знает только о них и по ним выбирает HTTP-код.
func wrapErr(err error, id uint) error {
	switch {
	case errors.Is(err, client.ErrNotFound):
		return category.ErrNotFound(id)
	case errors.Is(err, client.ErrCategoryInUse):
		return category.ErrInUse(id, detail(err, client.ErrCategoryInUse))
	case errors.Is(err, client.ErrAlreadyExists):
		return category.ErrAlreadyExists(detail(err, client.ErrAlreadyExists))
	case errors.Is(err, client.ErrInvalidRequest):
		return category.ErrInvalid(detail(err, client.ErrInvalidRequest))
	case errors.Is(err, client.ErrServiceUnavailable):
		return category.ErrMarkUnavailable(err)
	default:
		return err
	}
}

// detail вынимает сообщение mark-service, отбрасывая англоязычный префикс
// сторожевой ошибки: пользователь должен видеть «категория используется
// в 44 метках», а не «category is in use: ...».
func detail(err, sentinel error) string {
	message := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if message == "" {
		return sentinel.Error()
	}
	return message
}
