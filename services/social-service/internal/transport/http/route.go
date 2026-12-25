package http

import (
	"github.com/gin-gonic/gin"

	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http/handlers"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/http/handlers"
)

func RegisterRoutes(g *gin.Engine, container *app.Container) {
	api := g.Group("/api/v2")

	profile := api.Group("/profile", pnlauth.NotBanned())

	// Основные роуты под профиль
	handlers.RegisterProfileHandler(profile, handlers.ProfileDeps{
		Service:             container.ProfileService,
		SubscriptionService: container.SubscriptionService,
		Logger:              container.Logger,
	})
	// Вспомогательные роуты для статистики профиля
	handlers.RegisterStatHandler(profile, handlers.StatDeps{
		ProfileRepo: container.ProfileRepo,
		Logger:      container.Logger,
		Redis:       container.Redis,
		Service:     container.ProfileStatService,
	})

	handlers.RegisterBlockedUserHandler(api, handlers.BlockedDeps{
		Service: container.BlockedUserService,
		Logger:  container.Logger,
	})

	handlers.RegisterFriendshipHandler(api, handlers.FriendshipDeps{
		Service: container.FriendshipService,
		Logger:  container.Logger,
	})

	handlers.RegisterSubscriptionHandler(api, handlers.SubscriptionDeps{
		Service: container.SubscriptionService,
		Logger:  container.Logger,
	})

	handlers.InitChatHandler(api, handlers.ChatHandlerDeps{
		UseCase: container.ChatCases,
		Logger:  container.Logger,
	})

	// Socket.IO endpoint для realtime-событий чата. Монтируется на корень движка
	// (не под /api/v2), т.к. клиент Socket.IO по умолчанию ходит на /socket.io/.
	socketHandler := gin.WrapH(container.ChatSocket.HttpHandler())
	g.GET("/socket.io/*any", socketHandler)
	g.POST("/socket.io/*any", socketHandler)

	health := pnlhttp.HealthHandler("social-service", container.DB)
	g.GET("/social/health", health)
}
