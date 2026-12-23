package handlers

import (
	"net/http"
	"strconv"

	pnlerrors "github.com/PinLightTeam/pnl-pkg/errors"
	pnlerrorhandler "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlmiddleware "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlrequest "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/app/use_cases/comment_interaction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/transport/http/dto"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type reactionHandler struct {
	useCases *comment_interaction.Application
	logger   *zap.Logger
}

type ReactionDeps struct {
	UseCases *comment_interaction.Application
	Logger   *zap.Logger
}

func InitReactionHandler(g *gin.RouterGroup, deps ReactionDeps) {
	h := &reactionHandler{useCases: deps.UseCases, logger: deps.Logger}
	r := g.Group("")
	{
		r.POST("/:id/comments/reaction", pnlmiddleware.AuthRequired(), h.Like)

		r.DELETE("/:id/comments/reaction", pnlmiddleware.AuthRequired(), h.Unlike)
	}
}

func (h *reactionHandler) Like(c *gin.Context) {
	commentID, err := h.parseIDParam(c, "id")
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	userID, err := pnlrequest.GetUserID(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	res, err := h.useCases.LikeComment.Handle(c.Request.Context(), comment_interaction.ReactionCommand{
		CommentID: commentID,
		UserID:    uint(userID),
	})
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewReactionResponse(res))
}

func (h *reactionHandler) Unlike(c *gin.Context) {
	commentID, err := h.parseIDParam(c, "id")
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	userID, err := pnlrequest.GetUserID(c)
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}

	res, err := h.useCases.UnlikeComment.Handle(c.Request.Context(), comment_interaction.ReactionCommand{
		CommentID: commentID,
		UserID:    uint(userID),
	})
	if err != nil {
		pnlerrorhandler.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewReactionResponse(res))
}

func (h *reactionHandler) parseIDParam(c *gin.Context, param string) (uint, error) {
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil {
		return 0, pnlerrors.NewFieldValidationError("id", "id must be a number", "value_error", c.Param(param))
	}
	return uint(id), nil
}
