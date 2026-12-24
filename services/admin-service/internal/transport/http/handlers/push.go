package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	pushcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/push"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/push"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

type PushHandlerDeps struct {
	UseCase *pushcases.Application

	Logger *zap.Logger
}

type PushHandler struct {
	useCase *pushcases.Application

	logger *zap.Logger
}

// NewPushHandler регистрирует ручные push-уведомления.
//
// Одному пользователю — синхронно, с итогом по устройствам. Всем — 202:
// рассылка идёт в фоне, и ответ приходит до доставки.
func NewPushHandler(g *gin.RouterGroup, deps PushHandlerDeps) {
	h := &PushHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/notifications", pnlauth.RequirePermission(permission.NotificationSend))
	{
		r.POST("/users/:id", h.SendToUser)
		r.POST("/broadcast", h.Broadcast)
	}
}

type pushUserURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

// Лимиты совпадают с notification-service: здесь они дают 422 с полями
// до похода по сети.
type pushRequest struct {
	Title string            `json:"title" binding:"required,max=120"`
	Body  string            `json:"body" binding:"required,max=1000"`
	Data  map[string]string `json:"data" binding:"omitempty,max=10,dive,keys,min=1,max=64,endkeys,max=512"`
}

func (r pushRequest) toDomain() push.Push {
	return push.Push{Title: r.Title, Body: r.Body, Data: r.Data}
}

type PushResultResponse struct {
	Devices int `json:"devices"`
	Sent    int `json:"sent"`
	Failed  int `json:"failed"`
	// skipped — уведомления на устройстве выключены целиком.
	Skipped int `json:"skipped"`
}

type BroadcastResponse struct {
	// devices — устройств с включёнными уведомлениями на момент запуска.
	Devices int `json:"devices"`
}

func (h *PushHandler) SendToUser(c *gin.Context) {
	var uri pushUserURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var req pushRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	// Отправителя берём из токена: в журнале должно быть видно, кто писал.
	senderID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	res, err := h.useCase.SendToUser.Handle(c.Request.Context(), uint(senderID), uri.ID, req.toDomain())
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, PushResultResponse{
		Devices: res.Devices,
		Sent:    res.Sent,
		Failed:  res.Failed,
		Skipped: res.Skipped,
	})
}

func (h *PushHandler) Broadcast(c *gin.Context) {
	var req pushRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	senderID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	devices, err := h.useCase.Broadcast.Handle(c.Request.Context(), uint(senderID), req.toDomain())
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusAccepted, BroadcastResponse{Devices: devices})
}
