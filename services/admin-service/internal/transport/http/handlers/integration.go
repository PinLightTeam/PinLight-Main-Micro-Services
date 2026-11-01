package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	ctxhelper "github.com/RealTimeMap/RealTimeMap-backend/pkg/helpers/context"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http/middleware"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/validation"
	integrationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/integration"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/integration"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

type IntegrationHandlerDeps struct {
	UseCase *integrationcases.Application

	Logger *zap.Logger
}

type IntegrationHandler struct {
	useCase *integrationcases.Application

	logger *zap.Logger
}

// NewIntegrationHandler регистрирует настройки бота Telegram-канала.
// Токен в ответах только маской: панель его не видит после сохранения.
func NewIntegrationHandler(g *gin.RouterGroup, deps IntegrationHandlerDeps) {
	h := &IntegrationHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/integrations/telegram")
	{
		r.GET("", auth.RequirePermission(permission.IntegrationRead), h.Get)
		r.PUT("", auth.RequirePermission(permission.IntegrationManage), h.Save)
		r.DELETE("", auth.RequirePermission(permission.IntegrationManage), h.Disconnect)
	}
}

// saveTelegramBody — пустой token при правке оставляет прежний.
type saveTelegramBody struct {
	Token     string `json:"token" binding:"max=128"`
	ChannelID string `json:"channelId" binding:"max=64"`
}

type TelegramIntegrationResponse struct {
	Configured bool   `json:"configured"`
	ChannelID  string `json:"channelId,omitempty"`
	// TokenMask — id бота и последние 4 символа секрета.
	TokenMask string             `json:"tokenMask,omitempty"`
	BotID     string             `json:"botId,omitempty"`
	Version   uint               `json:"version,omitempty"`
	UpdatedAt *time.Time         `json:"updatedAt,omitempty"`
	UpdatedBy *PostActorResponse `json:"updatedBy,omitempty"`
}

func mapTelegram(t *integration.Telegram) TelegramIntegrationResponse {
	return TelegramIntegrationResponse{
		Configured: true,
		ChannelID:  t.ChannelID,
		TokenMask:  t.MaskedToken(),
		BotID:      t.BotID(),
		Version:    t.Version,
		UpdatedAt:  &t.UpdatedAt,
		UpdatedBy:  &PostActorResponse{ID: t.UpdatedBy.ID, Name: t.UpdatedBy.Name},
	}
}

// Get — неподключённый бот не ошибка: панель покажет пустую форму.
func (h *IntegrationHandler) Get(c *gin.Context) {
	t, err := h.useCase.Get.Handle(c.Request.Context())
	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		c.JSON(http.StatusOK, TelegramIntegrationResponse{})
		return
	}
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapTelegram(t))
}

func (h *IntegrationHandler) Save(c *gin.Context) {
	var body saveTelegramBody
	if err := c.ShouldBindJSON(&body); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	id, err := ctxhelper.GetUserID(c)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}

	t, err := h.useCase.Save.Handle(c.Request.Context(),
		integration.TelegramParams{Token: body.Token, ChannelID: body.ChannelID},
		integration.Actor{ID: uint(id), Name: c.GetHeader("X-User-Name")})
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapTelegram(t))
}

func (h *IntegrationHandler) Disconnect(c *gin.Context) {
	if err := h.useCase.Disconnect.Handle(c.Request.Context()); err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}
