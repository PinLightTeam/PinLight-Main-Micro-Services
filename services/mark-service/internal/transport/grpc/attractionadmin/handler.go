// Package attractionadmin — gRPC-сервер справочника достопримечательностей
// для админ-панели.
package attractionadmin

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlmarkadmin "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction_admin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pnlmarkadmin.UnimplementedAttractionAdminServiceServer

	useCase *attraction_admin.Application
	logger  *zap.Logger
}

func NewHandler(useCase *attraction_admin.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) ListAttractions(
	ctx context.Context,
	req *pnlmarkadmin.ListAttractionsRequest,
) (*pnlmarkadmin.ListAttractionsResponse, error) {
	res, err := h.useCase.List.Handle(ctx, attraction_admin.ListAttractionsQuery{
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
		Search:   req.GetSearch(),
		City:     req.GetCity(),
		Category: req.GetCategory(),
		Status:   req.GetStatus(),
		SortBy:   req.GetSortBy(),
		SortDesc: req.GetSortDesc(),
	})
	if err != nil {
		return nil, h.wrap("ListAttractions", err)
	}

	items := make([]*pnlmarkadmin.Attraction, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toProto(item))
	}

	return &pnlmarkadmin.ListAttractionsResponse{
		Items:    items,
		Total:    res.Total,
		Page:     uint32(res.Page),
		PageSize: uint32(res.PageSize),
	}, nil
}

func (h *Handler) GetAttraction(ctx context.Context, req *pnlmarkadmin.GetAttractionRequest) (*pnlmarkadmin.AttractionDetail, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	item, err := h.useCase.Get.Handle(ctx, id)
	if err != nil {
		return nil, h.wrap("GetAttraction", err)
	}
	return toDetailProto(item), nil
}

func (h *Handler) CreateAttraction(
	ctx context.Context,
	req *pnlmarkadmin.CreateAttractionRequest,
) (*pnlmarkadmin.AttractionDetail, error) {
	slides, err := slidesFromProto(req.GetSlides())
	if err != nil {
		return nil, err
	}

	item, err := h.useCase.Create.Handle(ctx, attraction_admin.CreateCommand{
		Slug:      req.GetSlug(),
		Name:      req.GetName(),
		City:      req.GetCity(),
		Category:  req.GetCategory(),
		Publish:   req.GetPublish(),
		Latitude:  req.GetLatitude(),
		Longitude: req.GetLongitude(),
		Slides:    slides,
	})
	if err != nil {
		return nil, h.wrap("CreateAttraction", err)
	}
	return toDetailProto(item), nil
}

func (h *Handler) UpdateAttraction(
	ctx context.Context,
	req *pnlmarkadmin.UpdateAttractionRequest,
) (*pnlmarkadmin.AttractionDetail, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	// Слайды разбираем только когда их действительно просят заменить:
	// иначе пустой список в запросе без replace_slides читался бы как
	// «удалить все».
	var slides []attraction_admin.SlideInput
	if req.GetReplaceSlides() {
		slides, err = slidesFromProto(req.GetSlides())
		if err != nil {
			return nil, err
		}
	}

	item, err := h.useCase.Update.Handle(ctx, attraction_admin.UpdateCommand{
		ID:       id,
		Slug:     req.Slug,
		Name:     req.Name,
		City:     req.City,
		Category: req.Category,
		Status:   req.Status,
		// Необязательные поля отдаём указателями как есть: nil означает
		// «не менять», и отличить его от нуля можно только так.
		Latitude:      req.Latitude,
		Longitude:     req.Longitude,
		ReplaceSlides: req.GetReplaceSlides(),
		Slides:        slides,
	})
	if err != nil {
		return nil, h.wrap("UpdateAttraction", err)
	}
	return toDetailProto(item), nil
}

func (h *Handler) DeleteAttraction(
	ctx context.Context,
	req *pnlmarkadmin.DeleteAttractionRequest,
) (*pnlmarkadmin.DeleteAttractionResponse, error) {
	id, err := parseID(req.GetId())
	if err != nil {
		return nil, err
	}

	if err := h.useCase.Delete.Handle(ctx, id); err != nil {
		return nil, h.wrap("DeleteAttraction", err)
	}
	return &pnlmarkadmin.DeleteAttractionResponse{Deleted: true}, nil
}

