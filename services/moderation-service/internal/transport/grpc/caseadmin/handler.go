// Package caseadmin — gRPC-сервер тикетов модерации для админ-панели.
package caseadmin

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/pagination"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type Service interface {
	GetCases(ctx context.Context, params cases.GetCasesParams) (pagination.Response[cases.Model], error)
	GetCase(ctx context.Context, id uint) (*cases.Model, error)
	AssignCase(ctx context.Context, id, moderatorID, assignedBy uint) (*cases.Model, error)
	ReviewAdminCase(ctx context.Context, id uint, status cases.Status, moderatorID uint, verdict string) (*cases.Model, error)
}

type QueueService interface {
	ListQueue(context.Context, cases.GetCasesParams) (pagination.Response[cases.QueueItem], error)
	Take(context.Context, uint, uint) (*cases.Model, error)
}

type Handler struct {
	pb.UnimplementedModerationAdminServiceServer

	service Service
	queue   QueueService
	logger  *zap.Logger
}

func NewHandler(service Service, queue QueueService, logger *zap.Logger) *Handler {
	return &Handler{service: service, queue: queue, logger: logger}
}

func (h *Handler) ListQueue(ctx context.Context, req *pb.ListCasesRequest) (*pb.ListQueueResponse, error) {
	params := cases.GetCasesParams{Pagination: pagination.Params{Page: int(req.GetPage()), PageSize: int(req.GetPageSize())}}
	if raw := req.GetEntityType(); raw != "" {
		params.EntityType = &raw
	}
	page, err := h.queue.ListQueue(ctx, params)
	if err != nil {
		return nil, h.wrap("ListQueue", err)
	}
	items := make([]*pb.QueueItem, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, &pb.QueueItem{Id: uint32(item.ID), EntityType: item.EntityType, EntityId: uint32(item.EntityID), AuthorId: uint32(item.AuthorID), Snapshot: string(item.Snapshot), ReportsCount: item.ReportsCount, CreatedAt: formatTime(item.CreatedAt)})
	}
	return &pb.ListQueueResponse{Items: items, Total: page.Total, Page: uint32(page.Page), PageSize: uint32(page.PageSize)}, nil
}

func (h *Handler) TakeQueue(ctx context.Context, req *pb.TakeQueueRequest) (*pb.Case, error) {
	item, err := h.queue.Take(ctx, uint(req.GetId()), uint(req.GetModeratorId()))
	if err != nil {
		return nil, h.wrap("TakeQueue", err)
	}
	return toProto(item), nil
}

func (h *Handler) ListCases(ctx context.Context, req *pb.ListCasesRequest) (*pb.ListCasesResponse, error) {
	params := cases.GetCasesParams{
		Pagination: pagination.Params{Page: int(req.GetPage()), PageSize: int(req.GetPageSize())},
	}
	if raw := req.GetStatus(); raw != "" {
		parsed := cases.Status(raw)
		if !parsed.IsValid() {
			return nil, h.wrap("ListCases", cases.ErrCaseStatusUnavailable(raw))
		}
		params.Status = &parsed
	}
	if raw := req.GetEntityType(); raw != "" {
		params.EntityType = &raw
	}

	res, err := h.service.GetCases(ctx, params)
	if err != nil {
		return nil, h.wrap("ListCases", err)
	}

	items := make([]*pb.Case, 0, len(res.Items))
	for i := range res.Items {
		items = append(items, toProto(&res.Items[i]))
	}
	return &pb.ListCasesResponse{
		Items:    items,
		Total:    res.Total,
		Page:     uint32(res.Page),
		PageSize: uint32(res.PageSize),
	}, nil
}

func (h *Handler) GetCase(ctx context.Context, req *pb.GetCaseRequest) (*pb.Case, error) {
	item, err := h.service.GetCase(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetCase", err)
	}
	return toProto(item), nil
}

func (h *Handler) AssignCase(ctx context.Context, req *pb.AssignCaseRequest) (*pb.Case, error) {
	item, err := h.service.AssignCase(ctx, uint(req.GetId()), uint(req.GetModeratorId()), uint(req.GetAssignedBy()))
	if err != nil {
		return nil, h.wrap("AssignCase", err)
	}

	return toProto(item), nil
}

func (h *Handler) ReviewCase(ctx context.Context, req *pb.ReviewCaseRequest) (*pb.Case, error) {
	item, err := h.service.ReviewAdminCase(ctx, uint(req.GetId()), cases.Status(req.GetStatus()), uint(req.GetModeratorId()), req.GetVerdict())
	if err != nil {
		return nil, h.wrap("ReviewCase", err)
	}
	return toProto(item), nil
}

func toProto(c *cases.Model) *pb.Case {
	res := &pb.Case{
		Id:         uint32(c.ID),
		EntityType: c.EntityType,
		EntityId:   uint32(c.EntityID),
		AuthorId:   uint32(c.AuthorID),
		Snapshot:   string(c.Snapshot),
		Status:     string(c.Status),
		Type:       string(c.Type),
		CreatedAt:  formatTime(c.CreatedAt),
		UpdatedAt:  formatTime(c.UpdatedAt),
		Verdict:    c.Verdict,
	}
	// 0 значит «не назначен»: идентификаторов с нулём не бывает.
	if c.ModeratorID != nil {
		res.ModeratorId = uint32(*c.ModeratorID)
	}
	return res
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

// wrap переводит доменные ошибки в коды gRPC: иначе на той стороне любая
// из них выглядит как Internal, и панель не отличит «нет тикета» от сбоя.
func (h *Handler) wrap(op string, err error) error {
	h.logger.Warn(op+" error", zap.Error(err))

	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	// Закрытый тикет — состояние, а не плохой запрос.
	var conflict *apperror.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	var unavailable *apperror.ServiceUnavailableError
	if errors.As(err, &unavailable) {
		return status.Error(codes.Unavailable, err.Error())
	}
	var forbidden *apperror.ForbiddenError
	if errors.As(err, &forbidden) {
		return status.Error(codes.PermissionDenied, err.Error())
	}
	var validation apperror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return status.Error(codes.Internal, "internal error")
}
