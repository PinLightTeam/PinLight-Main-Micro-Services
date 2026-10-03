package markadmin

import (
	"context"
	"errors"

	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
)

// Marks адаптирует общий клиент к порту use case.
type Marks struct {
	client *client.Client
}

func NewMarks(c *client.Client) *Marks {
	return &Marks{client: c}
}

func (m *Marks) List(ctx context.Context, params mark.ListParams) (mark.Page, error) {
	page, err := m.client.ListMarks(ctx, client.ListMarksParams{
		Page:       params.Page,
		PageSize:   params.PageSize,
		Search:     params.Search,
		CategoryID: params.CategoryID,
		UserID:     params.UserID,
		IsEnded:    params.IsEnded,
		SortBy:     params.SortBy,
		SortDesc:   params.SortDesc,
	})
	if err != nil {
		return mark.Page{}, wrapMarkErr(err, 0)
	}

	items := make([]mark.Mark, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toMarkDomain(item))
	}

	return mark.Page{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
	}, nil
}

func (m *Marks) Get(ctx context.Context, id uint) (mark.Mark, error) {
	item, err := m.client.GetMark(ctx, id)
	if err != nil {
		return mark.Mark{}, wrapMarkErr(err, id)
	}
	return toMarkDomain(item), nil
}

func toMarkDomain(src client.Mark) mark.Mark {
	return mark.Mark{
		ID:             src.ID,
		MarkName:       src.MarkName,
		AdditionalInfo: src.AdditionalInfo,

		UserID:   src.UserID,
		UserName: src.UserName,

		CategoryID:    src.CategoryID,
		CategoryName:  src.CategoryName,
		CategoryColor: src.CategoryColor,
		CategoryIcon:  src.CategoryIcon,

		CreatedAt: src.CreatedAt,
		StartAt:   src.StartAt,
		EndAt:     src.EndAt,

		IsTemp:  src.IsTemp,
		IsEnded: src.IsEnded,

		Latitude:  src.Latitude,
		Longitude: src.Longitude,

		LikesCount:  src.LikesCount,
		SharedCount: src.SharedCount,
		PhotosCount: src.PhotosCount,
	}
}

// wrapMarkErr переводит ошибки клиента в доменные: панель должна
// отличить «метки нет» от «сервис недоступен».
func wrapMarkErr(err error, id uint) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, client.ErrMarkNotFound):
		return mark.ErrNotFound(id)
	case errors.Is(err, client.ErrServiceUnavailable):
		return mark.ErrMarkUnavailable(err)
	default:
		return err
	}
}
