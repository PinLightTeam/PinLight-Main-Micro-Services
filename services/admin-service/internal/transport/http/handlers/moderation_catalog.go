package handlers

import (
	"net/http"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	"github.com/gin-gonic/gin"
)

type moderationCatalogURI struct {
	ID uint `uri:"id" binding:"required,min=1,max=4294967295"`
}

func (h *ModerationHandler) GetReportReason(c *gin.Context) {
	var uri moderationCatalogURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Queue.GetReportReason(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, item)
}
func (h *ModerationHandler) UpdateReportReason(c *gin.Context) {
	var uri moderationCatalogURI
	var req struct {
		Title string `json:"title" binding:"required,max=120"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Queue.UpdateReportReason(c.Request.Context(), uri.ID, req.Title)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, item)
}
func (h *ModerationHandler) DeleteReportReason(c *gin.Context) {
	var uri moderationCatalogURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := h.useCase.Queue.DeleteReportReason(c.Request.Context(), uri.ID); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *ModerationHandler) GetVerdictTemplate(c *gin.Context) {
	var uri moderationCatalogURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Queue.GetTemplate(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, item)
}
func (h *ModerationHandler) UpdateVerdictTemplate(c *gin.Context) {
	var uri moderationCatalogURI
	var req struct {
		Title string `json:"title" binding:"required,max=120"`
		Text  string `json:"text" binding:"required,max=2000"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	item, err := h.useCase.Queue.UpdateTemplate(c.Request.Context(), uri.ID, req.Title, req.Text)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, item)
}
func (h *ModerationHandler) DeleteVerdictTemplate(c *gin.Context) {
	var uri moderationCatalogURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := h.useCase.Queue.DeleteTemplate(c.Request.Context(), uri.ID); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}
