package handlers

import (
	"net/http"
	"time"

	pnlerrors "github.com/PinLightTeam/pnl-pkg/errors"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlutils "github.com/PinLightTeam/pnl-pkg/utils/date"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/app/use_cases/comment_stat"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type statHandler struct {
	useCases *comment_stat.Application
	logger   *zap.Logger
}

type StatDeps struct {
	UseCases *comment_stat.Application
	Logger   *zap.Logger
}

func InitStatHandler(g *gin.RouterGroup, deps StatDeps) {
	h := &statHandler{useCases: deps.UseCases, logger: deps.Logger}
	statGroup := g.Group("/stats")
	{
		statGroup.GET("/", h.Stat)
	}
}

func (h *statHandler) Stat(c *gin.Context) {
	var req pnlutils.Query

	if err := c.ShouldBind(&req); err != nil {
		pnlerrors.AbortWithBindingError(c, err)
		return
	}
	period, err := req.Resolve(time.Now(), time.UTC)
	if err != nil {
		pnlerrors.AbortWithBindingError(c, err)
		return
	}

	res, err := h.useCases.GetStat.Handle(c.Request.Context(), comment_stat.GetStatCommand{
		UserID: 1,
		Period: period,
	})
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"stat1": res.Current,
		"stat2": res.Previous,
	})
}
