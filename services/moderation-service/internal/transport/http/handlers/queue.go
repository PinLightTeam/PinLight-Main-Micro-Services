package handlers

import (
	"context"
	"net/http"

	ctxhelper "github.com/RealTimeMap/RealTimeMap-backend/pkg/helpers/context"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http/middleware"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/validation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type QueueService interface {
	Report(context.Context, cases.ReportInput) error
	ListReportReasons(context.Context) ([]cases.ReportReason, error)
	ListReports(context.Context, uint, pagination.Params) (pagination.Response[cases.ReportSubmission], error)
	ListQueue(context.Context, cases.GetCasesParams) (pagination.Response[cases.QueueItem], error)
	Take(context.Context, uint, uint) (*cases.Model, error)
}

type QueueHandler struct {
	service QueueService
	logger  *zap.Logger
}

func NewQueueHandler(group *gin.RouterGroup, service QueueService, logger *zap.Logger) {
	h := &QueueHandler{service: service, logger: logger}
	group.POST("/reports", auth.AuthOptional(), h.Report)
	group.GET("/report-reasons", h.ListReasons)
	group.GET("/queue", auth.RequireModerator(), h.List)
	group.GET("/queue/:id/reports", auth.RequireModerator(), h.ListReports)
	group.POST("/queue/:id/take", auth.RequireModerator(), h.Take)
}

func (h *QueueHandler) Report(c *gin.Context) {
	var request struct {
		EntityType  string `json:"entityType" binding:"required,oneof=mark comment"`
		EntityID    uint   `json:"entityId" binding:"required,min=1,max=4294967295"`
		ReasonID    uint   `json:"reasonId" binding:"required,min=1"`
		Description string `json:"description" binding:"omitempty,max=2000"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	var reporterID *uint
	if userID, err := ctxhelper.GetUserID(c); err == nil && userID > 0 {
		id := uint(userID)
		reporterID = &id
	}
	if err := h.service.Report(c.Request.Context(), cases.ReportInput{
		EntityType: request.EntityType, EntityID: request.EntityID, ReasonID: request.ReasonID,
		Description: request.Description, ClientIP: c.ClientIP(), ReporterID: reporterID,
	}); err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"accepted": true})
}

func (h *QueueHandler) ListReasons(c *gin.Context) {
	reasons, err := h.service.ListReportReasons(c.Request.Context())
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, reasons)
}

func (h *QueueHandler) ListReports(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	var params pagination.Params
	if err := c.ShouldBindQuery(&params); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	page, err := h.service.ListReports(c.Request.Context(), id, params)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *QueueHandler) List(c *gin.Context) {
	var request struct {
		pagination.Params
		EntityType *string `form:"entityType" binding:"omitempty,oneof=mark comment"`
	}
	if err := c.ShouldBindQuery(&request); err != nil {
		validation.AbortWithBindingError(c, err)
		return
	}
	response, err := h.service.ListQueue(c.Request.Context(), cases.GetCasesParams{Pagination: request.Params, EntityType: request.EntityType})
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *QueueHandler) Take(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	userID, err := ctxhelper.GetUserID(c)
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	item, err := h.service.Take(c.Request.Context(), id, uint(userID))
	if err != nil {
		middleware.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, item)
}
