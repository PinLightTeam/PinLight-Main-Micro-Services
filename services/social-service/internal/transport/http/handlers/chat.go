package handlers

import (
	"net/http"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	pnlmiddleware "github.com/PinLightTeam/pnl-pkg/transport/http/utils"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/app/use_cases/chat"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/http/dto"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	useCase *chat.Application

	logger *zap.Logger
}

type ChatHandlerDeps struct {
	UseCase *chat.Application

	Logger *zap.Logger
}

func InitChatHandler(g *gin.RouterGroup, deps ChatHandlerDeps) {
	h := &Handler{
		useCase: deps.UseCase,
		logger:  deps.Logger,
	}

	chatGroup := g.Group("/chats")
	{
		chatGroup.GET("", pnlauth.AuthRequired(), h.GetUserChats)
		chatGroup.POST("/direct", pnlauth.AuthRequired(), h.GetDirectChat)
		chatGroup.POST("/group", pnlauth.AuthRequired(), h.CreateGroupChat)
		chatGroup.POST("/:chatID/messages", pnlauth.AuthRequired(), h.SendMessage)
		chatGroup.GET("/:chatID/history", pnlauth.AuthRequired(), h.GetChatHistory)
		chatGroup.POST("/:chatID/read", pnlauth.AuthRequired(), h.MarkChatRead)
		chatGroup.POST("/:chatID/leave", pnlauth.AuthRequired(), h.LeaveChat)
		chatGroup.DELETE("/:chatID", pnlauth.AuthRequired(), h.DeleteChat)
	}
}

type directChatRequest struct {
	PeerID uint `json:"peerId"`
}

func (h *Handler) GetDirectChat(c *gin.Context) {
	var req directChatRequest
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	if err = c.ShouldBind(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	result, err := h.useCase.Direct.Handle(c.Request.Context(), chat.CreateDirectCommand{
		UserID: uint(userID),
		PeerID: req.PeerID,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, dto.NewDirectChatResponse(result))

}

type groupChatRequest struct {
	PeersIds []uint  `json:"peersIds"`
	Title    *string `json:"title"`
}

func (h *Handler) CreateGroupChat(c *gin.Context) {
	var req groupChatRequest
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	if err = c.ShouldBind(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	result, err := h.useCase.Group.Handle(c.Request.Context(), chat.GroupChatCreateCommand{
		InitiatorID: uint(userID),
		PeersIds:    req.PeersIds,
		Title:       req.Title,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewGroupChatResponse(result))
}

type MessageRequest struct {
	Content string `json:"content"`
	// ClientMessageID — UUID, сгенерированный клиентом для идемпотентной отправки.
	// Повтор с тем же значением не создаёт дубль, а возвращает исходное сообщение.
	ClientMessageID string `json:"clientMessageId"`
}

func (h *Handler) SendMessage(c *gin.Context) {
	var req MessageRequest
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	chatID, err := pnlmiddleware.ParsePathParams(c, "chatID")
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	if err = c.ShouldBind(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	res, err := h.useCase.SendMessage.Handle(c.Request.Context(), chat.MessageCreateCommand{
		Content:         req.Content,
		ChatID:          chatID,
		SenderID:        uint(userID),
		ClientMessageID: req.ClientMessageID,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewMessageResponse(res))

}

type GetMessageRequest struct {
	LastMessageID *uint `form:"lastMessageId"`
}

func (h *Handler) GetChatHistory(c *gin.Context) {
	var req GetMessageRequest
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	chatID, err := pnlmiddleware.ParsePathParams(c, "chatID")
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	if err = c.ShouldBindQuery(&req); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	res, err := h.useCase.History.Handle(c.Request.Context(), chat.GetMessageCommand{
		ChatID:        chatID,
		UserID:        uint(userID),
		LastMessageID: req.LastMessageID,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewMessageHistoryResponse(res))
}

func (h *Handler) GetUserChats(c *gin.Context) {
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	res, err := h.useCase.ListChats.Handle(c.Request.Context(), chat.ListUserChatsCommand{
		UserID: uint(userID),
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, dto.NewChatListResponse(res))
}

// MarkChatRead отмечает чат прочитанным до последнего сообщения для текущего
// пользователя. Тело не требуется — сервер двигает курсор на последнее сообщение чата.
func (h *Handler) MarkChatRead(c *gin.Context) {
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	chatID, err := pnlmiddleware.ParsePathParams(c, "chatID")
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	if err = h.useCase.MarkRead.Handle(c.Request.Context(), chat.MarkReadCommand{
		ChatID: chatID,
		UserID: uint(userID),
	}); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}

// LeaveChat выводит текущего пользователя из группового чата. Из direct-чата выйти
// нельзя (409). После выхода сокеты пользователя покидают комнату чата.
func (h *Handler) LeaveChat(c *gin.Context) {
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	chatID, err := pnlmiddleware.ParsePathParams(c, "chatID")
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	if err = h.useCase.Leave.Handle(c.Request.Context(), chat.LeaveCommand{
		ChatID: chatID,
		UserID: uint(userID),
	}); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}

// DeleteChat удаляет чат. Query-параметр forEveryone=true удаляет direct-чат у
// обоих собеседников; без него — только у себя. Группу удаляет владелец, и
// всегда у всех.
func (h *Handler) DeleteChat(c *gin.Context) {
	userID, err := pnlhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	chatID, err := pnlmiddleware.ParsePathParams(c, "chatID")
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	var query struct {
		ForEveryone bool `form:"forEveryone"`
	}
	if err = c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	if err = h.useCase.Delete.Handle(c.Request.Context(), chat.DeleteCommand{
		ChatID:      chatID,
		UserID:      uint(userID),
		ForEveryone: query.ForEveryone,
	}); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}
