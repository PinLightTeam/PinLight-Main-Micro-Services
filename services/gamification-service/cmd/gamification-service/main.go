package main

import (
	"context"

	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlgamification "github.com/PinLightTeam/pnl-proto/pkg/pb/gamification"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/domain/model"
	"github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/infrastructure/persistence/postgres/seed"
	httptransport "github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/transport/http"
	kafkatransport "github.com/RealTimeMap/RealTimeMap-backend/services/gamification-service/internal/transport/kafka"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()
	log := pnllog.MustNewByEnv(cfg.Env, "gamification-service")
	defer log.Sync()

	log.Info("Starting Gamification Service", zap.String("env", cfg.Env))

	// Database
	db := pnldb.MustNew(cfg.Database, log)
	defer pnldb.Close(db)
	db.AutoMigrate(&model.Level{}, &model.UserProgress{}, &model.Achievement{}, &model.UserAchievement{}, &model.XPReward{}, &model.EventRule{}, &model.XPOperation{}, &model.UserAchievementCount{})

	// Без правил начисления и достижений consumer читает события впустую:
	// правила нет — опыт не начисляется, достижений нет — открывать нечего.
	// Сидер идемпотентен и существующие строки не меняет.
	if err := seed.Run(context.Background(), db, log); err != nil {
		log.Error("failed to seed gamification rules", zap.Error(err))
	}

	// Services
	container := app.NewContainer(cfg, db, log)

	// HTTP Server
	httpServer := pnlhttp.NewServer(cfg.HTTP, log)
	//httpServer.Router().Static("/store", "./store") // prepare for remove TODO
	httptransport.RegisterRoutes(httpServer.Router(), container)

	// gRPC Server
	grpcServer, err := pnlgrpc.NewServer(cfg.GRPC, container.Logger, func(s *grpc.Server) {
		pnlgamification.RegisterProgressServiceServer(s, container.ProgressGrpcHandler)
	})
	if err != nil {
		log.Fatal("failed to init gRPC server", zap.Error(err))
	}

	// Kafka Consumer
	kafkaHandler := kafkatransport.NewHandler(container.EventGamificationService, container.AchievementService, container.ProgressRepo, container.AccountRepo, log)
	kafkaConsumer := pnlconsumer.New(
		pnlconsumer.DefaultConfig().
			WithBrokers(cfg.Kafka.Brokers...).
			WithTopics(cfg.Kafka.Topics...).
			WithGroupID(cfg.Kafka.GroupID),
		kafkaHandler.HandleMessage,
		log,
	)

	if err := pnlrunner.Run(log, httpServer, grpcServer, kafkaConsumer); err != nil {
		log.Fatal("Failed to start gamification service", zap.Error(err))
	}

	log.Info("Gamification Service stopped")
}