// parseID разбирает uuid. Негодная строка — это проверка ввода, поэтому
// InvalidArgument, а не Internal на попытке похода в базу.
func parseID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, status.Error(codes.InvalidArgument, "id must be a uuid")
	}
	return id, nil
}

// slidesFromProto разбирает слайды вместе с JSON-содержимым блоков.
//
// Content приходит строкой: его устройство зависит от типа блока и решается
// на стороне приложения, поэтому protobuf его не описывает. Негодный JSON
// отвергаем здесь — дальше он всё равно не запишется в jsonb.
func slidesFromProto(src []*pnlmarkadmin.SlideInput) ([]attraction_admin.SlideInput, error) {
	slides := make([]attraction_admin.SlideInput, 0, len(src))

	for _, slide := range src {
		if slide == nil {
			continue
		}

		blocks := make([]attraction_admin.SlideBlockInput, 0, len(slide.GetBlocks()))
		for _, block := range slide.GetBlocks() {
			if block == nil {
				continue
			}

			content, err := decodeContent(block.GetContent())
			if err != nil {
				return nil, status.Errorf(codes.InvalidArgument,
					"slide %d block %d: content must be a JSON object",
					slide.GetPosition(), block.GetPosition())
			}

			blocks = append(blocks, attraction_admin.SlideBlockInput{
				Position:  uint(block.GetPosition()),
				BlockType: block.GetBlockType(),
				Content:   content,
			})
		}

		slides = append(slides, attraction_admin.SlideInput{
			Position:   uint(slide.GetPosition()),
			DurationMs: uint(slide.GetDurationMs()),
			Blocks:     blocks,
		})
	}

	return slides, nil
}

func decodeContent(raw string) (map[string]any, error) {
	if raw == "" {
		// Пустое содержимое — не ошибка разбора; дальше его отвергнет
		// доменная проверка с внятным указанием поля.
		return nil, nil
	}
	var content map[string]any
	if err := json.Unmarshal([]byte(raw), &content); err != nil {
		return nil, err
	}
	return content, nil
}

func toProto(a attraction_admin.AttractionResult) *pnlmarkadmin.Attraction {
	return &pnlmarkadmin.Attraction{
		Id:       a.ID.String(),
		Slug:     a.Slug,
		Name:     a.Name,
		City:     a.City,
		Category: a.Category,
		Status:   a.Status,

		Latitude:  a.Latitude,
		Longitude: a.Longitude,

		SlidesCount: uint32(a.SlidesCount),

		CreatedAt: formatTime(a.CreatedAt),
		UpdatedAt: formatTime(a.UpdatedAt),
	}
}

func toDetailProto(d attraction_admin.DetailResult) *pnlmarkadmin.AttractionDetail {
	slides := make([]*pnlmarkadmin.Slide, 0, len(d.Slides))
	for _, slide := range d.Slides {
		blocks := make([]*pnlmarkadmin.SlideBlock, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, &pnlmarkadmin.SlideBlock{
				Id:        block.ID.String(),
				Position:  uint32(block.Position),
				BlockType: block.BlockType,
				Content:   encodeContent(block.Content),
			})
		}
		slides = append(slides, &pnlmarkadmin.Slide{
			Id:         slide.ID.String(),
			Position:   uint32(slide.Position),
			DurationMs: uint32(slide.DurationMs),
			Blocks:     blocks,
		})
	}

	return &pnlmarkadmin.AttractionDetail{Attraction: toProto(d.Attraction), Slides: slides}
}

// encodeContent сериализует содержимое блока обратно в строку. Сбой здесь
// возможен только на незакодируемом значении из базы: отдаём пустой объект,
// чтобы карточка открылась без одного блока, а не упала целиком.
func encodeContent(content map[string]any) string {
	if len(content) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// formatTime отдаёт RFC 3339 в UTC; нулевое время — пустая строка,
// чтобы панель показала прочерк, а не 1 января первого года.
func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

// wrap переводит доменные ошибки в коды gRPC: иначе на той стороне
// любая из них выглядит как Internal, и панель не отличит «не найдено»
// от сбоя.
func (h *Handler) wrap(op string, err error) error {
	h.logger.Error(op+" error", zap.Error(err))

	var notFound *pnlerror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	var conflict *pnlerror.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.AlreadyExists, err.Error())
	}

	var validation pnlerror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
