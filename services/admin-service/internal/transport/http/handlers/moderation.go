package handlers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	ctxhelper "github.com/RealTimeMap/RealTimeMap-backend/pkg/helpers/context"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http/middleware"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/validation"
	moderationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/moderation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

type ModerationHandlerDeps struct {
	UseCase *moderationcases.Application

	Logger *zap.Logger
}

type ModerationHandler struct {
	useCase *moderationcases.Application

	logger *zap.Logger
}

// NewModerationHandler регистрирует тикеты модерации и их назначение.
func NewModerationHandler(g *gin.RouterGroup, deps ModerationHandlerDeps) {
	h := &ModerationHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/moderation/cases")
	{
		r.GET("", auth.RequirePermission(permission.ModerationRead), h.List)
		r.GET("/:id", auth.RequirePermission(permission.ModerationRead), h.Get)
		r.POST("/:id/assign", auth.RequirePermission(permission.ModerationAssign), h.Assign)
		r.POST("/:id/take", auth.RequirePermission(permission.ModerationTake), h.review("pending"))
		r.POST("/:id/confirm", auth.RequirePermission(permission.ModerationReview), h.review("confirmed"))
		r.POST("/:id/reject", auth.RequirePermission(permission.ModerationReview), h.review("rejected"))
	}
	g.GET("/moderation/queue", auth.RequirePermission(permission.ModerationRead), h.ListQueue)
	g.POST("/moderation/queue/:id/take", auth.RequirePermission(permission.ModerationTake), h.TakeQueue)
	g.GET("/moderation/candidates", auth.RequirePermission(permission.ModerationAssign), h.Candidates)
}

func (h *ModerationHandler) ListQueue(c *gin.Context) {
	var query struct {
		Page       int    `form:"page" binding:"omitempty,min=1"`
		PageSize   int    `form:"pageSize" binding:"omitempty,min=1,max=200"`
		EntityType string `form:"entityType" binding:"omitempty,oneof=mark comment"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	page, err := h.useCase.Queue.List(c.Request.Context(), moderation.ListParams{Page: query.Page, PageSize: query.PageSize, EntityType: query.EntityType})
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	items := make([]ModerationQueueItemResponse, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, ModerationQueueItemResponse{ID: item.ID, EntityType: item.EntityType, EntityID: item.EntityID, AuthorID: item.AuthorID, Snapshot: item.Snapshot, ReportsCount: item.ReportsCount, CreatedAt: item.CreatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": page.Total, "page": page.Page, "pageSize": page.PageSize})
}

func (h *ModerationHandler) TakeQueue(c *gin.Context) {
	var uri moderationCaseURI
	if err := c.ShouldBindUri(&uri); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	actor, err := ctxhelper.GetUserID(c)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	item, err := h.useCase.Queue.Take(c.Request.Context(), uri.ID, uint(actor))
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapModerationCase(item))
}

func (h *ModerationHandler) Candidates(c *gin.Context) {
	var query struct {
		Page   int    `form:"page" binding:"omitempty,min=1,max=100000"`
		Search string `form:"search" binding:"omitempty,max=100"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	if query.Page == 0 {
		query.Page = 1
	}
	page, err := h.useCase.Candidates.Handle(c.Request.Context(), query.Search, query.Page)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ModerationHandler) review(status string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var uri moderationCaseURI
		if err := c.ShouldBindUri(&uri); err != nil {
			validation.AbortWithBindingError(c, err)
			return
		}
		var req struct {
			Verdict string `json:"verdict"`
		}
		if status != "pending" {
			if err := c.ShouldBindJSON(&req); err != nil && !(status == "confirmed" && errors.Is(err, io.EOF)) {
				validation.AbortWithBindingError(c, err)
				return
			}
		}
		actor, err := ctxhelper.GetUserID(c)
		if err != nil {
			middleware.HandleError(c, err, h.logger)
			return
		}
		item, err := h.useCase.Review.Handle(c.Request.Context(), uri.ID, uint(actor), status, req.Verdict)
		if err != nil {
			middleware.HandleError(c, err, h.logger)
			return
		}
		c.JSON(http.StatusOK, mapModerationCase(item))
	}
}

type moderationCaseURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

type listModerationCasesQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"pageSize" binding:"omitempty,min=1,max=200"`
	// oneof перечисляет значения явно: неизвестное отвергается здесь,
	// не доходя до moderation-service.
	Status     string `form:"status" binding:"omitempty,oneof=new pending rejected confirmed"`
	EntityType string `form:"entityType" binding:"omitempty,oneof=mark comment"`
}

func (h *ModerationHandler) List(c *gin.Context) {
	var query listModerationCasesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), moderation.ListParams{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Status:     query.Status,
		EntityType: query.EntityType,
	})
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, ModerationCasesPageResponse{
		Items:    mapModerationCases(page.Items),
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
	})
}

func (h *ModerationHandler) Get(c *gin.Context) {
	var uri moderationCaseURI
	if err := c.ShouldBindUri(&uri); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapModerationCase(item))
}

type assignModerationCaseRequest struct {
	ModeratorID uint `json:"moderatorId" binding:"required,min=1"`
}

// Assign назначает тикет модератору. Роль исполнителя проверяет
// moderation-service по auth-сервису: модератор или выше.
func (h *ModerationHandler) Assign(c *gin.Context) {
	var uri moderationCaseURI
	if err := c.ShouldBindUri(&uri); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	var req assignModerationCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}

	// Назначающего берём из токена, а не из тела: иначе панель могла бы
	// назвать кого угодно.
	assignedBy, err := ctxhelper.GetUserID(c)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}

	item, err := h.useCase.Assign.Handle(c.Request.Context(), uri.ID, req.ModeratorID, uint(assignedBy))
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapModerationCase(item))
}
