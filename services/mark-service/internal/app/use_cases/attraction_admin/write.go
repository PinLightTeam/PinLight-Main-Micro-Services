package attraction_admin

import (
	"context"

	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"github.com/google/uuid"
	"github.com/paulmach/orb"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// Writer — запись справочника. Это доменный сервис attraction.Service:
// он уже проверяет slug, координаты, позиции слайдов и типы блоков, и
// пишет слайды ассоциациями в одной транзакции с самим объектом.
//
// Отдельного репозитория для записи здесь нет намеренно: дублировать
// проверки значило бы разъезжаться с публичным REST при каждой правке.
type Writer interface {
	Create(ctx context.Context, params attraction.CreateAttractionParams) (attraction.Model, error)
	Update(ctx context.Context, params attraction.UpdateAttractionParams) (attraction.Model, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// SlideBlockInput — блок слайда от панели.
type SlideBlockInput struct {
	Position  uint
	BlockType string
	Content   map[string]any
}

type SlideInput struct {
	Position   uint
	DurationMs uint
	Blocks     []SlideBlockInput
}

// CreateCommand — новый объект. Статусом управляет Publish: панель не
// присылает draft/published строкой, чтобы не плодить третье место,
// где перечислены статусы.
type CreateCommand struct {
	Slug     string
	Name     string
	City     string
	Category string
	Publish  bool

	Latitude  float64
	Longitude float64

	Slides []SlideInput
}

// UpdateCommand — частичная правка: nil означает «не менять».
type UpdateCommand struct {
	ID       uuid.UUID
	Slug     *string
	Name     *string
	City     *string
	Category *string
	Status   *string

	// Координаты меняются только парой: широта без долготы смысла не имеет.
	Latitude  *float64
	Longitude *float64

	// ReplaceSlides отделяет «слайды не трогать» от «удалить все слайды»:
	// по пустому срезу это не различить.
	ReplaceSlides bool
	Slides        []SlideInput
}

type CreateHandler struct {
	writer Writer
	logger *zap.Logger
}

func NewCreateHandler(writer Writer, logger *zap.Logger) *CreateHandler {
	return &CreateHandler{writer: writer, logger: logger}
}

func (h *CreateHandler) Handle(ctx context.Context, cmd CreateCommand) (DetailResult, error) {
	obj, err := h.writer.Create(ctx, attraction.CreateAttractionParams{
		Slug:     cmd.Slug,
		Name:     cmd.Name,
		City:     cmd.City,
		Category: cmd.Category,
		Publish:  cmd.Publish,
		Geom:     point(cmd.Latitude, cmd.Longitude),
		Slides:   toSlideParams(cmd.Slides),
	})
	if err != nil {
		h.logger.Error("create attraction for admin", zap.Error(err))
		return DetailResult{}, err
	}
	return toDetailResult(obj), nil
}

type UpdateHandler struct {
	writer Writer
	logger *zap.Logger
}

func NewUpdateHandler(writer Writer, logger *zap.Logger) *UpdateHandler {
	return &UpdateHandler{writer: writer, logger: logger}
}

func (h *UpdateHandler) Handle(ctx context.Context, cmd UpdateCommand) (DetailResult, error) {
	params := attraction.UpdateAttractionParams{
		ID:       cmd.ID,
		Slug:     cmd.Slug,
		Name:     cmd.Name,
		City:     cmd.City,
		Category: cmd.Category,
		Status:   cmd.Status,
	}

	// Координаты принимаем только парой: по одной широте точку не собрать,
	// а молча подставить прежнюю долготу значило бы передвинуть объект
	// не туда, куда просили.
	switch {
	case cmd.Latitude != nil && cmd.Longitude != nil:
		geom := point(*cmd.Latitude, *cmd.Longitude)
		params.Geom = &geom
	case cmd.Latitude != nil || cmd.Longitude != nil:
		return DetailResult{}, attraction.ErrCoordinatesIncomplete()
	}

	if cmd.ReplaceSlides {
		slides := toSlideParams(cmd.Slides)
		params.Slides = &slides
	}

	obj, err := h.writer.Update(ctx, params)
	if err != nil {
		h.logger.Error("update attraction for admin", zap.Error(err))
		return DetailResult{}, err
	}
	return toDetailResult(obj), nil
}

type DeleteHandler struct {
	writer Writer
	logger *zap.Logger
}

func NewDeleteHandler(writer Writer, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{writer: writer, logger: logger}
}

func (h *DeleteHandler) Handle(ctx context.Context, id uuid.UUID) error {
	if err := h.writer.Delete(ctx, id); err != nil {
		h.logger.Error("delete attraction for admin", zap.Error(err))
		return err
	}
	return nil
}

// point собирает точку из широты и долготы. Порядок внутри — [долгота,
// широта], по соглашению GeoJSON и PostGIS; перепутать его здесь значит
// отправить объект в другую часть света.
func point(lat, lon float64) pnltypes.Point {
	return pnltypes.Point{Point: orb.Point{lon, lat}}
}

func toSlideParams(inputs []SlideInput) []attraction.CreateSlideParams {
	slides := make([]attraction.CreateSlideParams, 0, len(inputs))
	for _, in := range inputs {
		blocks := make([]attraction.CreateSlideBlockParams, 0, len(in.Blocks))
		for _, block := range in.Blocks {
			blocks = append(blocks, attraction.CreateSlideBlockParams{
				Position:  block.Position,
				BlockType: block.BlockType,
				Content:   block.Content,
			})
		}
		slides = append(slides, attraction.CreateSlideParams{
			Position: in.Position,
			Duration: in.DurationMs,
			Blocks:   blocks,
		})
	}
	return slides
}
