package main

import (
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/app"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllogger "github.com/PinLightTeam/pnl-pkg/logger"
	pnlgrpcserver "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttpserver "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/infrastructure/persistence/postgres"
	caseadmin "github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/transport/grpc/caseadmin"
	httptransport "github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/transport/http"
	kafkatransport "github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/transport/kafka"
)

func main() {
	cfg := config.MustLoad()
	log := pnllogger.MustNewByEnv(cfg.Env, "moderator-service")
	defer log.Sync()

	log.Info("Starting moderator Service", zap.String("env", cfg.Env))

	db := pnldatabase.MustNew(pnldatabase.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	}, log)
	defer pnldatabase.Close(db)

	if err := postgres.Migrate(db); err != nil {
		log.Fatal("Failed to migrate moderation service models", zap.Error(err))
	}

	container := app.MustContainer(cfg, db, log)
	defer container.Close()
	httpServer := pnlhttpserver.NewServer(cfg.HTTP, log)
	if err := httpServer.Router().SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("Invalid trusted proxies", zap.Error(err))
	}
	httptransport.RegisterRoutes(httpServer.Router(), container)

	servers := []pnlrunner.Server{httpServer}
	if container.NotificationRelay != nil {
		servers = append(servers, container.Publisher, container.NotificationRelay)
	}

	// gRPC для admin-service поднимается только с заданным портом.
	if cfg.GrpcServer.Port != 0 {
		grpcServer, err := pnlgrpcserver.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			pnlpb.RegisterModerationAdminServiceServer(s, caseadmin.NewHandler(container.CaseSrv, container.QueueSrv, log))
		})
		if err != nil {
			log.Fatal("Failed to start moderation gRPC server", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	} else {
		log.Warn("gRPC server disabled: admin panel will not see moderation cases")
	}
	if cfg.Kafka.Enabled && len(cfg.Kafka.Brokers) > 0 && len(cfg.Kafka.Topics) > 0 {
		kafkaHandler := kafkatransport.NewHandler(container.QueueSrv, log)
		servers = append(servers, pnlconsumer.New(
			pnlconsumer.DefaultConfig().
				WithBrokers(cfg.Kafka.Brokers...).
				WithTopics(cfg.Kafka.Topics...).
				WithGroupID(cfg.Kafka.GroupID),
			kafkaHandler.HandleMessage,
			log,
		))
	} else {
		log.Warn("Kafka consumer disabled: moderation cases will not be created from comments and marks")
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Fatal("Moderation service failed", zap.Error(err))
	}

}
