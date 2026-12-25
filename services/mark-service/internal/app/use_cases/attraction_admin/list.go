package attraction_admin

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// Reader — чтение справочника для панели.
type Reader interface {
	ListForAdmin(ctx context.Context, filter attraction.AdminFilter, sort attraction.AdminSort, page, pageSize int) ([]*attraction.AdminAttraction, int64, error)
}

// adminPageConfig — границы страницы для панели. Шире публичных:
// админ листает список, а не карту, и 100 строк за раз ему полезны.
var adminPageConfig = pnlpagination.NewConfig(20, 1, 100)

// ListAttractionsQuery — что именно показать. Пустые поля не фильтруют.
type ListAttractionsQuery struct {
	Page     int
	PageSize int

	Search   string
	City     string
	Category string
	// Пустая строка — все статусы.
	Status string

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

type ListAttractionsHandler struct {
	reader Reader

	logger *zap.Logger
}

func NewListAttractionsHandler(reader Reader, logger *zap.Logger) *ListAttractionsHandler {
	return &ListAttractionsHandler{reader: reader, logger: logger}
}

func (h *ListAttractionsHandler) Handle(ctx context.Context, query ListAttractionsQuery) (ListResult, error) {
	// Страница приводится к допустимым границам здесь, а не в транспорте:
	// иначе каждый новый вход в сценарий пришлось бы чинить отдельно.
	params := pnlpagination.Params{Page: query.Page, PageSize: query.PageSize}
	params.ApplyDefaults(adminPageConfig)

	// Статус сверяется с доменом, а не уходит в запрос как есть: иначе
	// опечатка в фильтре молча вернула бы пустой список вместо ошибки.
	status := attraction.Status(query.Status)
	if query.Status != "" && !status.Valid() {
		return ListResult{}, attraction.ErrStatusInvalid(query.Status)
	}

	filter := attraction.AdminFilter{
		Search:   query.Search,
		City:     query.City,
		Category: query.Category,
		Status:   status,
	}

	sort := attraction.AdminSort{Field: query.SortBy, Desc: query.SortDesc}

	items, total, err := h.reader.ListForAdmin(ctx, filter, sort, params.Page, params.PageSize)
	if err != nil {
		h.logger.Error("list attractions for admin", zap.Error(err))
		return ListResult{}, err
	}

	return ListResult{
		Items:    toAttractionResults(items),
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}
