// Package notificationadmin — gRPC-сервер ручных push-уведомлений
// для админ-панели.
package notificationadmin

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/notificationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/app/use_cases/push"
)

type Handler struct {
	pb.UnimplementedNotificationAdminServiceServer

	useCase *push.Application
	logger  *zap.Logger
}

func NewHandler(useCase *push.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) SendToUser(ctx context.Context, req *pb.SendToUserRequest) (*pb.SendResult, error) {
	res, err := h.useCase.SendToUser.Handle(ctx, uint(req.GetUserId()), fromProto(req.GetPush()))
	if err != nil {
		return nil, h.wrap("SendToUser", err)
	}

	return &pb.SendResult{
		Devices: uint32(res.Devices),
		Sent:    uint32(res.Sent),
		Failed:  uint32(res.Failed),
		Skipped: uint32(res.Skipped),
	}, nil
}

func (h *Handler) Broadcast(ctx context.Context, req *pb.BroadcastRequest) (*pb.BroadcastAccepted, error) {
	devices, err := h.useCase.Broadcast.Start(ctx, fromProto(req.GetPush()))
	if err != nil {
		return nil, h.wrap("Broadcast", err)
	}
	return &pb.BroadcastAccepted{Devices: uint32(devices)}, nil
}

func fromProto(p *pb.Push) push.Push {
	return push.Push{
		Title: p.GetTitle(),
		Body:  p.GetBody(),
		Data:  p.GetData(),
	}
}

// wrap переводит доменные ошибки в коды gRPC, иначе на той стороне
// любая из них выглядит как Internal.
func (h *Handler) wrap(op string, err error) error {
	h.logger.Error(op+" error", zap.Error(err))

	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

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
