package main

import (
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnluserdel "github.com/PinLightTeam/pnl-pkg/transport/kafka/userdeleted"
	"github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/domain/bug"
	"github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/infrastructure/persistence/postgres"
	httpTransport "github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/transport/http"
	"go.uber.org/zap"
)

func main() {
	cfg := config.MustLoad()
	log := pnllog.MustNewByEnv(cfg.Env, "feedback-service")
	defer log.Sync()

	db := pnldb.MustNew(cfg.Database, log)
	defer pnldb.Close(db)

	db.AutoMigrate(&bug.Model{})

	container, err := app.NewContainer(cfg, db, log)
	if err != nil {
		log.Fatal("Failed to initialize container", zap.Error(err))
	}
	defer container.Close()

	httpServer := pnlhttp.NewServer(cfg.Http, log)
	httpTransport.RegisterRoutes(httpServer.Router(), container)

	servers := []pnlrunner.Server{httpServer}
	if cfg.Kafka.Enabled && len(cfg.Kafka.Brokers) > 0 && len(cfg.Kafka.Topics) > 0 {
		servers = append(servers, pnlconsumer.New(
			pnlconsumer.DefaultConfig().
				WithBrokers(cfg.Kafka.Brokers...).
				WithTopics(cfg.Kafka.Topics...).
				WithGroupID(cfg.Kafka.GroupID),
			pnluserdel.Handler(postgres.NewPgAccountRepository(db), log),
			log,
		))
	} else {
		// Без консьюмера удаление аккаунта не обезличит отчёты — это
		// нарушение, а не штатный режим, поэтому громко.
		log.Warn("Kafka consumer disabled: user.deleted will not be processed")
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Fatal("Failed to start feedback service", zap.Error(err))
	}

}
