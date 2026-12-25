package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/transport/http/dto"
)

type tokenHandler struct {
	service *token.Service

	logger *zap.Logger
}

type TokenDeps struct {
	Service *token.Service

	Logger *zap.Logger
}

func InitTokenHandler(g *gin.RouterGroup, deps TokenDeps) {
	h := &tokenHandler{
		service: deps.Service,
		logger:  deps.Logger,
	}
	r := g.Group("/tokens")
	{
		r.POST("", pnlauth.AuthRequired(), h.Create)
		r.PATCH("/me", pnlauth.AuthRequired(), h.UpdateSettings)
		r.DELETE("/me", pnlauth.AuthRequired(), h.Delete)
	}
}

func (h *tokenHandler) Create(c *gin.Context) {
	userID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	var req dto.CreateTokenRequest
	if err := c.ShouldBind(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	if err := h.service.Register(c.Request.Context(), req.ToParams(uint(userID))); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}

// Delete удаляет текущее устройство — клиент вызывает его перед выходом из
// аккаунта.
func (h *tokenHandler) Delete(c *gin.Context) {
	userID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	var req dto.DeleteTokenRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	if err := h.service.Unregister(c.Request.Context(), uint(userID), req.DeviceID); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}

// UpdateSettings меняет настройки уведомлений устройства, с которого пришёл
func (h *tokenHandler) UpdateSettings(c *gin.Context) {
	userID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	var req dto.UpdateSettingsRequest
	if err := c.ShouldBind(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	device, err := h.service.UpdateSettings(c.Request.Context(), req.ToParams(uint(userID)))
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, dto.NewSettingsResponse(device))
}
