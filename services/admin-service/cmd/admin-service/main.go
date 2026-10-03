package main

import (
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/logger"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/runner"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/config"
	httpTransport "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/transport/http"
	"go.uber.org/zap"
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

	if err := runner.Run(log, httpServer); err != nil {
		log.Fatal("Failed to start admin service", zap.Error(err))
	}
}
