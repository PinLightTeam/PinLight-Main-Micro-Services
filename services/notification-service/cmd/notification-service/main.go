package main

import (
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/database"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/logger"
	notificationadminpb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/notificationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/runner"
	grpcserver "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/grpc"
	httpserver "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/consumer"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
	grpcnotificationadmin "github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/transport/grpc/notificationadmin"
	httptransport "github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/transport/http"
	kafkatransport "github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/transport/kafka"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/worker"
)

func main() {
	cfg := config.MustLoad()
	log := logger.MustNewByEnv(cfg.Env, "notification-service")
	defer log.Sync()

	log.Info("Starting Notification Service", zap.String("env", cfg.Env))

	db := database.MustNew(cfg.Database.ToPkg(), log)
	defer database.Close(db)

	if err := db.AutoMigrate(&token.Model{}); err != nil {
		log.Fatal("failed to migrate", zap.Error(err))
	}

	container := app.NewContainer(cfg, db, log)

	httpServer := httpserver.NewServer(cfg.HTTP, log)
	httptransport.RegisterRoutes(httpServer.Router(), container)

	kafkaHandler := kafkatransport.NewHandler(container.NotifyUseCase.NotifyEvent, container.TokenService, log).WithModeration(container.PushUseCase.SendToUser)
	kafkaConsumer := consumer.New(
		consumer.DefaultConfig().
			WithBrokers(cfg.Kafka.Brokers...).
			WithTopics(cfg.Kafka.Topics...).
			WithGroupID(cfg.Kafka.GroupID),
		kafkaHandler.HandleMessage,
		log,
	)

	summaryWorker := worker.NewSummary(
		container.CollapseLimiter,
		container.NotifyUseCase.NotifyEvent,
		cfg.Collapse.SummaryInterval,
		cfg.Collapse.SummaryBatch,
		log,
	)

	servers := []runner.Server{httpServer, kafkaConsumer, summaryWorker}

	// gRPC только с заданным портом: без него админ-панель не сможет
	// слать push, но остальной сервис работает как раньше.
	if cfg.GrpcServer.Port != 0 {
		grpcServer, err := grpcserver.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			notificationadminpb.RegisterNotificationAdminServiceServer(s,
				grpcnotificationadmin.NewHandler(container.PushUseCase, log))
		})
		if err != nil {
			log.Fatal("Failed to start Notification Service gRPC", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	} else {
		log.Warn("gRPC server disabled: admin panel will not send push")
	}

	if err := runner.Run(log, servers...); err != nil {
		log.Fatal("Notification Service error", zap.Error(err))
	}

	log.Info("Notification Service stopped")
}
