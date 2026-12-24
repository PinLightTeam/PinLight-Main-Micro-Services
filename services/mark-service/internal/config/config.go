package config

import (
	"time"

	pnlcfg "github.com/PinLightTeam/pnl-pkg/config"
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnls3 "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlHttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

// Grpc Конфиг для gRPC указывается НазваниеСервиса-Адресс смотреть example.config.yaml
type Grpc struct {
	UserService string `yaml:"user_service"`
}

type Database struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	DBName   string `yaml:"db_name" env:"DB_NAME" env-required:"true"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`
}

// Kafka конфигурация для подключения к Kafka
type Kafka struct {
	Enabled       bool     `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"false"`
	Brokers       []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	ProducerTopic string   `yaml:"producerTopic" env:"KAFKA_PRODUCER_TOPIC" env-default:"mark-service.events"`

	// Topics — подписки консьюмера. Нужен только топик auth-сервиса: из него
	// приходит user.deleted. Пустой список — консьюмер не запускается.
	Topics  []string `yaml:"topics" env:"KAFKA_TOPICS" env-separator:","`
	GroupID string   `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"mark-service"`
}

type Profile struct {
	Address string        `yaml:"address" env:"PROBE_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"PROBE_TIMEOUT" env-default:"3s"`
}

type Config struct {
	Env        string              `env:"ENV" env-default:"local"`
	Database   pnldb.Config        `yaml:"database"`
	Grpc       Grpc                `yaml:"grpc"`
	GrpcServer pnlgrpc.Config      `yaml:"grpcServer"`
	Storage    pnls3.StorageConfig `yaml:"storage"`
	Kafka      Kafka               `yaml:"kafka"`
	Http       pnlHttp.Config      `yaml:"http"`
	Profile    Profile             `yaml:"profile"`
}

func MustLoad() *Config {
	return pnlcfg.MustLoad[Config](
		pnlcfg.WithPaths(
			"./config/config.yaml",
		),
	)
}
