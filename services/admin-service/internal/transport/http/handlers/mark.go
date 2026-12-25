package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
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

// NewMarkHandler регистрирует раздел меток.
//
// Модерация требует отдельного права: список открывают многие, а снимать
// метки с карты и удалять их доверено не всем.
//
// Скрытие — PATCH одного флага, а не POST /hide и POST /unhide: оба
// действия меняют одно и то же состояние, и парой путей их различать
// незачем. Удаление и восстановление, наоборот, разведены по методам:
// DELETE уже значит «удалить», и восстановление ему не парно.
func NewMarkHandler(g *gin.RouterGroup, deps MarkHandlerDeps) {
	h := &MarkHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/marks")
	{
		r.GET("", pnlauth.RequirePermission(permission.MarkRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.MarkRead), h.Get)
		r.PATCH("/:id", pnlauth.RequirePermission(permission.MarkModerate), h.Update)
		r.PATCH("/:id/content", pnlauth.RequirePermission(permission.MarkManage), h.EditContent)
		r.DELETE("/:id", pnlauth.RequirePermission(permission.MarkModerate), h.Delete)
		r.POST("/:id/restore", pnlauth.RequirePermission(permission.MarkModerate), h.Restore)
	}
}

// updateMarkRequest — правка метки из панели.
//
// Указатель с required: без него пропущенное поле превратилось бы в false
// и пустое тело означало бы «показать метку». Так опечатка в имени поля
// отвергается, а не выполняется как обратное действие.
//
// Больше менять нечего намеренно: название, описание и координаты — это
// содержимое, которое написал автор, и панель его не переписывает.
type updateMarkRequest struct {
	IsHidden *bool `json:"isHidden" binding:"required"`
}

type markURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

func (h *MarkHandler) EditContent(c *gin.Context) {
	var uri markURI
	var req struct {
		MarkName       string  `json:"markName" binding:"required,max=200"`
		AdditionalInfo *string `json:"additionalInfo" binding:"required,max=5000"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Edit.Handle(c.Request.Context(), uri.ID, req.MarkName, *req.AdditionalInfo)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapMark(item))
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
	SortBy   string `form:"sortBy" binding:"omitempty,oneof=markName category author likes shares status createdAt hidden"`
	SortDesc bool   `form:"sortDesc"`
	// Скрытые метки: не присланное поле не фильтрует.
	IsHidden *bool `form:"isHidden"`
	// Удалённые метки. По умолчанию их не видно — их показывают, чтобы
	// восстановить, и в обычном списке они только мешают.
	IncludeDeleted bool `form:"includeDeleted"`
	OnlyDeleted    bool `form:"onlyDeleted"`
}

func (h *MarkHandler) List(c *gin.Context) {
	var query listMarksQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), mark.ListParams{
		Page:           query.Page,
		PageSize:       query.PageSize,
		Search:         query.Search,
		CategoryID:     query.CategoryID,
		UserID:         query.UserID,
		IsEnded:        query.IsEnded,
		IsHidden:       query.IsHidden,
		IncludeDeleted: query.IncludeDeleted,
		OnlyDeleted:    query.OnlyDeleted,
		SortBy:         query.SortBy,
		SortDesc:       query.SortDesc,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	// Страница берётся из ответа mark-service, а не из запроса: там
	// значения приведены к допустимым границам, и панель должна видеть
	// те же, по которым реально сделана выборка.
	params := pnlpagination.Params{Page: page.Page, PageSize: page.PageSize}
	c.JSON(http.StatusOK, pnlpagination.NewResponse(mapMarks(page.Items), params, page.Total))
}

func (h *MarkHandler) Get(c *gin.Context) {
	var uri markURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapMark(item))
}

// Update меняет состояние метки. Сейчас это только скрытие с карты.
func (h *MarkHandler) Update(c *gin.Context) {
	var uri markURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var req updateMarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.SetHidden.Handle(c.Request.Context(), uri.ID, *req.IsHidden)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapMark(item))
}

// Delete удаляет метку мягко: данные остаются, и её можно восстановить
// через POST /marks/:id/restore.
func (h *MarkHandler) Delete(c *gin.Context) {
	var uri markURI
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

// Restore возвращает удалённую метку. Отдаёт её целиком: статус считается
// по сроку показа, и восстановленная метка может оказаться завершённой.
func (h *MarkHandler) Restore(c *gin.Context) {
	var uri markURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Restore.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapMark(item))
}
