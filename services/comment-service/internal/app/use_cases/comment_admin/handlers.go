package comment_admin

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
	"go.uber.org/zap"
)

// Reader — чтение комментариев для панели.
type Reader interface {
	ListForAdmin(ctx context.Context, filter comment.AdminFilter, page, pageSize int) ([]*comment.AdminComment, int64, error)
	CountForEntity(ctx context.Context, entity string, entityID uint) (int64, int64, error)
}

// Moderator — снятие и возврат комментария. Это доменный сервис:
// он один знает, как убрать комментарий, не потеряв исходный текст.
type Moderator interface {
	RemoveByModerator(ctx context.Context, moderatorID, commentID uint) (*comment.Comment, error)
	RestoreByModerator(ctx context.Context, commentID uint) (*comment.Comment, error)
}

// ProfileProvider — порт к profile-сервису: панели нужны имена авторов.
type ProfileProvider interface {
	GetUserProfileByIDs(ctx context.Context, ids []uint) ([]*comment.UserProfile, error)
}

// adminPageConfig — границы страницы для панели. Шире публичных: под
// меткой бывают десятки комментариев, и листать их по десять неудобно.
var adminPageConfig = pnlpagination.NewConfig(50, 1, 200)

// ListQuery — что именно показать. Пустые поля не фильтруют.
type ListQuery struct {
	Page     int
	PageSize int

	Entity   string
	EntityID uint

	Status      comment.CommentStatus
	OnlyRemoved bool
}

type ListHandler struct {
	reader   Reader
	provider ProfileProvider

	logger *zap.Logger
}

func NewListHandler(reader Reader, provider ProfileProvider, logger *zap.Logger) *ListHandler {
	return &ListHandler{reader: reader, provider: provider, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, query ListQuery) (ListResult, error) {
	// Страница приводится к допустимым границам здесь, а не в транспорте:
	// иначе каждый новый вход в сценарий пришлось бы чинить отдельно.
	params := pnlpagination.Params{Page: query.Page, PageSize: query.PageSize}
	params.ApplyDefaults(adminPageConfig)

	filter := comment.AdminFilter{
		Entity:      query.Entity,
		EntityID:    query.EntityID,
		Status:      query.Status,
		OnlyRemoved: query.OnlyRemoved,
	}

	items, total, err := h.reader.ListForAdmin(ctx, filter, params.Page, params.PageSize)
	if err != nil {
		h.logger.Error("list comments for admin", zap.Error(err))
		return ListResult{}, err
	}

	h.attachAuthors(ctx, items)

	// Сводка по сущности: сколько всего и сколько снято. Считается
	// отдельно от выдачи, потому что фильтр на неё не влияет —
	// шапка показывает метку целиком.
	totalForEntity, removedForEntity, err := h.reader.CountForEntity(ctx, query.Entity, query.EntityID)
	if err != nil {
		// Сводка не стоит того, чтобы ронять из-за неё список.
		h.logger.Warn("count comments for entity failed", zap.Error(err))
		totalForEntity, removedForEntity = total, 0
	}

	return ListResult{
		Items:            toCommentResults(items),
		Total:            total,
		Page:             params.Page,
		PageSize:         params.PageSize,
		TotalForEntity:   totalForEntity,
		RemovedForEntity: removedForEntity,
	}, nil
}

// attachAuthors проставляет авторов одним запросом в profile-сервис.
// Его недоступность не роняет выдачу: остаётся имя, сохранённое вместе
// с комментарием.
func (h *ListHandler) attachAuthors(ctx context.Context, items []*comment.AdminComment) {
	if len(items) == 0 || h.provider == nil {
		return
	}

	seen := make(map[uint]struct{}, len(items))
	ids := make([]uint, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item.UserID]; ok {
			continue
		}
		seen[item.UserID] = struct{}{}
		ids = append(ids, item.UserID)
	}

	profiles, err := h.provider.GetUserProfileByIDs(ctx, ids)
	if err != nil {
		h.logger.Warn("profile-service degraded, using local author fallback", zap.Error(err))
		return
	}

	byID := make(map[uint]*comment.UserProfile, len(profiles))
	for _, p := range profiles {
		byID[p.ID] = p
	}

	for _, item := range items {
		if p, ok := byID[item.UserID]; ok {
			item.Author = p
		}
	}
}

type CommentGetter interface {
	GetByID(ctx context.Context, id uint) (*comment.Comment, error)
}

type GetHandler struct{ getter CommentGetter }

func NewGetHandler(getter CommentGetter) *GetHandler { return &GetHandler{getter: getter} }

func (h *GetHandler) Handle(ctx context.Context, id uint) (CommentResult, error) {
	item, err := h.getter.GetByID(ctx, id)
	if err != nil {
		return CommentResult{}, err
	}
	return toDomainResult(item), nil
}

// RemoveHandler снимает комментарий решением администрации.
type RemoveHandler struct {
	moderator Moderator

	logger *zap.Logger
}

func NewRemoveHandler(moderator Moderator, logger *zap.Logger) *RemoveHandler {
	return &RemoveHandler{moderator: moderator, logger: logger}
}

// Handle возвращает комментарий уже в новом состоянии: панель
// перерисовывает строку по ответу, не делая второй запрос.
func (h *RemoveHandler) Handle(ctx context.Context, moderatorID, commentID uint) (CommentResult, error) {
	item, err := h.moderator.RemoveByModerator(ctx, moderatorID, commentID)
	if err != nil {
		h.logger.Error("remove comment by moderator",
			zap.Uint("comment_id", commentID), zap.Error(err))
		return CommentResult{}, err
	}
	return toDomainResult(item), nil
}

// RestoreHandler возвращает ошибочно снятый комментарий.
type RestoreHandler struct {
	moderator Moderator

	logger *zap.Logger
}

func NewRestoreHandler(moderator Moderator, logger *zap.Logger) *RestoreHandler {
	return &RestoreHandler{moderator: moderator, logger: logger}
}

func (h *RestoreHandler) Handle(ctx context.Context, commentID uint) (CommentResult, error) {
	item, err := h.moderator.RestoreByModerator(ctx, commentID)
	if err != nil {
		h.logger.Error("restore comment", zap.Uint("comment_id", commentID), zap.Error(err))
		return CommentResult{}, err
	}
	return toDomainResult(item), nil
}
