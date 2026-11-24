package config

import (
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/commentadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/markadmin"
	pkgconfig "github.com/RealTimeMap/RealTimeMap-backend/pkg/config"
	servergrpc "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/grpc"
	httpserver "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
)

// AuthGRPC — UserService auth-бэкенда (Python, run_grpc.py): по нему
// проверяется роль модератора, которому назначают тикет.
type AuthGRPC struct {
	Address string        `yaml:"address" env:"AUTH_GRPC_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"AUTH_GRPC_TIMEOUT" env-default:"3s"`
}

type Kafka struct {
	Enabled bool     `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"true"`
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	Topics  []string `yaml:"topics" env:"KAFKA_TOPICS" env-separator:","`
	GroupID string   `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"moderation-service"`
}

type Database struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	DBName   string `yaml:"db_name" env:"DB_NAME" env-default:"pl_moderator"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`
}

type Config struct {
	Env            string            `yaml:"env"`
	Database       Database          `yaml:"database"`
	HTTP           httpserver.Config `yaml:"http"`
	TrustedProxies []string          `yaml:"trusted_proxies" env:"TRUSTED_PROXIES" env-separator:","`
	Kafka          Kafka             `yaml:"kafka"`
	// MarkAdmin и CommentAdmin — gRPC владельцев контента: через них
	// отклонённые метки скрываются, а комментарии снимаются. Пустой адрес
	// отключает тип объекта: его отклонение вернёт 503.
	MarkAdmin    markadmin.Config    `yaml:"markAdmin"`
	CommentAdmin commentadmin.Config `yaml:"commentAdmin"`
	// Auth пуст — назначение тикетов отвечает 503: роль проверить не по чему.
	Auth AuthGRPC `yaml:"auth"`
	// GrpcServer — ModerationAdminService для admin-service. Порт 0 выключает его.
	GrpcServer servergrpc.Config `yaml:"grpcServer"`
}

func MustLoad() *Config {
	return pkgconfig.MustLoad[Config](
		pkgconfig.WithPaths(
			"./config/config.yaml",
		),
	)
}
