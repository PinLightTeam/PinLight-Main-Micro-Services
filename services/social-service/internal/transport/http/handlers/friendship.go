package handlers

import (
	"net/http"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/service/friendship"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/http/dto"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type FriendshipDeps struct {
	Service *friendship.Service

	Logger *zap.Logger
}

type FriendshipHandler struct {
	service *friendship.Service
	logger  *zap.Logger
}

func RegisterFriendshipHandler(g *gin.RouterGroup, deps FriendshipDeps) {
	h := &FriendshipHandler{
		service: deps.Service,
		logger:  deps.Logger,
	}
	group := g.Group("/friends")
	{
		group.POST("/request", pnlauth.AuthRequired(), h.SendRequestHandle)
		group.POST("/accept", pnlauth.AuthRequired(), h.AcceptRequestHandle)
		group.POST("/decline", pnlauth.AuthRequired(), h.DeclineRequestHandle)
		group.POST("/remove", pnlauth.AuthRequired(), h.RemoveHandle)
		group.GET("", pnlauth.AuthRequired(), h.GetFriendsHandle)
		group.GET("/", pnlauth.AuthRequired(), h.GetFriendsHandle)
	}
}

func (h *FriendshipHandler) SendRequestHandle(c *gin.Context) {
	userID, friendID, ok := h.bindMutation(c)
	if !ok {
		return
	}
	if err := h.service.SendRequest(c.Request.Context(), userID, friendID); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *FriendshipHandler) AcceptRequestHandle(c *gin.Context) {
	userID, friendID, ok := h.bindMutation(c)
	if !ok {
		return
	}
	if err := h.service.AcceptRequest(c.Request.Context(), userID, friendID); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *FriendshipHandler) DeclineRequestHandle(c *gin.Context) {
	userID, friendID, ok := h.bindMutation(c)
	if !ok {
		return
	}
	if err := h.service.DeclineRequest(c.Request.Context(), userID, friendID); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *FriendshipHandler) RemoveHandle(c *gin.Context) {
	userID, friendID, ok := h.bindMutation(c)
	if !ok {
		return
	}
	if err := h.service.Remove(c.Request.Context(), userID, friendID); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *FriendshipHandler) GetFriendsHandle(c *gin.Context) {
	uData, err := pnlhelper.GetUserInfo(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	var req dto.FriendsSearchParams
	if err := c.ShouldBind(&req); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	params := &friendship.FriendsSearchParams{Pagination: pnlpagination.Params{
		Page:     req.Page,
		PageSize: req.PageSize,
	}}

	profiles, count, err := h.service.GetFriendsProfile(c.Request.Context(), uint(uData.UserID), params)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	items := dto.NewSearchProfileItems(profiles)
	c.JSON(http.StatusOK, pnlpagination.NewResponse(items, params.Pagination, count))
}

func (h *FriendshipHandler) bindMutation(c *gin.Context) (userID, friendID uint, ok bool) {
	uData, err := pnlhelper.GetUserInfo(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return 0, 0, false
	}
	var req dto.FriendRequest
	if err := c.ShouldBind(&req); err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return 0, 0, false
	}
	return uint(uData.UserID), req.UserID, true
}
