package app

import (
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/producer"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/topic"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/worker/notifications"
	"go.uber.org/zap"
	"gorm.io/gorm"

	commentclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/commentadmin"
	markclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/markadmin"
	userclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	grpcaccess "github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/infrastructure/grpc/access"
	grpccontent "github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/infrastructure/grpc/content"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/infrastructure/persistence/postgres"
)

type Container struct {
	DB     *gorm.DB
	Logger *zap.Logger

	CaseSrv           *cases.Services
	QueueSrv          *cases.QueueService
	NotificationRelay *notifications.Relay
	Publisher         *producer.Producer

	markClient    *markclient.Client
	commentClient *commentclient.Client
	userClient    *userclient.Client
}

func MustContainer(cfg *config.Config, db *gorm.DB, log *zap.Logger) *Container {
	c := &Container{DB: db, Logger: log}

	// gRPC клиенты владельцев контента. Интерфейсы заполняются только при
	// заданном адресе, иначе в шлюз попал бы nil-указатель в непустом интерфейсе.
	var (
		marks    grpccontent.MarkAPI
		comments grpccontent.CommentAPI
	)
	if cfg.MarkAdmin.Address != "" {
		client, err := markclient.NewClient(cfg.MarkAdmin)
		if err != nil {
			log.Fatal("Failed to create mark-service gRPC client", zap.Error(err))
		}
		c.markClient = client
		marks = client
	} else {
		log.Warn("markAdmin address is empty: rejecting marks will fail with 503")
	}
	if cfg.CommentAdmin.Address != "" {
		client, err := commentclient.NewClient(cfg.CommentAdmin)
		if err != nil {
			log.Fatal("Failed to create comment-service gRPC client", zap.Error(err))
		}
		c.commentClient = client
		comments = client
	} else {
		log.Warn("commentAdmin address is empty: rejecting comments will fail with 503")
	}

	// Роли пользователей: без auth-сервиса тикеты нельзя назначать.
	var opts []cases.Option
	var access cases.AccessGateway
	if cfg.Auth.Address != "" {
		client, err := userclient.NewClient(&userclient.Config{
			Address: cfg.Auth.Address,
			Timeout: cfg.Auth.Timeout,
		})
		if err != nil {
			log.Fatal("Failed to create auth-service gRPC client", zap.Error(err))
		}
		c.userClient = client
		access = grpcaccess.NewGateway(client)
		opts = append(opts, cases.WithAccess(access))
	} else {
		log.Warn("auth address is empty: assigning cases will fail with 503")
	}

	// Repo
	caseRepo := postgres.NewPgCasesRepository(db, log)

	// Services
	content := grpccontent.NewGateway(marks, comments)
	c.CaseSrv = cases.NewServices(caseRepo, content, log, opts...)
	c.QueueSrv = cases.NewQueueService(postgres.NewQueueRepository(db), content, access)
	if cfg.Kafka.Enabled && len(cfg.Kafka.Brokers) > 0 {
		c.Publisher = producer.New(producer.DefaultConfig().WithBrokers(cfg.Kafka.Brokers...).WithTopic(topic.ModerationEvents), producer.WithLogger(log))
		c.NotificationRelay = notifications.NewRelay(postgres.NewNotificationStore(db), c.Publisher, log)
	} else {
		log.Warn("Kafka disabled: rejection notifications stay in the database until Kafka is enabled")
	}

	return c
}

// Close освобождает gRPC-соединения.
func (c *Container) Close() {
	if c.markClient != nil {
		_ = c.markClient.Close()
	}
	if c.commentClient != nil {
		_ = c.commentClient.Close()
	}
	if c.userClient != nil {
		_ = c.userClient.Close()
	}
}
