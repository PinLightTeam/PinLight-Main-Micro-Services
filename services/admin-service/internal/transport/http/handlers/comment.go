package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	commentcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/comment"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/comment"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

// entityMark — тип сущности комментария для меток.
//
// Строка, а не константа домена comment-service: туда попадает то, что
// прислал клиент приложения, и в базе это "mark". Доменная константа
// EntityMark там объявлена как "mark_action" и ни с чем не сходится —
// подставив её, панель получила бы пустой список.
const entityMark = "mark"

type CommentHandlerDeps struct {
	UseCase *commentcases.Application

	Logger *zap.Logger
}

type CommentHandler struct {
	useCase *commentcases.Application

	logger *zap.Logger
}

// NewCommentHandler регистрирует комментарии под меткой.
//
// Путь вложен в метку, а не вынесен в /comments: комментарий сам по себе
// панель не интересует — его смотрят, когда разбирают конкретную метку.
//
// Снятие — DELETE, возврат — отдельный POST: DELETE уже значит «убрать»,
// и восстановление ему не парно.
func NewCommentHandler(g *gin.RouterGroup, deps CommentHandlerDeps) {
	h := &CommentHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/marks/:id/comments")
	{
		r.GET("", pnlauth.RequirePermission(permission.CommentRead), h.List)
		r.DELETE("/:commentId", pnlauth.RequirePermission(permission.CommentModerate), h.Remove)
		r.POST("/:commentId/restore", pnlauth.RequirePermission(permission.CommentModerate), h.Restore)
	}
}

type commentsURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

type commentURI struct {
	ID        uint `uri:"id" binding:"required,min=1"`
	CommentID uint `uri:"commentId" binding:"required,min=1"`
}

type listCommentsQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"pageSize" binding:"omitempty,min=1,max=200"`
	// oneof перечисляет статусы явно: неизвестное значение отвергается
	// здесь, не доходя до comment-service.
	Status string `form:"status" binding:"omitempty,oneof=active deleted removed_by_moderator"`
	// Только снятые модератором. Сильнее status.
	OnlyRemoved bool `form:"onlyRemoved"`
}

func (h *CommentHandler) List(c *gin.Context) {
	var uri commentsURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var query listCommentsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), comment.ListParams{
		Page:        query.Page,
		PageSize:    query.PageSize,
		Entity:      entityMark,
		EntityID:    uri.ID,
		Status:      query.Status,
		OnlyRemoved: query.OnlyRemoved,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	// Страница берётся из ответа comment-service, а не из запроса: там
	// значения приведены к допустимым границам, и панель должна видеть
	// те же, по которым реально сделана выборка.
	c.JSON(http.StatusOK, CommentsPageResponse{
		Items:            mapComments(page.Items),
		Total:            page.Total,
		Page:             page.Page,
		PageSize:         page.PageSize,
		TotalForEntity:   page.TotalForEntity,
		RemovedForEntity: page.RemovedForEntity,
	})
}

// Remove снимает комментарий. Отдаёт его в новом состоянии: панель
// перерисовывает строку по ответу, а строка остаётся на месте —
// снятый комментарий из ленты не исчезает, иначе непонятно, на что
// отвечали соседи.
func (h *CommentHandler) Remove(c *gin.Context) {
	var uri commentURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	// Модератора берём из токена, а не из тела: иначе панель могла бы
	// назвать кого угодно, и спросить за решение было бы не с кого.
	//
	// Ошибку не глотаем: без имени снявшего запись о модерации теряет
	// смысл — именно ради неё эта операция и отделена от авторского
	// удаления.
	moderatorID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	item, err := h.useCase.Remove.Handle(c.Request.Context(), uri.CommentID, uint(moderatorID))
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapComment(item))
}

// Restore возвращает ошибочно снятый комментарий.
func (h *CommentHandler) Restore(c *gin.Context) {
	var uri commentURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Restore.Handle(c.Request.Context(), uri.CommentID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapComment(item))
}
