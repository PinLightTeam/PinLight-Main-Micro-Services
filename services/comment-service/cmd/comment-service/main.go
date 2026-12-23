package main

import (
	"go.uber.org/zap"
	"google.golang.org/grpc"

	pnlcomment "github.com/PinLightTeam/pnl-proto/pkg/pb/commentadmin"

	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment/reaction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/infrastructure/persistence/postgres"
	httptransport "github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/transport/http"

	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllog "github.com/PinLightTeam/pnl-pkg/logger"

	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlkafkauser "github.com/PinLightTeam/pnl-pkg/transport/kafka/userdeleted"

	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
)

func main() {
	cfg := config.MustLoad()
	log := pnllog.MustNewByEnv(cfg.Env, "comment-service")
	defer log.Sync()

	log.Info("Starting Comment Service", zap.String("env", cfg.Env))

	// Database
	db := pnldb.MustNew(cfg.Database, log)
	defer pnldb.Close(db)
	db.AutoMigrate(&comment.Comment{}, &reaction.Reaction{})

	// Дизлайки удалены: убираем устаревшую колонку, AutoMigrate её сам не дропает
	if db.Migrator().HasColumn(&comment.Comment{}, "dislikes_count") {
		if err := db.Migrator().DropColumn(&comment.Comment{}, "dislikes_count"); err != nil {
			log.Error("failed to drop dislikes_count column", zap.Error(err))
		}
	}

	container := app.MustContainer(cfg, db, log)
	defer container.Close()

	httpServer := pnlhttp.NewServer(cfg.HTTP, log)
	httptransport.RegisterRoutes(httpServer.Router(), container)

	servers := []pnlrunner.Server{httpServer}

	// gRPC поднимается только с заданным портом: без него сервис
	// остаётся чисто HTTP-шным, как и был, а не падает на нулевом порту.
	if cfg.GrpcServer.Port != 0 {
		grpcServer, err := pnlgrpc.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			pnlcomment.RegisterCommentAdminServiceServer(s, container.CommentAdminSrv)
		})
		if err != nil {
			log.Fatal("Failed to start Comment Service gRPC", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	} else {
		log.Warn("gRPC server disabled: admin panel will not see comments")
	}
	if cfg.Kafka.Enabled && len(cfg.Kafka.Brokers) > 0 && len(cfg.Kafka.Topics) > 0 {
		servers = append(servers, pnlconsumer.New(
			pnlconsumer.DefaultConfig().
				WithBrokers(cfg.Kafka.Brokers...).
				WithTopics(cfg.Kafka.Topics...).
				WithGroupID(cfg.Kafka.GroupID),
			pnlkafkauser.Handler(postgres.NewPgAccountRepository(db), log),
			log,
		))
	} else {
		// Без консьюмера удаление аккаунта не обезличит комментарии
		log.Warn("Kafka consumer disabled: user.deleted will not be processed")
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Fatal("Comment Service error", zap.Error(err))
	}

	log.Info("Comment Service stopped")
}
