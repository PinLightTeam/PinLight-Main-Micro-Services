package http

import (
	"github.com/gin-gonic/gin"

	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http/handlers"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/transport/http/handlers"
)

func RegisterRoutes(g *gin.Engine, container *app.Container) {
	api := g.Group("/api/v2", pnlauth.NotBanned())

	handlers.InitTokenHandler(api, handlers.TokenDeps{
		Service: container.TokenService,
		Logger:  container.Logger,
	})

	health := pnlhttp.HealthHandler("notification-service", container.DB)
	g.GET("/notification/health", health)
}
