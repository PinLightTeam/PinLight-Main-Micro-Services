package stats

import (
	"context"

	pnlmarkstat "github.com/PinLightTeam/pnl-proto/pkg/pb/markstat"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/mark_stat"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	pnlmarkstat.MarkStatsServiceServer

	useCase *mark_stat.Application
	logger  *zap.Logger
}

func NewHandler(useCase *mark_stat.Application, logger *zap.Logger) *Handler {
	return &Handler{
		useCase: useCase,
		logger:  logger,
	}
}

func (h *Handler) GetUserMarksCount(ctx context.Context, req *pnlmarkstat.MarksCountRequest) (*pnlmarkstat.MarksCountResponse, error) {
	count, err := h.useCase.GetMarkCount.Handle(ctx, uint(req.GetUserId()))
	if err != nil {
		h.logger.Error("GetUserMarksCount error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return toCountResponse(count), nil
}

func (h *Handler) GetUserMarksMonthlyActivity(ctx context.Context, req *pnlmarkstat.MarksMonthlyActivityRequest) (*pnlmarkstat.UserMarksActivityResponse, error) {
	activities, err := h.useCase.GetMonthActivity.Handle(ctx, uint(req.GetUserId()), int(req.GetYear()))
	if err != nil {
		h.logger.Error("GetUserMarksMonthlyActivity error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return toActivityResponse(activities), nil
}

func (h *Handler) GetUserMarksHeatMap(ctx context.Context, req *pnlmarkstat.MarksHeatMapRequest) (*pnlmarkstat.MarksHeatMapResponse, error) {
	activities, err := h.useCase.GetHeatMap.Handle(ctx, uint(req.GetUserId()), req.GetStartDate().AsTime(), req.GetEndDate().AsTime())
	if err != nil {
		h.logger.Error("GetUserMarksHeatMap error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return toDayActivity(activities), nil
}

func (h *Handler) GetPopularUserCategories(ctx context.Context, req *pnlmarkstat.PopularCategoriesRequest) (*pnlmarkstat.PopularCategoriesResponse, error) {
	categories, err := h.useCase.GetCategories.Handle(ctx, uint(req.GetUserId()), int(req.GetTopN()))
	if err != nil {
		h.logger.Error("GetPopularUserCategories error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return toPopularCategoriesResponse(categories), nil
}

func (h *Handler) GetUserLikesReceived(ctx context.Context, req *pnlmarkstat.UserEngagementRequest) (*pnlmarkstat.LikesReceivedResponse, error) {
	count, err := h.useCase.GetLikes.Handle(ctx, uint(req.GetUserId()))
	if err != nil {
		h.logger.Error("GetUserLikesReceived error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return &pnlmarkstat.LikesReceivedResponse{Count: count}, nil
}

func (h *Handler) GetUserSharesReceived(ctx context.Context, req *pnlmarkstat.UserEngagementRequest) (*pnlmarkstat.SharesReceivedResponse, error) {
	count, err := h.useCase.GetShares.Handle(ctx, uint(req.GetUserId()))
	if err != nil {
		h.logger.Error("GetUserSharesReceived error", zap.Error(err))
		return nil, status.Error(codes.Internal, "internal err")
	}
	return &pnlmarkstat.SharesReceivedResponse{Count: count}, nil
}

func toDayActivity(data []mark_stat.DayActivityResult) *pnlmarkstat.MarksHeatMapResponse {
	result := make([]*pnlmarkstat.MarkHeatMapResponse, 0, len(data))
	for _, d := range data {
		result = append(result, &pnlmarkstat.MarkHeatMapResponse{
			Day:   timestamppb.New(d.Day),
			Count: d.Count,
		})
	}
	return &pnlmarkstat.MarksHeatMapResponse{
		Activity: result,
	}
}

func toActivityResponse(data []mark_stat.MonthlyActivityResult) *pnlmarkstat.UserMarksActivityResponse {
	results := make([]*pnlmarkstat.MarkMonthResponse, 0, len(data))
	for _, item := range data {
		results = append(results, &pnlmarkstat.MarkMonthResponse{
			Month: item.Month,
			Count: item.Count,
		})
	}
	return &pnlmarkstat.UserMarksActivityResponse{
		Activities: results,
	}
}

func toPopularCategoriesResponse(data []mark_stat.CategoryStatResult) *pnlmarkstat.PopularCategoriesResponse {
	results := make([]*pnlmarkstat.PopularCategoriesItem, 0, len(data))
	for _, item := range data {
		results = append(results, &pnlmarkstat.PopularCategoriesItem{
			CategoryName: item.CategoryName,
			Percent:      item.Percent,
			Count:        item.Count,
		})
	}
	return &pnlmarkstat.PopularCategoriesResponse{
		Categories: results,
	}
}

func toCountResponse(count int64) *pnlmarkstat.MarksCountResponse {
	return &pnlmarkstat.MarksCountResponse{
		Count: count,
	}
}
