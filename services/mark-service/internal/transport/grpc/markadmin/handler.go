// Package markadmin — gRPC-сервер просмотра меток для админ-панели.
package markadmin

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_admin"
)

type Handler struct {
	pb.UnimplementedMarkAdminServiceServer

	useCase *mark_admin.Application
	logger  *zap.Logger
}

func NewHandler(useCase *mark_admin.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) ListMarks(ctx context.Context, req *pb.ListMarksRequest) (*pb.ListMarksResponse, error) {
	res, err := h.useCase.List.Handle(ctx, mark_admin.ListMarksQuery{
		Page:       int(req.GetPage()),
		PageSize:   int(req.GetPageSize()),
		Search:     req.GetSearch(),
		CategoryID: uint(req.GetCategoryId()),
		UserID:     uint(req.GetUserId()),
		// Необязательное поле: nil означает «и те, и другие».
		IsEnded:  req.IsEnded,
		SortBy:   req.GetSortBy(),
		SortDesc: req.GetSortDesc(),
	})
	if err != nil {
		return nil, h.wrap("ListMarks", err)
	}

	items := make([]*pb.Mark, 0, len(res.Items))
	for _, item := range res.Items {
		items = append(items, toProto(item))
	}

	return &pb.ListMarksResponse{
		Items:    items,
		Total:    res.Total,
		Page:     uint32(res.Page),
		PageSize: uint32(res.PageSize),
	}, nil
}

func (h *Handler) GetMark(ctx context.Context, req *pb.GetMarkRequest) (*pb.Mark, error) {
	item, err := h.useCase.Get.Handle(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetMark", err)
	}
	return toProto(item), nil
}

func toProto(m mark_admin.MarkResult) *pb.Mark {
	return &pb.Mark{
		Id:             uint32(m.ID),
		MarkName:       m.MarkName,
		AdditionalInfo: m.AdditionalInfo,

		UserId:   uint32(m.UserID),
		UserName: m.UserName,

		CategoryId:    uint32(m.CategoryID),
		CategoryName:  m.CategoryName,
		CategoryColor: m.CategoryColor,
		CategoryIcon:  m.CategoryIcon,

		CreatedAt: formatTime(m.CreatedAt),
		StartAt:   formatTime(m.StartAt),
		EndAt:     formatTime(m.EndAt),

		IsTemp:  m.IsTemp,
		IsEnded: m.IsEnded,

		Latitude:  m.Latitude,
		Longitude: m.Longitude,

		LikesCount:  m.LikesCount,
		SharedCount: m.SharedCount,
		PhotosCount: uint32(m.PhotosCount),
	}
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

	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	var validation apperror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
