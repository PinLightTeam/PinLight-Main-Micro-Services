// Package notificationadmin — gRPC-сервер ручных push-уведомлений
// для админ-панели.
package notificationadmin

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/notificationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/app/use_cases/push"
)

type Handler struct {
	pnlpb.UnimplementedNotificationAdminServiceServer

	useCase *push.Application
	logger  *zap.Logger
}

func NewHandler(useCase *push.Application, logger *zap.Logger) *Handler {
	return &Handler{useCase: useCase, logger: logger}
}

func (h *Handler) SendToUser(ctx context.Context, req *pnlpb.SendToUserRequest) (*pnlpb.SendResult, error) {
	res, err := h.useCase.SendToUser.Handle(ctx, uint(req.GetUserId()), fromProto(req.GetPush()))
	if err != nil {
		return nil, h.wrap("SendToUser", err)
	}

	return &pnlpb.SendResult{
		Devices: uint32(res.Devices),
		Sent:    uint32(res.Sent),
		Failed:  uint32(res.Failed),
		Skipped: uint32(res.Skipped),
	}, nil
}

func (h *Handler) Broadcast(ctx context.Context, req *pnlpb.BroadcastRequest) (*pnlpb.BroadcastAccepted, error) {
	devices, err := h.useCase.Broadcast.Start(ctx, fromProto(req.GetPush()))
	if err != nil {
		return nil, h.wrap("Broadcast", err)
	}
	return &pnlpb.BroadcastAccepted{Devices: uint32(devices)}, nil
}

func fromProto(p *pnlpb.Push) push.Push {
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

	var notFound *pnlapperror.NotFoundError
	if errors.As(err, &notFound) {
		return status.Error(codes.NotFound, err.Error())
	}

	var conflict *pnlapperror.ConflictError
	if errors.As(err, &conflict) {
		return status.Error(codes.FailedPrecondition, err.Error())
	}

	var validation pnlapperror.DomainError
	if errors.As(err, &validation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	return status.Error(codes.Internal, "internal error")
}
