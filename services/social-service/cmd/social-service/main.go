package main

import (
	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllogger "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpctransport "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttpserver "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlprofilepb "github.com/PinLightTeam/pnl-proto/pkg/pb/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/chat"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/chat/message"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/model"
	httptransport "github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/http"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/transport/kafka"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()
	log := pnllogger.MustNewByEnv(cfg.Env, "social-service")
	defer log.Sync()

	log.Info("Starting social service", zap.String("env", cfg.Env))

	db := pnldatabase.MustNew(pnldatabase.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
	}, log)
	defer pnldatabase.Close(db)

	db.AutoMigrate(&model.Profile{}, &model.Friendship{}, &model.BlockedUser{}, &model.Subscription{}, &chat.Chat{}, &chat.ChatParticipant{}, &message.Message{})

	container := app.NewContainer(cfg, db, log)
	defer container.Close()

	httpServer := pnlhttpserver.NewServer(cfg.Http, log)
	httptransport.RegisterRoutes(httpServer.Router(), container)

	grpcServer, err := pnlgrpctransport.NewServer(cfg.GRPC, log, func(s *grpc.Server) {
		pnlprofilepb.RegisterProfileServiceServer(s, container.ProfileGRPCHandler)
	})
	if err != nil {
		log.Fatal("failed to init gRPC server", zap.Error(err))
	}

	kafkaHandler := kafka.NewHandler(container.ProfileService, container.AccountService, log)
	kafkaConsumer := pnlconsumer.New(
		pnlconsumer.DefaultConfig().
			WithBrokers(cfg.Kafka.Brokers...).
			WithTopics(cfg.Kafka.Topics...).
			WithGroupID(cfg.Kafka.GroupID),
		kafkaHandler.HandleMessage,
		log,
	)

	if err := pnlrunner.Run(log, httpServer, grpcServer, kafkaConsumer); err != nil {
		log.Error("Server error", zap.Error(err))
	}

	log.Info("Social Service stopped")
}
