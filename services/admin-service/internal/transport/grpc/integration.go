// Package grpc — внутренний gRPC admin-service. Наружу не публикуется.
package grpc

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/adminintegration"
	integrationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/integration"
)

type IntegrationHandler struct {
	pnlpb.UnimplementedIntegrationServiceServer

	get    *integrationcases.GetHandler
	logger *zap.Logger
}

func NewIntegrationHandler(get *integrationcases.GetHandler, logger *zap.Logger) *IntegrationHandler {
	return &IntegrationHandler{get: get, logger: logger}
}

func (h *IntegrationHandler) GetTelegram(ctx context.Context, _ *pnlpb.GetTelegramRequest) (*pnlpb.TelegramIntegration, error) {
	t, err := h.get.Handle(ctx)
	var notFound *pnlapperror.NotFoundError
	if errors.As(err, &notFound) {
		return &pnlpb.TelegramIntegration{}, nil
	}
	if err != nil {
		// Причину в ответ не отдаём: это может быть ошибка расшифровки.
		h.logger.Error("get telegram integration", zap.Error(err))
		return nil, status.Error(codes.Unavailable, "integration unavailable")
	}
	return &pnlpb.TelegramIntegration{
		Configured: true,
		Token:      t.Token,
		ChannelId:  t.ChannelID,
		Version:    uint32(t.Version),
	}, nil
}
