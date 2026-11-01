package grpc

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/adminpost"
	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

type PostDeliveryHandler struct {
	pb.UnimplementedPostDeliveryServiceServer

	report *postcases.ReportDeliveryHandler
	logger *zap.Logger
}

func NewPostDeliveryHandler(report *postcases.ReportDeliveryHandler, logger *zap.Logger) *PostDeliveryHandler {
	return &PostDeliveryHandler{report: report, logger: logger}
}

func (h *PostDeliveryHandler) ReportDelivery(ctx context.Context, req *pb.ReportDeliveryRequest) (*pb.ReportDeliveryResponse, error) {
	switch req.GetStatus() {
	case pb.DeliveryStatus_DELIVERY_STATUS_DELIVERED, pb.DeliveryStatus_DELIVERY_STATUS_FAILED:
	default:
		return nil, status.Error(codes.InvalidArgument, "unknown delivery status")
	}

	err := h.report.Handle(ctx, post.DeliveryReport{
		PostID:    uint(req.GetPostId()),
		Version:   uint(req.GetVersion()),
		Delivered: req.GetStatus() == pb.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
		Error:     req.GetError(),
	})
	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return nil, status.Error(codes.NotFound, "post not found")
	}
	if err != nil {
		h.logger.Error("report post delivery", zap.Uint32("post_id", req.GetPostId()), zap.Error(err))
		return nil, status.Error(codes.Unavailable, "delivery report unavailable")
	}
	return &pb.ReportDeliveryResponse{}, nil
}
