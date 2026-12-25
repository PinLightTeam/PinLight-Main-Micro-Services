package markadmin

import (
	"context"
	"errors"

	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
)

// Attractions адаптирует общий клиент к порту use case.
type Attractions struct {
	client *pnlclient.Client
}

func NewAttractions(c *pnlclient.Client) *Attractions {
	return &Attractions{client: c}
}

func (a *Attractions) List(ctx context.Context, params attraction.ListParams) (attraction.Page, error) {
	page, err := a.client.ListAttractions(ctx, pnlclient.ListAttractionsParams{
		Page:     params.Page,
		PageSize: params.PageSize,
		Search:   params.Search,
		City:     params.City,
		Category: params.Category,
		Status:   params.Status,
		SortBy:   params.SortBy,
		SortDesc: params.SortDesc,
	})
	if err != nil {
		return attraction.Page{}, wrapAttractionErr(err, "")
	}

	items := make([]attraction.Attraction, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toAttractionDomain(item))
	}

	return attraction.Page{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
	}, nil
}

func (a *Attractions) Get(ctx context.Context, id string) (attraction.Detail, error) {
	item, err := a.client.GetAttraction(ctx, id)
	if err != nil {
		return attraction.Detail{}, wrapAttractionErr(err, id)
	}
	return toDetailDomain(item), nil
}

func (a *Attractions) Create(ctx context.Context, params attraction.CreateParams) (attraction.Detail, error) {
	item, err := a.client.CreateAttraction(ctx, pnlclient.CreateAttraction{
		Slug:      params.Slug,
		Name:      params.Name,
		City:      params.City,
		Category:  params.Category,
		Publish:   params.Publish,
		Latitude:  params.Latitude,
		Longitude: params.Longitude,
		Slides:    toSlideInputs(params.Slides),
	})
	if err != nil {
		return attraction.Detail{}, wrapAttractionErr(err, params.Slug)
	}
	return toDetailDomain(item), nil
}

func (a *Attractions) Update(
	ctx context.Context,
	id string,
	params attraction.UpdateParams,
) (attraction.Detail, error) {
	item, err := a.client.UpdateAttraction(ctx, id, pnlclient.UpdateAttraction{
		Slug:     params.Slug,
		Name:     params.Name,
		City:     params.City,
		Category: params.Category,
		Status:   params.Status,

		Latitude:  params.Latitude,
		Longitude: params.Longitude,

		ReplaceSlides: params.ReplaceSlides,
		Slides:        toSlideInputs(params.Slides),
	})
	if err != nil {
		return attraction.Detail{}, wrapAttractionErr(err, id)
	}
	return toDetailDomain(item), nil
}

func (a *Attractions) Delete(ctx context.Context, id string) error {
	if err := a.client.DeleteAttraction(ctx, id); err != nil {
		return wrapAttractionErr(err, id)
	}
	return nil
}

func toAttractionDomain(src pnlclient.Attraction) attraction.Attraction {
	return attraction.Attraction{
		ID:       src.ID,
		Slug:     src.Slug,
		Name:     src.Name,
		City:     src.City,
		Category: src.Category,
		Status:   src.Status,

		Latitude:  src.Latitude,
		Longitude: src.Longitude,

		SlidesCount: src.SlidesCount,

		CreatedAt: src.CreatedAt,
		UpdatedAt: src.UpdatedAt,
	}
}

func toDetailDomain(src pnlclient.AttractionDetail) attraction.Detail {
	slides := make([]attraction.Slide, 0, len(src.Slides))
	for _, slide := range src.Slides {
		blocks := make([]attraction.SlideBlock, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, attraction.SlideBlock{
				ID:        block.ID,
				Position:  block.Position,
				BlockType: block.BlockType,
				Content:   block.Content,
			})
		}
		slides = append(slides, attraction.Slide{
			ID:         slide.ID,
			Position:   slide.Position,
			DurationMs: slide.DurationMs,
			Blocks:     blocks,
		})
	}

	return attraction.Detail{Attraction: toAttractionDomain(src.Attraction), Slides: slides}
}

func toSlideInputs(slides []attraction.SlideInput) []pnlclient.SlideInput {
	out := make([]pnlclient.SlideInput, 0, len(slides))
	for _, slide := range slides {
		blocks := make([]pnlclient.SlideBlockInput, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, pnlclient.SlideBlockInput{
				Position:  block.Position,
				BlockType: block.BlockType,
				Content:   block.Content,
			})
		}
		out = append(out, pnlclient.SlideInput{
			Position:   slide.Position,
			DurationMs: slide.DurationMs,
			Blocks:     blocks,
		})
	}
	return out
}

// wrapAttractionErr переводит ошибки клиента в доменные: панель должна
// отличить «объекта нет» и «slug занят» от «сервис недоступен».
func wrapAttractionErr(err error, id string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pnlclient.ErrAttractionNotFound):
		return attraction.ErrNotFound(id)
	case errors.Is(err, pnlclient.ErrAttractionSlugTaken):
		return attraction.ErrSlugTaken(id)
	// Без этой ветки отказ проверки уезжал бы в default и доходил
	// до панели как 500 вместо внятного «поле заполнено неверно».
	case errors.Is(err, pnlclient.ErrInvalidRequest):
		return attraction.ErrInvalid(detail(err, pnlclient.ErrInvalidRequest))
	case errors.Is(err, pnlclient.ErrServiceUnavailable):
		return attraction.ErrUnavailable(err)
	default:
		return err
	}
}
