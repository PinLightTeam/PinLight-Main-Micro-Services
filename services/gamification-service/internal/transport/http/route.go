package http

import (
	pnlhealth "github.com/PinLightTeam/pnl-pkg/transport/http/handlers"
	pnlmiddleware "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/gin-gonic/gin"

	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/transport/http/handlers"
)

func RegisterRoutes(g *gin.Engine, container *app.Container) {
	api := g.Group("/api/v2", pnlmiddleware.NotBanned())

	handlers.RegisterLevelHandler(api, handlers.LevelDeps{
		Service: container.LevelService,
		Cache:   container.CacheStrategy,
		Logger:  container.Logger,
	})
	handlers.InitAchievementHandler(api, handlers.AchievementDeps{
		Service: container.AchievementService,
		Logger:  container.Logger,
	})

	health := pnlhealth.HealthHandler("gamification-service", container.DB)
	g.GET("/gamification/health", health)
}
