package handlers

import (
	"net/http"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlmiddleware "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlhttputils "github.com/PinLightTeam/pnl-pkg/transport/http/utils"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/achievement"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AchievementDeps struct {
	Service achievement.Service

	Logger *zap.Logger
}

type handler struct {
	service achievement.Service

	logger *zap.Logger
}

func InitAchievementHandler(g *gin.RouterGroup, deps AchievementDeps) {
	h := &handler{
		service: deps.Service,
		logger:  deps.Logger,
	}
	r := g.Group("/achievement")
	{
		r.POST("/create", pnlmiddleware.AdminOnly(), h.CreateAchievement)
		r.GET("/:achID", h.GetAchievmentInfo)
		r.GET("/all", h.GetAllAchievents)
		u := r.Group("/user/:userID")
		{
			u.GET("", h.GetUserAchievements)
			u.GET("/nearest", h.GetUserNearlyAchievements)
		}
	}
}

type AchievementRequest struct {
	Code         string `form:"code" binding:"required"`
	Title        string `form:"title" binding:"required"`
	Desc         string `form:"desc" binding:"required"`
	TriggerEvent string `form:"triggerEvent" binding:"required"`
	Threshold    uint   `form:"threshold" binding:"required"`
	RewardID     uint   `form:"rewardId" binding:"required"`
	NextID       *uint  `form:"nextId" binding:"omitempty"`
	// Icon — имя иконки из iconfy ("mdi:trophy-outline"). Раньше сюда
	// загружался файл; теперь картинку рисует клиент по этому имени.
	Icon string `form:"icon" binding:"required,max=128"`
}

func (h *handler) CreateAchievement(c *gin.Context) {
	var req AchievementRequest
	if err := c.ShouldBind(&req); err != nil {
		pnlerror.AbortWithBindingError(c, err)
		return
	}

	achievement, err := h.service.CreateAchievement(c.Request.Context(), achievement.Input{
		Code:         req.Code,
		Title:        req.Title,
		Desc:         req.Desc,
		TriggerEvent: req.TriggerEvent,
		Threshold:    req.Threshold,
		RewardID:     req.RewardID,
		NextID:       req.NextID,
		Icon:         req.Icon,
	})
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"achievement": ToAchievementResponse(achievement),
	})
}

func (h *handler) GetAchievements(c *gin.Context) {
}

func (h *handler) GetUserAchievements(c *gin.Context) {
	var params pnlpagination.Params
	if err := c.ShouldBind(&params); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	userID, err := pnlhttputils.ParsePathParams(c, "userID")
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	achs, total, err := h.service.GetAchievements(c.Request.Context(), userID, params)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	res := ToUserAchievementResponseList(achs)
	c.JSON(http.StatusOK, pnlpagination.NewResponse(res, params, total))
}

func (h *handler) GetUserNearlyAchievements(c *gin.Context) {
	userID, err := pnlhttputils.ParsePathParams(c, "userID")
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	items, err := h.service.GetNearestAchievements(c.Request.Context(), userID)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": ToNearestAchievementResponseList(items),
	})
}

func (h *handler) GetAchievmentInfo(c *gin.Context) {
	achID, err := pnlhttputils.ParsePathParams(c, "achID")
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	res, err := h.service.GetAchievent(c.Request.Context(), achID)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, ToAchievementResponse(res))
}

func (h *handler) GetAllAchievents(c *gin.Context) {
	var req pnlpagination.Params
	if err := c.ShouldBind(&req); err != nil {
		pnlerror.AbortWithBindingError(c, err)
		return
	}

	achs, err := h.service.GetAllAchievements(c.Request.Context(), req)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	res := ToAchievementResponseList(achs)
	c.JSON(http.StatusOK, res)
}
