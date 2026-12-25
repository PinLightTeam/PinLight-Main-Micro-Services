package handlers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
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
		r.GET("", pnlauth.RequirePermission(permission.ModerationRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.ModerationRead), h.Get)
		r.POST("/:id/assign", pnlauth.RequirePermission(permission.ModerationAssign), h.Assign)
		r.POST("/:id/take", pnlauth.RequirePermission(permission.ModerationTake), h.review("pending"))
		r.POST("/:id/confirm", pnlauth.RequirePermission(permission.ModerationReview), h.review("confirmed"))
		r.POST("/:id/reject", pnlauth.RequirePermission(permission.ModerationReview), h.review("rejected"))
	}
	g.GET("/moderation/queue", pnlauth.RequirePermission(permission.ModerationRead), h.ListQueue)
	g.POST("/moderation/queue/:id/take", pnlauth.RequirePermission(permission.ModerationTake), h.TakeQueue)
	g.GET("/moderation/queue/:id/reports", pnlauth.RequirePermission(permission.ModerationRead), h.reports(false))
	g.GET("/moderation/cases/:id/reports", pnlauth.RequirePermission(permission.ModerationRead), h.reports(true))
	g.GET("/moderation/report-reasons", pnlauth.RequirePermission(permission.ModerationRead), h.ListReportReasons)
	g.POST("/moderation/report-reasons", pnlauth.RequirePermission(permission.ModerationReview), h.CreateReportReason)
	g.GET("/moderation/verdict-templates", pnlauth.RequirePermission(permission.ModerationRead), h.ListVerdictTemplates)
	g.POST("/moderation/verdict-templates", pnlauth.RequirePermission(permission.ModerationReview), h.CreateVerdictTemplate)
	g.GET("/moderation/report-reasons/:id", pnlauth.RequirePermission(permission.ModerationRead), h.GetReportReason)
	g.PATCH("/moderation/report-reasons/:id", pnlauth.RequirePermission(permission.ModerationReview), h.UpdateReportReason)
	g.DELETE("/moderation/report-reasons/:id", pnlauth.RequirePermission(permission.ModerationReview), h.DeleteReportReason)
	g.GET("/moderation/verdict-templates/:id", pnlauth.RequirePermission(permission.ModerationRead), h.GetVerdictTemplate)
	g.PATCH("/moderation/verdict-templates/:id", pnlauth.RequirePermission(permission.ModerationReview), h.UpdateVerdictTemplate)
	g.DELETE("/moderation/verdict-templates/:id", pnlauth.RequirePermission(permission.ModerationReview), h.DeleteVerdictTemplate)
	g.GET("/moderation/candidates", pnlauth.RequirePermission(permission.ModerationAssign), h.Candidates)
}

func (h *ModerationHandler) ListReportReasons(c *gin.Context) {
	items, err := h.useCase.Queue.ReportReasons(c.Request.Context())
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ModerationHandler) CreateReportReason(c *gin.Context) {
	var req struct {
		Title string `json:"title" binding:"required,max=120"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Queue.CreateReportReason(c.Request.Context(), req.Title)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, item)
}

type moderationPageQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1,max=100000"`
	PageSize int `form:"pageSize" binding:"omitempty,min=1,max=100"`
}

func (h *ModerationHandler) reports(forCase bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var uri struct {
			ID uint `uri:"id" binding:"required,min=1,max=4294967295"`
		}
		var query moderationPageQuery
		if err := c.ShouldBindUri(&uri); err != nil {
			pnlvalidation.AbortWithBindingError(c, err)
			return
		}
		if err := c.ShouldBindQuery(&query); err != nil {
			pnlvalidation.AbortWithBindingError(c, err)
			return
		}
		var queueID, caseID uint
		if forCase {
			caseID = uri.ID
		} else {
			queueID = uri.ID
		}
		page, err := h.useCase.Queue.Reports(c.Request.Context(), queueID, caseID, query.Page, query.PageSize)
		if err != nil {
			pnlhttperror.HandleError(c, err, h.logger)
			return
		}
		c.JSON(http.StatusOK, page)
	}
}

func (h *ModerationHandler) ListVerdictTemplates(c *gin.Context) {
	var query moderationPageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	page, err := h.useCase.Queue.Templates(c.Request.Context(), query.Page, query.PageSize)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ModerationHandler) CreateVerdictTemplate(c *gin.Context) {
	var req struct {
		Title string `json:"title" binding:"required,max=120"`
		Text  string `json:"text" binding:"required,max=2000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	actor, err := pnlctxhelper.GetUserID(c)
	if err != nil || actor <= 0 {
		if err == nil {
			c.AbortWithStatus(http.StatusUnauthorized)
		} else {
			pnlhttperror.HandleError(c, err, h.logger)
		}
		return
	}
	item, err := h.useCase.Queue.CreateTemplate(c.Request.Context(), req.Title, req.Text, uint(actor))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *ModerationHandler) ListQueue(c *gin.Context) {
	var query struct {
		Page       int    `form:"page" binding:"omitempty,min=1"`
		PageSize   int    `form:"pageSize" binding:"omitempty,min=1,max=200"`
		EntityType string `form:"entityType" binding:"omitempty,oneof=mark comment"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	page, err := h.useCase.Queue.List(c.Request.Context(), moderation.ListParams{Page: query.Page, PageSize: query.PageSize, EntityType: query.EntityType})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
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
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	actor, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	item, err := h.useCase.Queue.Take(c.Request.Context(), uri.ID, uint(actor))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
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
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if query.Page == 0 {
		query.Page = 1
	}
	page, err := h.useCase.Candidates.Handle(c.Request.Context(), query.Search, query.Page)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *ModerationHandler) review(status string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var uri moderationCaseURI
		if err := c.ShouldBindUri(&uri); err != nil {
			pnlvalidation.AbortWithBindingError(c, err)
			return
		}
		var req struct {
			Verdict string `json:"verdict"`
		}
		if status != "pending" {
			if err := c.ShouldBindJSON(&req); err != nil && !(status == "confirmed" && errors.Is(err, io.EOF)) {
				pnlvalidation.AbortWithBindingError(c, err)
				return
			}
		}
		actor, err := pnlctxhelper.GetUserID(c)
		if err != nil {
			pnlhttperror.HandleError(c, err, h.logger)
			return
		}
		item, err := h.useCase.Review.Handle(c.Request.Context(), uri.ID, uint(actor), status, req.Verdict)
		if err != nil {
			pnlhttperror.HandleError(c, err, h.logger)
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
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), moderation.ListParams{
		Page:       query.Page,
		PageSize:   query.PageSize,
		Status:     query.Status,
		EntityType: query.EntityType,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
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
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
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
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var req assignModerationCaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	// Назначающего берём из токена, а не из тела: иначе панель могла бы
	// назвать кого угодно.
	assignedBy, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	item, err := h.useCase.Assign.Handle(c.Request.Context(), uri.ID, req.ModeratorID, uint(assignedBy))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapModerationCase(item))
}
