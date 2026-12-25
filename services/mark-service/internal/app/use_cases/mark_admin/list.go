package mark_admin

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

// Reader — чтение меток для панели.
type Reader interface {
	ListForAdmin(ctx context.Context, filter mark.AdminFilter, sort mark.AdminSort, page, pageSize int) ([]*mark.AdminMark, int64, error)
	GetForAdmin(ctx context.Context, id uint) (*mark.AdminMark, error)
}

// adminPageConfig — границы страницы для панели. Шире публичных:
// админ листает список, а не карту, и 100 строк за раз ему полезны.
var adminPageConfig = pnlpagination.NewConfig(20, 1, 100)

// ListMarksQuery — что именно показать. Пустые поля не фильтруют.
type ListMarksQuery struct {
	Page     int
	PageSize int

	Search     string
	CategoryID uint
	UserID     uint
	IsEnded    *bool
	// nil — и снятые модератором, и нет.
	IsHidden *bool
	// Удалённые метки: по умолчанию их не видно.
	IncludeDeleted bool
	OnlyDeleted    bool

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

type ListMarksHandler struct {
	reader Reader

	logger *zap.Logger
}

func NewListMarksHandler(reader Reader, logger *zap.Logger) *ListMarksHandler {
	return &ListMarksHandler{reader: reader, logger: logger}
}

func (h *ListMarksHandler) Handle(ctx context.Context, query ListMarksQuery) (ListResult, error) {
	// Страница приводится к допустимым границам здесь, а не в транспорте:
	// иначе каждый новый вход в сценарий пришлось бы чинить отдельно.
	params := pnlpagination.Params{Page: query.Page, PageSize: query.PageSize}
	params.ApplyDefaults(adminPageConfig)

	filter := mark.AdminFilter{
		Search:         query.Search,
		CategoryID:     query.CategoryID,
		UserID:         query.UserID,
		IsEnded:        query.IsEnded,
		IsHidden:       query.IsHidden,
		IncludeDeleted: query.IncludeDeleted,
		OnlyDeleted:    query.OnlyDeleted,
	}

	sort := mark.AdminSort{Field: query.SortBy, Desc: query.SortDesc}

	items, total, err := h.reader.ListForAdmin(ctx, filter, sort, params.Page, params.PageSize)
	if err != nil {
		h.logger.Error("list marks for admin", zap.Error(err))
		return ListResult{}, err
	}

	return ListResult{
		Items:    toMarkResults(items),
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}
