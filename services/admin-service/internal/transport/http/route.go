package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"

	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/http/handlers"
)

func RegisterRoutes(g *gin.Engine, di *app.Container) {
	api := g.Group("/api/v2/admin", pnlauth.NotBanned(), pnlauth.WithPermissions())

	handlers.NewMeHandler(api, handlers.MeHandlerDeps{
		Logger:  di.Logger,
		UseCase: di.Me,
	})

	handlers.NewPermissionHandler(api)

	handlers.NewUserHandler(api, handlers.UserHandlerDeps{
		Logger:  di.Logger,
		UseCase: di.UserCases,
	})

	// Пустой адрес mark-service выключает раздел целиком: лучше 404
	// на неизвестный путь, чем паника на nil в хендлере.
	if di.CategoryCases != nil {
		handlers.NewCategoryHandler(api, handlers.CategoryHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.CategoryCases,
		})
	}

	if di.MarkCases != nil {
		handlers.NewMarkHandler(api, handlers.MarkHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.MarkCases,
		})
	}

	// Комментарии живут под меткой: отдельного раздела у них нет.
	if di.CommentCases != nil {
		handlers.NewCommentHandler(api, handlers.CommentHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.CommentCases,
		})
	}

	if di.ModerationCases != nil {
		handlers.NewModerationHandler(api, handlers.ModerationHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.ModerationCases,
		})
	}

	if di.AttractionCases != nil {
		handlers.NewAttractionHandler(api, handlers.AttractionHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.AttractionCases,
		})
	}

	if di.PushCases != nil {
		handlers.NewPushHandler(api, handlers.PushHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.PushCases,
		})
	}

	// Посты: без базы rtm_admin раздела нет.
	if di.PostCases != nil {
		handlers.NewPostHandler(api, handlers.PostHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.PostCases,
		})
	}

	// Интеграции: без базы или ключа шифрования раздела нет.
	if di.IntegrationCases != nil {
		handlers.NewIntegrationHandler(api, handlers.IntegrationHandlerDeps{
			Logger:  di.Logger,
			UseCase: di.IntegrationCases,
		})
	}

	// Без обоих адресов раздела нет: 404 честнее, чем 503 на каждый запрос.
	if m := di.Monitoring; m.PrometheusURL != "" || m.LokiURL != "" {
		handlers.NewMonitoringHandler(api, handlers.MonitoringHandlerDeps{
			Logger:        di.Logger,
			PrometheusURL: m.PrometheusURL,
			LokiURL:       m.LokiURL,
			Timeout:       m.Timeout,
		})
	}

	g.GET("/admin/health", func(c *gin.Context) {
		if !di.Auth.Healthy() {
			c.JSON(nethttp.StatusServiceUnavailable, gin.H{"status": "unhealthy", "service": "admin-service"})
			return
		}
		c.JSON(nethttp.StatusOK, gin.H{"status": "healthy", "service": "admin-service"})
	})
}
