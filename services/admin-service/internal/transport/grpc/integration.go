// Package grpc — внутренний gRPC admin-service. Наружу не публикуется.
package grpc

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/adminintegration"
	integrationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/integration"
)

type IntegrationHandler struct {
	pb.UnimplementedIntegrationServiceServer

	get    *integrationcases.GetHandler
	logger *zap.Logger
}

func NewIntegrationHandler(get *integrationcases.GetHandler, logger *zap.Logger) *IntegrationHandler {
	return &IntegrationHandler{get: get, logger: logger}
}

func (h *IntegrationHandler) GetTelegram(ctx context.Context, _ *pb.GetTelegramRequest) (*pb.TelegramIntegration, error) {
	t, err := h.get.Handle(ctx)
	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return &pb.TelegramIntegration{}, nil
	}
	if err != nil {
		// Причину в ответ не отдаём: это может быть ошибка расшифровки.
		h.logger.Error("get telegram integration", zap.Error(err))
		return nil, status.Error(codes.Unavailable, "integration unavailable")
	}
	return &pb.TelegramIntegration{
		Configured: true,
		Token:      t.Token,
		ChannelId:  t.ChannelID,
		Version:    uint32(t.Version),
	}, nil
}
