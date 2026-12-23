// Package commentadmin — gRPC-сервер просмотра и модерации комментариев
// для админ-панели.
package commentadmin

import (
	"context"
	"errors"
	"time"

	pnlerrors "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/commentadmin"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/app/use_cases/comment_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
)

type Handler struct {
	pnlpb.UnimplementedCommentAdminServiceServer

	useCase *comment_admin.Application
	logger  *zap.Logger
}

func NewHandler(useCase *comment_admin.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) ListComments(ctx context.Context, req *pnlpb.ListCommentsRequest) (*pnlpb.ListCommentsResponse, error) {
	res, err := h.useCase.List.Handle(ctx, comment_admin.ListQuery{
		Page:        int(req.GetPage()),
		PageSize:    int(req.GetPageSize()),
		Entity:      req.GetEntity(),
		EntityID:    uint(req.GetEntityId()),
		Status:      comment.CommentStatus(req.GetStatus()),
		OnlyRemoved: req.GetOnlyRemoved(),
	})
	if err != nil {
		return nil, h.wrap("ListComments", err)
	}

	items := make([]*pnlpb.Comment, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toProto(item))
	}

	return &pnlpb.ListCommentsResponse{
		Items:            items,
		Total:            res.Total,
		Page:             uint32(res.Page),
		PageSize:         uint32(res.PageSize),
		TotalForEntity:   res.TotalForEntity,
		RemovedForEntity: res.RemovedForEntity,
	}, nil
}

func (h *Handler) GetComment(ctx context.Context, req *pnlpb.GetCommentRequest) (*pnlpb.Comment, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id must be positive")
	}
	item, err := h.useCase.Get.Handle(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetComment", err)
	}
	return toProto(item), nil
}

func (h *Handler) RemoveComment(ctx context.Context, req *pnlpb.RemoveCommentRequest) (*pnlpb.Comment, error) {
	item, err := h.useCase.Remove.Handle(ctx, uint(req.GetModeratorId()), uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("RemoveComment", err)
	}
	return toProto(item), nil
}

func (h *Handler) RestoreComment(ctx context.Context, req *pnlpb.RestoreCommentRequest) (*pnlpb.Comment, error) {
	item, err := h.useCase.Restore.Handle(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("RestoreComment", err)
	}
	return toProto(item), nil
}

func toProto(c comment_admin.CommentResult) *pnlpb.Comment {
	res := &pnlpb.Comment{
		EntityType: c.EntityType,
		EntityId:   uint32(c.EntityID),
		Id:         uint32(c.ID),
		Content:    c.Content,
		Author: &pnlpb.Author{
			Id:       uint32(c.Author.ID),
			Username: c.Author.Username,
			Tag:      c.Author.Tag,
			Avatar:   c.Author.Avatar,
			IsAdmin:  c.Author.IsAdmin,
		},

		Depth: uint32(c.Depth),

		Status:               string(c.Status),
		IsDeleted:            c.IsDeleted,
		IsRemovedByModerator: c.IsRemovedByModerator,

		OriginalContent: c.OriginalContent,
		RemovedByUserId: uint32(c.RemovedByUserID),
		RemovedAt:       formatTime(c.RemovedAt),

		LikesCount:   c.LikesCount,
		RepliesCount: c.RepliesCount,

		CreatedAt: formatTime(c.CreatedAt),
		UpdatedAt: formatTime(c.UpdatedAt),
	}

	// 0 значит «корневой»: отдельного признака в proto нет, потому что
	// идентификаторов с нулём не бывает.
	if c.ParentID != nil {
		res.ParentId = uint32(*c.ParentID)
	}

	return res
}

// formatTime отдаёт RFC 3339 в UTC; нулевое время — пустая строка,
// чтобы панель показала прочерк, а не 1 января первого года.
func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

// wrap переводит доменные ошибки в коды gRPC: иначе на той стороне любая
// из них выглядит как Internal, и панель не отличит «нет комментария»
// от сбоя.
func (h *Handler) wrap(op string, err error) error {
	h.logger.Error(op+" error", zap.Error(err))

	var notFound *pnlerrors.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	// Конфликт отдельно от валидации: «уже удалён» и «нечего
	// восстанавливать» — это состояние, а не плохой запрос, и панель
	// показывает по ним разное.
	var conflict *pnlerrors.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	var validation pnlerrors.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
