package handlers

import (
	"net/http"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/domain/key"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ApiKeyDeps struct {
	Service *key.ApiKeyService

	Logger *zap.Logger
}

type ApiKeyHandler struct {
	service *key.ApiKeyService
	logger  *zap.Logger
}

func NewApiKeyHandler(g *gin.RouterGroup, deps ApiKeyDeps) {
	h := &ApiKeyHandler{
		service: deps.Service,
		logger:  deps.Logger,
	}

	r := g.Group("/keys")
	{
		r.POST("/create", pnlauth.AdminOnly(), h.Create)
	}
}

func (h *ApiKeyHandler) Create(c *gin.Context) {
	var req ApiKeyCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	token, err := h.service.CreateToken(c.Request.Context(), key.CreateKeyParams{
		Name:      req.Name,
		ExpiresAt: req.ExpiresAt,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, ApiKeyResponse{ApiKey: token})
}
