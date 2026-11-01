package main

import (
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/logger"
	adminintegrationpb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/adminintegration"
	adminpostpb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/adminpost"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/runner"
	grpcserver "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/grpc"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/config"
	grpcTransport "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/grpc"
	httpTransport "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/http"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()
	log := logger.MustNewByEnv(cfg.Env, "admin-service")
	defer log.Sync()

	container, err := app.NewContainer(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize container", zap.Error(err))
	}
	defer container.Close()

	httpServer := http.NewServer(cfg.Http, log)
	httpTransport.RegisterRoutes(httpServer.Router(), container)

	servers := []runner.Server{httpServer}
	if container.OutboxRelay != nil {
		servers = append(servers, container.OutboxRelay)
	}
	if container.PostScheduler != nil {
		servers = append(servers, container.PostScheduler)
	}

	// gRPC нужен только боту: без порта или без обоих разделов его нет.
	if cfg.GrpcServer.Port != 0 && (container.IntegrationCases != nil || container.PostCases != nil) {
		grpcServer, err := grpcserver.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			if container.IntegrationCases != nil {
				adminintegrationpb.RegisterIntegrationServiceServer(s,
					grpcTransport.NewIntegrationHandler(container.IntegrationCases.Get, log))
			}
			if container.PostCases != nil {
				adminpostpb.RegisterPostDeliveryServiceServer(s,
					grpcTransport.NewPostDeliveryHandler(container.PostCases.ReportDelivery, log))
			}
		})
		if err != nil {
			log.Fatal("Failed to start admin service gRPC", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	}

	if err := runner.Run(log, servers...); err != nil {
		log.Fatal("Failed to start admin service", zap.Error(err))
	}
}
