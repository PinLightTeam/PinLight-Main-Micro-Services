package main

import (
	pnllogger "github.com/PinLightTeam/pnl-pkg/logger"
	pnlrunner "github.com/PinLightTeam/pnl-pkg/runner"
	pnlgrpcserver "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
	pnladminintegrationpb "github.com/PinLightTeam/pnl-proto/pkg/pb/adminintegration"
	pnladminpostpb "github.com/PinLightTeam/pnl-proto/pkg/pb/adminpost"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/config"
	grpcTransport "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/grpc"
	httpTransport "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/http"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()
	log := pnllogger.MustNewByEnv(cfg.Env, "admin-service")
	defer log.Sync()

	container, err := app.NewContainer(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize container", zap.Error(err))
	}
	defer container.Close()

	httpServer := pnlhttp.NewServer(cfg.Http, log)
	httpTransport.RegisterRoutes(httpServer.Router(), container)

	servers := []pnlrunner.Server{httpServer}
	if container.OutboxRelay != nil {
		servers = append(servers, container.OutboxRelay)
	}
	if container.PostScheduler != nil {
		servers = append(servers, container.PostScheduler)
	}

	// gRPC нужен только боту: без порта или без обоих разделов его нет.
	if cfg.GrpcServer.Port != 0 && (container.IntegrationCases != nil || container.PostCases != nil) {
		grpcServer, err := pnlgrpcserver.NewServer(cfg.GrpcServer, log, func(s *grpc.Server) {
			if container.IntegrationCases != nil {
				pnladminintegrationpb.RegisterIntegrationServiceServer(s,
					grpcTransport.NewIntegrationHandler(container.IntegrationCases.Get, log))
			}
			if container.PostCases != nil {
				pnladminpostpb.RegisterPostDeliveryServiceServer(s,
					grpcTransport.NewPostDeliveryHandler(container.PostCases.ReportDelivery, log))
			}
		})
		if err != nil {
			log.Fatal("Failed to start admin service gRPC", zap.Error(err))
		}
		servers = append(servers, grpcServer)
	}

	if err := pnlrunner.Run(log, servers...); err != nil {
		log.Fatal("Failed to start admin service", zap.Error(err))
	}
}
