package handlers

import (
	"net/http"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	categorycases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CategoryHandlerDeps struct {
	UseCase *categorycases.Application

	Logger *zap.Logger
}

type CategoryHandler struct {
	useCase *categorycases.Application

	logger *zap.Logger
}

func NewCategoryHandler(g *gin.RouterGroup, deps CategoryHandlerDeps) {
	h := &CategoryHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/categories")
	{
		r.GET("", pnlauth.RequirePermission(permission.CategoryRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.CategoryRead), h.Get)
		r.POST("", pnlauth.RequirePermission(permission.CategoryManage), h.Create)
		r.PATCH("/:id", pnlauth.RequirePermission(permission.CategoryManage), h.Update)
		r.DELETE("/:id", pnlauth.RequirePermission(permission.CategoryManage), h.Delete)
	}
}

// Параметры подсказки в выпадающем списке. Без них ответ — весь
// справочник, как и раньше: раздел «Категории» ничего не присылает.
type listCategoriesQuery struct {
	Search string `form:"search" binding:"omitempty,max=64"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100"`
}

type categoryURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

type createCategoryRequest struct {
	CategoryName string `json:"categoryName" binding:"required,max=64"`
	Color        string `json:"color" binding:"required,hexcolor"`
	Icon         string `json:"icon" binding:"omitempty,max=128"`
}

// Указатели, а не значения: не присланное поле не меняется, иначе правка
// одного цвета затирала бы имя и иконку.
type updateCategoryRequest struct {
	CategoryName *string `json:"categoryName" binding:"omitempty,max=64"`
	Color        *string `json:"color" binding:"omitempty,hexcolor"`
	Icon         *string `json:"icon" binding:"omitempty,max=128"`
	IsActive     *bool   `json:"isActive"`
}

func (h *CategoryHandler) List(c *gin.Context) {
	var query listCategoriesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	items, err := h.useCase.List.Handle(c.Request.Context(), query.Search, query.Limit)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapCategories(items))
}

func (h *CategoryHandler) Get(c *gin.Context) {
	var uri categoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapCategory(item))
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req createCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Create.Handle(c.Request.Context(), category.CreateParams{
		CategoryName: req.CategoryName,
		Color:        req.Color,
		Icon:         req.Icon,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, mapCategory(item))
}

func (h *CategoryHandler) Update(c *gin.Context) {
	var uri categoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var req updateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Update.Handle(c.Request.Context(), uri.ID, category.UpdateParams{
		CategoryName: req.CategoryName,
		Color:        req.Color,
		Icon:         req.Icon,
		IsActive:     req.IsActive,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapCategory(item))
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	var uri categoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	if err := h.useCase.Delete.Handle(c.Request.Context(), uri.ID); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}
