package app

import (
	pnldbtx "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnlredis "github.com/PinLightTeam/pnl-pkg/infrastructure/redis"
	pnlcache "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/cache"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/repository"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/achievement"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/event"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/level"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/level/generator"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/progress"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/service/xp"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/infrastructure/persistence/postgres"
	grpctransport "github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/transport/grpc"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Container struct {
	LevelService    *level.Service
	ProgressRepo    repository.UserProgressRepository
	AccountRepo     repository.AccountRepository
	ProgressService *progress.ProgressService

	EventGamificationService *event.Service
	AchievementService       achievement.Service

	ProgressGrpcHandler *grpctransport.Handler

	CacheStrategy pnlcache.Cache
	DB            *gorm.DB
	Logger        *zap.Logger
}

func NewContainer(config *config.Config, db *gorm.DB, logger *zap.Logger) *Container {
	// srv utils
	dbTxManager := pnldbtx.NewTxManager(db)

	// Cache
	cli := pnlredis.NewRedisCli(config.Redis)
	cacheStrategy := getCacheStrategy(config.CacheStrategy, logger, cli)
	strategy := levelgenerator.NewQuadraticGenerator()

	// REPO
	progressRepo := postgres.NewPgUserProgressRepository(db, logger)
	levelRepo := postgres.NewPgLevelRepository(db, logger)
	opRepo := postgres.NewPgXPOperation(db, logger)
	eventRepo := postgres.NewPPgEventRuleRepository(db, logger)
	userAchCountRepo := postgres.NewPgUserAchievementCountRepository(db, logger)
	xpRewardRepo := postgres.NewPgXPRewardRepository(db, logger)
	userAchRepo := postgres.NewPgUserAchievementRepository(db, logger)
	achievementRepo := postgres.NewPgAchievementRepository(db, logger)
	userAccountRepo := postgres.NewPgAccountRepository(db)

	// Services
	progressSrv := progress.NewProgressService(progressRepo, logger)
	levelSrv := level.NewLevelService(levelRepo, strategy, logger)
	xpOperatorSrv := xp.NewXPOperator(opRepo, progressRepo, levelSrv, dbTxManager, logger)
	eventSrv := event.NewEventGamificationService(eventRepo, opRepo, userAchCountRepo, xpOperatorSrv, logger)
	achievementSrv := achievement.New(achievementRepo, xpRewardRepo, userAchRepo, xpOperatorSrv, logger)

	// GRPC
	grpcHandler := grpctransport.NewHandler(progressRepo, levelSrv, logger)

	return &Container{
		LevelService: levelSrv,
		ProgressRepo: progressRepo,
		AccountRepo:  userAccountRepo,

		ProgressService: progressSrv,

		EventGamificationService: eventSrv,
		AchievementService:       achievementSrv,

		ProgressGrpcHandler: grpcHandler,

		CacheStrategy: cacheStrategy,
		DB:            db,
		Logger:        logger,
	}
}

func getCacheStrategy(strategy string, logger *zap.Logger, cli *redis.Client) pnlcache.Cache {
	switch strategy {
	case "memory":
		logger.Info("choice memory cache")
		return pnlcache.NewMemoryCache()
	case "redis":
		logger.Info("choice redis cache")
		if cli != nil {
			return pnlcache.NewRedisCache(cli, logger)
		} else {
			return pnlcache.NewMemoryCache()
		}
	default:
		logger.Info("choice memory cache")
		return pnlcache.NewMemoryCache()
	}
}
