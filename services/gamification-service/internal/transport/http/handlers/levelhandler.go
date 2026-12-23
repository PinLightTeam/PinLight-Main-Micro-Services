package handlers

import (
	"net/http"
	"time"

	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlcache "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/cache"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/app/dto"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/level"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	service *level.Service

	logger *zap.Logger
}
type LevelDeps struct {
	Service *level.Service
	Cache   pnlcache.Cache
	Logger  *zap.Logger
}

func RegisterLevelHandler(g *gin.RouterGroup, deps LevelDeps) {
	h := &Handler{service: deps.Service, logger: deps.Logger}
	r := g.Group("/level")
	{
		r.GET("/", pnlcache.Middleware(deps.Cache, pnlcache.Options{Prefix: "levels", TTL: 15 * time.Minute}), h.GetLevels)
	}
}

func (h *Handler) GetLevels(c *gin.Context) {

	levels, err := h.service.GetLevels(c.Request.Context())
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, dto.NewMultiResponse(levels))
}
