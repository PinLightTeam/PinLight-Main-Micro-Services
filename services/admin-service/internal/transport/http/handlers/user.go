package handlers

import (
	"net/http"
	"strings"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserHandlerDeps struct {
	UseCase *user.Application

	Logger *zap.Logger
}

type UserHandler struct {
	useCase *user.Application

	logger *zap.Logger
}

func NewUserHandler(g *gin.RouterGroup, deps UserHandlerDeps) {
	h := &UserHandler{
		useCase: deps.UseCase,
		logger:  deps.Logger,
	}
	r := g.Group("/users")
	{
		r.GET("", pnlauth.RequirePermission(permission.UserRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.UserRead), h.Get)
		r.GET("/:id/profile", pnlauth.RequirePermission(permission.UserRead), h.GetProfile)
		r.PATCH("/:id/profile", pnlauth.RequirePermission(permission.UserManage), h.UpdateProfile)
		// Карточка: профиль + статистика. Отдельный путь, чтобы список
		// не платил за походы в mark-service и gamification.
		r.GET("/:id/card", pnlauth.RequirePermission(permission.UserRead), h.Card)
	}
}

type UserListParams struct {
	pnlpagination.Params
	Search      string `form:"search" binding:"omitempty,max=64"`
	IsActive    *bool  `form:"isActive" binding:"omitempty"`
	IsSuperuser *bool  `form:"isSuperuser" binding:"omitempty"`
}

func (h *UserHandler) List(c *gin.Context) {
	var req UserListParams
	if err := c.ShouldBindQuery(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	req.Defaults()

	res, err := h.useCase.List.Handle(c.Request.Context(), user.ListUsersQuery{
		Pagination:  req.Params,
		Search:      strings.TrimSpace(req.Search),
		IsActive:    req.IsActive,
		IsSuperuser: req.IsSuperuser,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, pnlpagination.NewResponse(mapListItems(res.Items), req.Params, res.Total))
}

type UserURI struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	var uri UserURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	profile, err := h.useCase.UpdateProfile.Get(c.Request.Context(), uint(uri.ID))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var uri UserURI
	var req struct {
		Username string `json:"username" binding:"required,max=64"`
		Tag      string `json:"tag" binding:"required,max=64"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := h.useCase.UpdateProfile.Handle(c.Request.Context(), uint(uri.ID), req.Username, req.Tag); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *UserHandler) Get(c *gin.Context) {
	var uri UserURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	res, err := h.useCase.Get.Handle(c.Request.Context(), user.GetUserQuery{UserID: uri.ID})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapDetail(res))
}

type CardQuery struct {
	// Глубина графика активности; 0 — значение по умолчанию (30 дней).
	ActivityDays int `form:"activityDays" binding:"omitempty,min=1,max=365"`
}

func (h *UserHandler) Card(c *gin.Context) {
	var uri UserURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	var q CardQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	res, err := h.useCase.Card.Handle(c.Request.Context(), user.GetCardQuery{
		UserID:       uri.ID,
		ActivityDays: q.ActivityDays,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapCard(res))
}
