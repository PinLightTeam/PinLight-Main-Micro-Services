package main

import (
	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllogger "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlpkghttp "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/domain/email"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/domain/key"
	httpTransport "github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/transport/http"
	kafkatransport "github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/transport/kafka"
	"go.uber.org/zap"
)

func main() {
	cfg := config.MustLoad()
	log := pnllogger.MustNewByEnv(cfg.Env, "smtp-service")
	defer log.Sync()

	db := pnldatabase.MustNew(cfg.Database.ToPkg(), log)
	defer pnldatabase.Close(db)

	if err := db.AutoMigrate(&email.Email{}, &email.Event{}, &key.Model{}); err != nil {
		log.Fatal("failed to run migrations", zap.Error(err))
	}

	container, err := app.NewContainer(cfg, db, log)
	if err != nil {
		log.Fatal("failed to initialize container", zap.Error(err))
	}

	httpServer := pnlpkghttp.NewServer(cfg.HTTP, log)
	httpTransport.RegisterRoutes(httpServer.Router(), container)

	// Клиент UserService: события с одним лишь id адресата (ответ на
	// комментарий) иначе некуда отправить — email в топик не кладётся.
	users, err := pnluserclient.NewClient(&pnluserclient.Config{
		Address: cfg.User.Address,
		Timeout: cfg.User.Timeout,
	})
	if err != nil {
		log.Fatal("failed to init user gRPC client", zap.Error(err))
	}
	defer func() {
		if err := users.Close(); err != nil {
			log.Warn("user gRPC client close failed", zap.Error(err))
		}
	}()

	// Kafka-вход: хендлер только ставит письмо в очередь и отдаёт управление,
	// чтобы offset коммитился сразу, а не после SMTP-диалога.
	kafkaHandler := kafkatransport.NewHandler(container.Emailer, users, container.Emails, cfg.Frontend.BaseURL, log).
		WithBugReports(cfg.BugReport.Recipients, cfg.BugReport.AdminURL)
	kafkaConsumer := pnlconsumer.New(
		pnlconsumer.DefaultConfig().
			WithBrokers(cfg.Kafka.Brokers...).
			WithTopics(cfg.Kafka.Topics...).
			WithGroupID(cfg.Kafka.GroupID),
		kafkaHandler.HandleMessage,
		log,
	)

	// pnlrunner.Run останавливает все компоненты одной группой по SIGINT/SIGTERM.
	if err := pnlrunner.Run(log, httpServer, container.Workers, container.Reaper, kafkaConsumer); err != nil {
		log.Fatal("failed to start smtp service", zap.Error(err))
	}
}
