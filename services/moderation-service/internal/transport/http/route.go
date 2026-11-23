package http

import (
	"github.com/gin-gonic/gin"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/transport/http/handlers"
)

func RegisterRoutes(router *gin.Engine, container *app.Container) {
	api := router.Group("/api/v2/moderation", auth.NotBanned())
	handlers.NewQueueHandler(api, container.QueueSrv, container.Logger)
	handlers.NewCasesHandler(api, handlers.CasesHandlerDeps{
		Service: container.CaseSrv,
		Logger:  container.Logger,
	})

	router.GET("/moderation/health", http.HealthHandler("moderation-service", container.DB))
}
