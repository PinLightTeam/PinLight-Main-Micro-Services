package grpc

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/adminpost"
	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

type PostDeliveryHandler struct {
	pnlpb.UnimplementedPostDeliveryServiceServer

	report *postcases.ReportDeliveryHandler
	logger *zap.Logger
}

func NewPostDeliveryHandler(report *postcases.ReportDeliveryHandler, logger *zap.Logger) *PostDeliveryHandler {
	return &PostDeliveryHandler{report: report, logger: logger}
}

func (h *PostDeliveryHandler) ReportDelivery(ctx context.Context, req *pnlpb.ReportDeliveryRequest) (*pnlpb.ReportDeliveryResponse, error) {
	switch req.GetStatus() {
	case pnlpb.DeliveryStatus_DELIVERY_STATUS_DELIVERED, pnlpb.DeliveryStatus_DELIVERY_STATUS_FAILED:
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown delivery status")
	}

	err := h.report.Handle(ctx, post.DeliveryReport{
		PostID:    uint(req.GetPostId()),
		Version:   uint(req.GetVersion()),
		Delivered: req.GetStatus() == pnlpb.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
		Error:     req.GetError(),
	})
	var notFound *pnlapperror.NotFoundError
	if errors.As(err, &notFound) {
		return nil, status.Error(codes.NotFound, "post not found")
	}
	if err != nil {
		h.logger.Error("report post delivery", zap.Uint32("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Unavailable, "delivery report unavailable")
	}
	return &pnlpb.ReportDeliveryResponse{}, nil
}
