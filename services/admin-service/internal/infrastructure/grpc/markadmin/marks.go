package markadmin

import (
	"context"
	"errors"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
)

// Marks адаптирует общий клиент к порту use case.
type Marks struct {
	client *pnlclient.Client
}

func NewMarks(c *pnlclient.Client) *Marks {
	return &Marks{client: c}
}

func (m *Marks) List(ctx context.Context, params mark.ListParams) (mark.Page, error) {
	page, err := m.client.ListMarks(ctx, pnlclient.ListMarksParams{
		Page:           params.Page,
		PageSize:       params.PageSize,
		Search:         params.Search,
		CategoryID:     params.CategoryID,
		UserID:         params.UserID,
		IsEnded:        params.IsEnded,
		IsHidden:       params.IsHidden,
		IncludeDeleted: params.IncludeDeleted,
		OnlyDeleted:    params.OnlyDeleted,
		SortBy:         params.SortBy,
		SortDesc:       params.SortDesc,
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

func (m *Marks) Edit(ctx context.Context, id uint, name, description string) (mark.Mark, error) {
	item, err := m.client.UpdateMarkContent(ctx, id, name, description)
	if err != nil {
		return mark.Mark{}, wrapMarkErr(err, id)
	}
	return toMarkDomain(item), nil
}

func (m *Marks) SetHidden(ctx context.Context, id uint, hidden bool) (mark.Mark, error) {
	item, err := m.client.SetMarkHidden(ctx, id, hidden)
	if err != nil {
		return mark.Mark{}, wrapMarkErr(err, id)
	}
	return toMarkDomain(item), nil
}

func (m *Marks) Delete(ctx context.Context, id uint) error {
	if err := m.client.DeleteMark(ctx, id); err != nil {
		return wrapMarkErr(err, id)
	}
	return nil
}

func (m *Marks) Restore(ctx context.Context, id uint) (mark.Mark, error) {
	item, err := m.client.RestoreMark(ctx, id)
	if err != nil {
		return mark.Mark{}, wrapMarkErr(err, id)
	}
	return toMarkDomain(item), nil
}

func toMarkDomain(src pnlclient.Mark) mark.Mark {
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

		IsTemp:    src.IsTemp,
		IsEnded:   src.IsEnded,
		IsHidden:  src.IsHidden,
		IsDeleted: src.IsDeleted,
		Status:    src.Status,

		Latitude:  src.Latitude,
		Longitude: src.Longitude,

		LikesCount:  src.LikesCount,
		SharedCount: src.SharedCount,
		PhotosCount: src.PhotosCount,
		Photos:      toPhotosDomain(src.Photos),
	}
}

func toPhotosDomain(src []pnlclient.Photo) []mark.Photo {
	if len(src) == 0 {
		return nil
	}

	out := make([]mark.Photo, 0, len(src))
	for _, photo := range src {
		out = append(out, mark.Photo{
			URL:      photo.URL,
			Width:    photo.Width,
			Height:   photo.Height,
			MimeType: photo.MimeType,
		})
	}
	return out
}

// wrapMarkErr переводит ошибки клиента в доменные: панель должна
// отличить «метки нет» от «сервис недоступен».
func wrapMarkErr(err error, id uint) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pnlclient.ErrMarkNotFound):
		return mark.ErrNotFound(id)
	case errors.Is(err, pnlclient.ErrMarkDeleted):
		return mark.ErrDeleted(id)
	case errors.Is(err, pnlclient.ErrServiceUnavailable):
		return mark.ErrMarkUnavailable(err)
	case errors.Is(err, pnlclient.ErrInvalidRequest):
		return pnlapperror.NewFieldValidationError("markName", err.Error(), "value_error", nil)
	default:
		return err
	}
}
