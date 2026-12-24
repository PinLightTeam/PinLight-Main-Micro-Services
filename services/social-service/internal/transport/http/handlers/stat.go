package handlers

import (
	"net/http"
	"strconv"
	"time"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlcache "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/cache"
	pnlcheckers "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/checkers"

	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/repository"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/service/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/http/dto"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type StatHandler struct {
	service *profile.StatService
	logger  *zap.Logger
}

type StatDeps struct {
	Service     *profile.StatService
	ProfileRepo repository.ProfileRepository
	Redis       *redis.Client
	Logger      *zap.Logger
}

func RegisterStatHandler(g *gin.RouterGroup, deps StatDeps) {
	handler := &StatHandler{
		service: deps.Service,
		logger:  deps.Logger,
	}
	c := pnlcache.NewRedisCache(deps.Redis, deps.Logger)
	statGroup := g.Group("/:profileID")
	//statGroup.Use(
	//	pnlcache.Middleware(c, pnlcache.Options{TTL: time.Minute * 5, Prefix: "stat_cache"}),
	//	pnlcheckers.Exist(deps.ProfileRepo.Exist, handler.logger, "profileID"),
	//)
	{
		statGroup.GET("/statistics/summary",
			pnlcache.Middleware(c, pnlcache.Options{TTL: time.Minute * 5, Prefix: "summary_cache"}),
			pnlcheckers.Exist(deps.ProfileRepo.Exist, handler.logger, "profileID"),
			handler.withProfileID(handler.GetProfileSummaryStat),
		)
		statGroup.GET("/statistics/monthly",
			pnlcache.Middleware(c, pnlcache.Options{TTL: time.Minute * 5, Prefix: "monthly_cache"}),
			pnlcheckers.Exist(deps.ProfileRepo.Exist, handler.logger, "profileID"),
			handler.withProfileID(handler.GetProfileMonthlyActivity),
		)
		statGroup.GET("/statistics/heatmap",
			pnlcache.Middleware(c, pnlcache.Options{TTL: time.Minute * 5, Prefix: "heatmap_cache"}),
			pnlcheckers.Exist(deps.ProfileRepo.Exist, handler.logger, "profileID"),
			handler.withProfileID(handler.GetHeatMap),
		)
		statGroup.GET("/statistics/categories",
			pnlcache.Middleware(c, pnlcache.Options{TTL: time.Minute * 5, Prefix: "categories_cache"}),
			pnlcheckers.Exist(deps.ProfileRepo.Exist, handler.logger, "profileID"),
			handler.withProfileID(handler.GetPopularUserCategories),
		)
	}
}

//func (h *StatHandler) GetStatBlock(c *gin.Context) {
//	var req date.Query
//	if err := c.ShouldBind(&req); err != nil {
//		pnlerrorhandler.HandleError(c, err, h.logger)
//		return
//	}
//
//	resolve, err := req.Resolve(time.Now(), time.UTC)
//	if err != nil {
//		pnlerrorhandler.HandleError(c, err, h.logger)
//		return
//	}
//
//	cS, cE := resolve.Current()
//	pS, pE := resolve.Previous()
//	c.JSON(200, gin.H{
//		"status":        "ok",
//		"currentStart":  cS,
//		"currentEnd":    cE,
//		"previousStart": pS,
//		"previousEnd":   pE,
//	})
//
//}

func (h *StatHandler) GetProfileSummaryStat(c *gin.Context, pID uint) {
	marks, friends, subs, subscriptions, err := h.service.GetProfileSummaryStat(c.Request.Context(), pID)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	res := dto.NewSummaryProfileStat(marks, friends, subs, subscriptions)
	c.JSON(http.StatusOK, res)
}

func (h *StatHandler) GetProfileMonthlyActivity(c *gin.Context, pID uint) {
	res, err := h.service.GetUserMonthlyActivity(c.Request.Context(), pID)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewMultipleMonthlyActivity(res))
}

func (h *StatHandler) GetHeatMap(c *gin.Context, pID uint) {
	var req dto.DateRangeParam
	if err := c.ShouldBind(&req); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	req.Defaults()
	activities, err := h.service.GetUserMarksHeatMap(c.Request.Context(), pID, req.Start, req.End)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewHeatmapResponse(activities, req.Start, req.End))

}

func (h *StatHandler) GetPopularUserCategories(c *gin.Context, pID uint) {
	result, err := h.service.GetPopularCategories(c.Request.Context(), pID)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	response := dto.NewMultiplePopularCategoryResponse(result)
	c.JSON(http.StatusOK, response)
}

func parseProfileID(c *gin.Context) (uint, error) {
	pID, err := strconv.Atoi(c.Param("profileID"))
	if err != nil {
		err = pnlapperror.NewFieldValidationError("profileID", "profileID must be a number", "value_error", c.Param("profileID"))
		return 0, err
	}
	return uint(pID), nil
}

func (h *StatHandler) withProfileID(fn func(*gin.Context, uint)) gin.HandlerFunc {
	return func(c *gin.Context) {
		pID, err := parseProfileID(c)
		if err != nil {
			pnlerrorhandler.HandleError(c, err, h.logger)
			return
		}
		fn(c, pID)
	}
}
