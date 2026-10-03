package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http/middleware"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/validation"
	markcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

type MarkHandlerDeps struct {
	UseCase *markcases.Application

	Logger *zap.Logger
}

type MarkHandler struct {
	useCase *markcases.Application

	logger *zap.Logger
}

// NewMarkHandler регистрирует раздел меток. Только чтение: модерации
// меток в панели нет — решение по продукту.
func NewMarkHandler(g *gin.RouterGroup, deps MarkHandlerDeps) {
	h := &MarkHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/marks")
	{
		r.GET("", auth.RequirePermission(permission.MarkRead), h.List)
		r.GET("/:id", auth.RequirePermission(permission.MarkRead), h.Get)
	}
}

type markURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

// Указатель у isEnded: отсутствие параметра значит «и те, и другие»,
// а false — «только действующие».
type listMarksQuery struct {
	Page       int    `form:"page" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	Search     string `form:"search" binding:"omitempty,max=128"`
	CategoryID uint   `form:"categoryId" binding:"omitempty,min=1"`
	UserID     uint   `form:"userId" binding:"omitempty,min=1"`
	IsEnded    *bool  `form:"isEnded"`
	// oneof перечисляет поля явно: неизвестное значение отвергается здесь,
	// не доходя до mark-service.
	SortBy   string `form:"sortBy" binding:"omitempty,oneof=markName category author likes shares status createdAt"`
	SortDesc bool   `form:"sortDesc"`
}

func (h *MarkHandler) List(c *gin.Context) {
	var query listMarksQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), mark.ListParams{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Search:     query.Search,
		CategoryID: query.CategoryID,
		UserID:     query.UserID,
		IsEnded:    query.IsEnded,
		SortBy:     query.SortBy,
		SortDesc:   query.SortDesc,
	})
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}

	// Страница берётся из ответа mark-service, а не из запроса: там
	// значения приведены к допустимым границам, и панель должна видеть
	// те же, по которым реально сделана выборка.
	params := pagination.Params{Page: page.Page, PageSize: page.PageSize}
	c.JSON(http.StatusOK, pagination.NewResponse(mapMarks(page.Items), params, page.Total))
}

func (h *MarkHandler) Get(c *gin.Context) {
	var uri markURI
	if err := c.ShouldBindUri(&uri); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapMark(item))
}
