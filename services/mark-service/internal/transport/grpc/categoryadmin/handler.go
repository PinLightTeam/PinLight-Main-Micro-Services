// Package categoryadmin — gRPC-сервер управления категориями для админ-панели.
package categoryadmin

import (
	"context"
	"errors"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlmarkadmin "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/category"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pnlmarkadmin.UnimplementedCategoryAdminServiceServer

	useCase *category.Application
	logger  *zap.Logger
}

func NewHandler(useCase *category.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) ListCategories(ctx context.Context, req *pnlmarkadmin.ListCategoriesRequest) (*pnlmarkadmin.ListCategoriesResponse, error) {
	items, err := h.useCase.ListAll.Handle(ctx, req.GetSearch(), int(req.GetLimit()))
	if err != nil {
		return nil, h.wrap("ListCategories", err)
	}

	res := make([]*pnlmarkadmin.Category, 0, len(items))
	for _, item := range items {
		res = append(res, toProto(item))
	}
	return &pnlmarkadmin.ListCategoriesResponse{Items: res}, nil
}

func (h *Handler) GetCategory(ctx context.Context, req *pnlmarkadmin.GetCategoryRequest) (*pnlmarkadmin.Category, error) {
	item, err := h.useCase.GetByID.Handle(ctx, uint(req.GetId()))
	if err != nil {
		return nil, h.wrap("GetCategory", err)
	}
	return toProto(item), nil
}

func (h *Handler) CreateCategory(ctx context.Context, req *pnlmarkadmin.CreateCategoryRequest) (*pnlmarkadmin.Category, error) {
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

func (h *Handler) UpdateCategory(ctx context.Context, req *pnlmarkadmin.UpdateCategoryRequest) (*pnlmarkadmin.Category, error) {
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

func (h *Handler) DeleteCategory(ctx context.Context, req *pnlmarkadmin.DeleteCategoryRequest) (*pnlmarkadmin.DeleteCategoryResponse, error) {
	if err := h.useCase.Delete.Handle(ctx, uint(req.GetId())); err != nil {
		return nil, h.wrap("DeleteCategory", err)
	}
	return &pnlmarkadmin.DeleteCategoryResponse{Deleted: true}, nil
}

func toProto(c category.CategoryResult) *pnlmarkadmin.Category {
	return &pnlmarkadmin.Category{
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

	var notFound *pnlerror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	// Сюда же попадает «уже существует»: NewAlreadyExistsError
	// возвращает ConflictError.
	var conflict *pnlerror.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	var validation pnlerror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
