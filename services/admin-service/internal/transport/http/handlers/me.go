package handlers

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/me"
)

type MeHandlerDeps struct {
	UseCase *me.Handler

	Logger *zap.Logger
}

type MeHandler struct {
	useCase *me.Handler

	logger *zap.Logger
}

// NewMeHandler регистрирует текущего пользователя панели.
//
// Без отдельного права: панель должна знать, кто вошёл и что ему можно,
// чтобы построить меню, — даже когда прав нет совсем.
func NewMeHandler(g *gin.RouterGroup, deps MeHandlerDeps) {
	h := &MeHandler{useCase: deps.UseCase, logger: deps.Logger}
	g.GET("/me", h.Get)
}

type MeResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Tag      string `json:"tag,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	IsAdmin  bool   `json:"isAdmin"`
	// profileLoaded — false, если social недоступен: имя взято из токена.
	ProfileLoaded bool     `json:"profileLoaded"`
	Roles         []string `json:"roles"`
	// permissions — итоговые коды; "*" означает все права.
	Permissions []string `json:"permissions"`
}

func (h *MeHandler) Get(c *gin.Context) {
	userID, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	// Группа admin не ставит AuthRequired, поэтому имя читаем из заголовка
	// gateway напрямую. Пустое — шапка покажет ID.
	username := c.GetHeader("X-User-Name")

	perms := pnlauth.GetPermissions(c)
	codes := make([]string, 0, len(perms))
	for code := range perms {
		codes = append(codes, code)
	}
	slices.Sort(codes)

	roles := pnlauth.GetRoles(c)
	if roles == nil {
		roles = []string{}
	}

	res := h.useCase.Handle(c.Request.Context(), me.Query{
		UserID:      uint(userID),
		Username:    username,
		Roles:       roles,
		Permissions: codes,
	})

	c.JSON(http.StatusOK, MeResponse{
		ID:            res.UserID,
		Username:      res.Profile.Username,
		Tag:           res.Profile.Tag,
		Avatar:        res.Profile.Avatar,
		IsAdmin:       res.Profile.IsAdmin,
		ProfileLoaded: res.ProfileLoaded,
		Roles:         res.Roles,
		Permissions:   res.Permissions,
	})
}
