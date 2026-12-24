package http

import (
	"github.com/gin-gonic/gin"

	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http/handlers"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/transport/http/handlers"
)

func RegisterRoutes(router *gin.Engine, container *app.Container) {
	api := router.Group("/api/v2/moderation", pnlauth.NotBanned())
	handlers.NewQueueHandler(api, container.QueueSrv, container.Logger)
	handlers.NewCasesHandler(api, handlers.CasesHandlerDeps{
		Service: container.CaseSrv,
		Logger:  container.Logger,
	})

	router.GET("/moderation/health", pnlhttp.HealthHandler("moderation-service", container.DB))
}
