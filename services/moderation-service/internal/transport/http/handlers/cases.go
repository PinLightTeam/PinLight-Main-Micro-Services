package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"

	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type CasesService interface {
	GetCases(ctx context.Context, params cases.GetCasesParams) (pnlpagination.Response[cases.Model], error)
	GetCase(ctx context.Context, id uint) (*cases.Model, error)
	ReviewCase(ctx context.Context, id uint, status cases.Status, moderatorID uint, verdict string) (*cases.Model, error)
}

type CasesHandlerDeps struct {
	Service CasesService
	Logger  *zap.Logger
}

type CasesHandler struct {
	service CasesService
	logger  *zap.Logger
}

func NewCasesHandler(group *gin.RouterGroup, deps CasesHandlerDeps) {
	handler := &CasesHandler{service: deps.Service, logger: deps.Logger}
	routes := group.Group("/cases", pnlauth.RequireModerator())
	routes.GET("", handler.List)
	routes.GET("/:id", handler.Get)
	routes.PATCH("/:id/status", handler.Review)
	routes.POST("/:id/take", handler.decide(cases.Pending))
	routes.POST("/:id/confirm", handler.decide(cases.Confirmed))
	routes.POST("/:id/reject", handler.decide(cases.Rejected))
}

type listCasesRequest struct {
	pnlpagination.Params
	Status     *string `form:"status"`
	EntityType *string `form:"entityType"`
}

func (h *CasesHandler) List(c *gin.Context) {
	var request listCasesRequest
	if err := c.ShouldBindQuery(&request); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}

	var status *cases.Status
	if request.Status != nil {
		parsed := cases.Status(*request.Status)
		if !parsed.IsValid() {
			pnlhttperror.HandleError(c, cases.ErrCaseStatusUnavailable(*request.Status), h.logger)
			return
		}
		status = &parsed
	}

	response, err := h.service.GetCases(c.Request.Context(), cases.GetCasesParams{
		Pagination: request.Params,
		Status:     status,
		EntityType: request.EntityType,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *CasesHandler) Get(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	record, err := h.service.GetCase(c.Request.Context(), id)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, record)
}

type reviewCaseRequest struct {
	Status  cases.Status `json:"status" binding:"required"`
	Verdict string       `json:"verdict"`
}

func (h *CasesHandler) Review(c *gin.Context) {
	var request reviewCaseRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	h.review(c, request.Status, request.Verdict)
}

// decide — обработчик действия над тикетом с заранее известным статусом.
func (h *CasesHandler) decide(status cases.Status) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request struct {
			Verdict string `json:"verdict"`
		}
		if status != cases.Pending {
			if err := c.ShouldBindJSON(&request); err != nil && !(status == cases.Confirmed && errors.Is(err, io.EOF)) {
				pnlapperror.AbortWithBindingError(c, err)
				return
			}
		}
		h.review(c, status, request.Verdict)
	}
}

func (h *CasesHandler) review(c *gin.Context, status cases.Status, verdict string) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	moderatorID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, pnlapperror.NewForbiddenError("moderator identity is unavailable"), h.logger)
		return
	}
	record, err := h.service.ReviewCase(c.Request.Context(), id, status, uint(moderatorID), verdict)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, record)
}

func parseID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, pnlapperror.NewFieldValidationError("id", "must be a positive integer", "value_error", raw)
	}
	return uint(id), nil
}
