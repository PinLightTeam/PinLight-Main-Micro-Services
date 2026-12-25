package main

import (
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnluserdeleted "github.com/PinLightTeam/pnl-pkg/transport/kafka/userdeleted"
	pnlmarkadmin "github.com/PinLightTeam/pnl-proto/pkg/pb/markadmin"
	pnlmarkstat "github.com/PinLightTeam/pnl-proto/pkg/pb/markstat"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/config"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/like"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/participation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/personal"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/infrastructure/persistence/postgres"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/transport/http"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	pnlHttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

func main() {
	cfg := config.MustLoad()
	log := pnllog.MustNewByEnv(cfg.Env, "mark_action-service")
	defer log.Sync()

	log.Info("Starting Mark Service", zap.String("env", cfg.Env))

	db := pnldb.MustNew(cfg.Database, log)
	defer pnldb.Close(db)
	err := db.AutoMigrate(
		&like.Reaction{}, &mark.Mark{}, &category.Category{},
		&participation.Participation{}, &participation.Participant{},
		&personal.Group{}, &personal.Model{}, &personal.Revision{},
		&attraction.Model{}, &attraction.Slide{}, &attraction.SlideBlock{},
	)
	if err != nil {
		log.Fatal("Failed to migrate mark service models", zap.Error(err))
	}
	container := app.MustContainer(cfg, db, log)

	httpServer := pnlHttp.NewServer(cfg.Http, log)
	httpServer.Router().Static("/store", "./store")
	http.RegisterRoutes(httpServer.Router(), container)

	grpcServer, err := pnlgrpc.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
		pnlmarkstat.RegisterMarkStatsServiceServer(s, container.MarkStatServer)
		pnlmarkadmin.RegisterCategoryAdminServiceServer(s, container.CategoryAdminServer)
		pnlmarkadmin.RegisterMarkAdminServiceServer(s, container.MarkAdminServer)
		pnlmarkadmin.RegisterAttractionAdminServiceServer(s, container.AttractionAdminServer)
	})
	if err != nil {
		log.Fatal("Failed to start Mark Service", zap.Error(err))
	}

	servers := []pnlrunner.Server{httpServer, grpcServer, container.UploadPool}
	if cfg.Kafka.Enabled && len(cfg.Kafka.Brokers) > 0 && len(cfg.Kafka.Topics) > 0 {
		servers = append(servers, pnlconsumer.New(
			pnlconsumer.DefaultConfig().
				WithBrokers(cfg.Kafka.Brokers...).
				WithTopics(cfg.Kafka.Topics...).
				WithGroupID(cfg.Kafka.GroupID),
			pnluserdeleted.Handler(postgres.NewPgAccountRepository(db), log),
			log,
		))
	} else {
		// Без консьюмера удаление аккаунта не сотрёт метки — это нарушение,
		// а не штатный режим, поэтому громко.
		log.Warn("Kafka consumer disabled: user.deleted will not be processed")
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Error("Server error", zap.Error(err))
	}

	log.Info("Mark Service stopped")
}
