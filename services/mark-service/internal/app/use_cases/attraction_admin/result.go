package attraction_admin

import (
	"time"

	"github.com/google/uuid"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// AttractionResult — достопримечательность в том виде, в каком её ждёт
// панель.
//
// Доменная модель наружу не отдаётся: в ней геометрия PostGIS,
// gorm-служебные поля и слайды со блоками, которым в списке делать нечего.
type AttractionResult struct {
	ID       uuid.UUID
	Slug     string
	Name     string
	City     string
	Category string
	Status   string

	Latitude  float64
	Longitude float64

	// SlidesCount — наполненность объекта. Самих слайдов в списке нет.
	SlidesCount uint

	CreatedAt time.Time
	UpdatedAt time.Time
}

// SlideBlockResult — блок слайда. Content остаётся свободной картой:
// её устройство зависит от типа блока и решается на стороне приложения.
type SlideBlockResult struct {
	ID        uuid.UUID
	Position  uint
	BlockType string
	Content   map[string]any
}

type SlideResult struct {
	ID         uuid.UUID
	Position   uint
	DurationMs uint
	Blocks     []SlideBlockResult
}

// DetailResult — карточка вместе со слайдами. Отдельно от AttractionResult:
// в списке слайды не нужны, и тянуть их на каждую строку значило бы
// грузить весь справочник ради одной страницы.
type DetailResult struct {
	Attraction AttractionResult
	Slides     []SlideResult
}

// ListResult — страница объектов вместе с общим числом по фильтру.
type ListResult struct {
	Items    []AttractionResult
	Total    int64
	Page     int
	PageSize int
}

func toAttractionResult(src *attraction.AdminAttraction) AttractionResult {
	return AttractionResult{
		ID:       src.ID,
		Slug:     src.Slug,
		Name:     src.Name,
		City:     src.City,
		Category: src.Category,
		Status:   string(src.Status),

		// Point хранится как [долгота, широта], по соглашению GeoJSON и PostGIS.
		Longitude: src.Geom.Lon(),
		Latitude:  src.Geom.Lat(),

		SlidesCount: src.SlidesCount,

		CreatedAt: src.CreatedAt,
		UpdatedAt: src.UpdatedAt,
	}
}

func toAttractionResults(src []*attraction.AdminAttraction) []AttractionResult {
	out := make([]AttractionResult, 0, len(src))
	for _, item := range src {
		if item == nil {
			continue
		}
		out = append(out, toAttractionResult(item))
	}
	return out
}

// toDetailResult собирает карточку из доменной модели со связями.
// Число слайдов берём из самой связи: отдельный COUNT ради одной карточки
// не нужен.
func toDetailResult(obj attraction.Model) DetailResult {
	row := &attraction.AdminAttraction{Model: obj, SlidesCount: uint(len(obj.Slides))}

	slides := make([]SlideResult, 0, len(obj.Slides))
	for _, slide := range obj.Slides {
		blocks := make([]SlideBlockResult, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, SlideBlockResult{
				ID:        block.ID,
				Position:  block.Position,
				BlockType: string(block.BlockType),
				Content:   block.Content,
			})
		}
		slides = append(slides, SlideResult{
			ID:         slide.ID,
			Position:   slide.Position,
			DurationMs: slide.DurationMs,
			Blocks:     blocks,
		})
	}

	return DetailResult{Attraction: toAttractionResult(row), Slides: slides}
}
