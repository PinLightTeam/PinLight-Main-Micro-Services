// Package categoryadmin — gRPC-сервер управления категориями для админ-панели.
package categoryadmin

import (
	"context"
	"errors"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/category"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pb.UnimplementedCategoryAdminServiceServer

	useCase *category.Application
	logger  *zap.Logger
}

func NewHandler(useCase *category.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) ListCategories(ctx context.Context, req *pb.ListCategoriesRequest) (*pb.ListCategoriesResponse, error) {
	items, err := h.useCase.ListAll.Handle(ctx, req.GetSearch(), int(req.GetLimit()))
	if err != nil {
		return nil, h.wrap("ListCategories", err)
	}

	res := make([]*pb.Category, 0, len(items))
	for _, item := range items {
		res = append(res, toProto(item))
	}
	return &pb.ListCategoriesResponse{Items: res}, nil
}

func (h *Handler) GetCategory(ctx context.Context, req *pb.GetCategoryRequest) (*pb.Category, error) {
	item, err := h.useCase.GetByID.Handle(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetCategory", err)
	}
	return toProto(item), nil
}

func (h *Handler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.Category, error) {
	item, err := h.useCase.Create.Handle(ctx, category.CreateCategoryCommand{
		CategoryName: req.GetCategoryName(),
		Color:        req.GetColor(),
		Icon:         req.GetIcon(),
	})
	if err != nil {
		return nil, h.wrap("CreateCategory", err)
	}
	return toProto(item), nil
}

func (h *Handler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.Category, error) {
	item, err := h.useCase.Update.Handle(ctx, category.UpdateCategoryCommand{
		ID:           uint(req.GetId()),
		CategoryName: req.CategoryName,
		Color:        req.Color,
		Icon:         req.Icon,
		IsActive:     req.IsActive,
	})
	if err != nil {
		return nil, h.wrap("UpdateCategory", err)
	}
	return toProto(item), nil
}

func (h *Handler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*pb.DeleteCategoryResponse, error) {
	if err := h.useCase.Delete.Handle(ctx, uint(req.GetId())); err != nil {
		return nil, h.wrap("DeleteCategory", err)
	}
	return &pb.DeleteCategoryResponse{Deleted: true}, nil
}

func toProto(c category.CategoryResult) *pb.Category {
	return &pb.Category{
		Id:           uint32(c.ID),
		CategoryName: c.CategoryName,
		Color:        c.Color,
		Icon:         c.Icon,
		IsActive:     c.IsActive,
	}
}

// wrap переводит доменные ошибки в коды gRPC: иначе на той стороне
// любая из них выглядит как Internal, и панель не отличит «не найдено»
// от «категория занята».
func (h *Handler) wrap(op string, err error) error {
	h.logger.Error(op+" error", zap.Error(err))

	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	// Сюда же попадает «уже существует»: NewAlreadyExistsError
	// возвращает ConflictError.
	var conflict *apperror.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	var validation apperror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
