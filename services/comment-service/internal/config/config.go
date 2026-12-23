package config

import (
	"time"

	pnlcfg "github.com/PinLightTeam/pnl-pkg/config"
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

type Database struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	DBName   string `yaml:"db_name" env:"DB_NAME" env-required:"true"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`
}

type Kafka struct {
	Enabled       bool     `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"false"`
	Brokers       []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	ProducerTopic string   `yaml:"producerTopic" env:"KAFKA_PRODUCER_TOPIC" env-default:"comment-service.events"`

	// Topics — подписки консьюмера. Нужен только топик auth-сервиса: из него
	// приходит user.deleted. Пустой список — консьюмер не запускается.
	Topics  []string `yaml:"topics" env:"KAFKA_TOPICS" env-separator:","`
	GroupID string   `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"comment-service"`
}

type ProfileGRPC struct {
	Address string        `yaml:"address" env:"PROFILE_GRPC_ADDRESS" env-default:"profile-service:9090"`
	Timeout time.Duration `yaml:"timeout" env:"PROFILE_GRPC_TIMEOUT" env-default:"3s"`
}

type Config struct {
	Env      string         `yaml:"env" env:"APP_ENV"`
	Database pnldb.Config   `yaml:"database"`
	HTTP     pnlhttp.Config `yaml:"http"`
	Kafka    Kafka          `yaml:"kafka"`
	Profile  ProfileGRPC    `yaml:"profile"`
	// GrpcServer — сервер для админ-панели: CommentAdminService.
	// Нулевой порт выключает его, и сервис остаётся чисто HTTP-шным.
	GrpcServer pnlgrpc.Config `yaml:"grpcServer"`
}

func MustLoad() *Config {
	return pnlcfg.MustLoad[Config](
		pnlcfg.WithPaths(
			"./config/config.yaml",
		),
	)
}
