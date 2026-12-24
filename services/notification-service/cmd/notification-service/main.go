package main

import (
	"go.uber.org/zap"
	"google.golang.org/grpc"

	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllogger "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpcserver "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttpserver "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlnotificationadminpb "github.com/PinLightTeam/pnl-proto/pkg/pb/notificationadmin"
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
	log := pnllogger.MustNewByEnv(cfg.Env, "notification-service")
	defer log.Sync()

	log.Info("Starting Notification Service", zap.String("env", cfg.Env))

	db := pnldatabase.MustNew(cfg.Database.ToPkg(), log)
	defer pnldatabase.Close(db)

	if err := db.AutoMigrate(&token.Model{}); err != nil {
		log.Fatal("failed to migrate", zap.Error(err))
	}

	container := app.NewContainer(cfg, db, log)

	httpServer := pnlhttpserver.NewServer(cfg.HTTP, log)
	httptransport.RegisterRoutes(httpServer.Router(), container)

	kafkaHandler := kafkatransport.NewHandler(container.NotifyUseCase.NotifyEvent, container.TokenService, log).WithModeration(container.PushUseCase.SendToUser)
	kafkaConsumer := pnlconsumer.New(
		pnlconsumer.DefaultConfig().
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

	servers := []pnlrunner.Server{httpServer, kafkaConsumer, summaryWorker}

	// gRPC только с заданным портом: без него админ-панель не сможет
	// слать push, но остальной сервис работает как раньше.
	if cfg.GrpcServer.Port != 0 {
		grpcServer, err := pnlgrpcserver.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			pnlnotificationadminpb.RegisterNotificationAdminServiceServer(s,
				grpcnotificationadmin.NewHandler(container.PushUseCase, log))
		})
		if err != nil {
			log.Fatal("Failed to start Notification Service gRPC", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	} else {
		log.Warn("gRPC server disabled: admin panel will not send push")
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Fatal("Notification Service error", zap.Error(err))
	}

	log.Info("Notification Service stopped")
}
