package config

import (
	"time"

	pnlconfig "github.com/PinLightTeam/pnl-pkg/config"
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlredis "github.com/PinLightTeam/pnl-pkg/infrastructure/redis"
	pnls3 "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlgrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

type Kafka struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-default:"localhost:9092"`
	// Topics размечен env: список подписок меняется при добавлении события в
	// другом сервисе, и пересобирать образ ради одной строки не нужно.
	Topics         []string      `yaml:"topics" env:"KAFKA_TOPICS" env-separator:","`
	GroupID        string        `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"gamification-service"`
	MaxWait        time.Duration `yaml:"max_wait" env-default:"500ms"`
	CommitInterval time.Duration `yaml:"commit_interval" env-default:"0"`
}

type Config struct {
	Env           string              `env:"ENV" env-default:"local"`
	CacheStrategy string              ` yaml:"cacheStrategy" env:"CACHE_STRATEGY" env-required:"true"`
	Database      pnldb.Config        `yaml:"database"`
	Kafka         Kafka               `yaml:"kafka"`
	GRPC          pnlgrpc.Config      `yaml:"grpc"`
	HTTP          pnlhttp.Config      `yaml:"http"`
	Redis         pnlredis.Config     `yaml:"redis"`
	Storage       pnls3.StorageConfig `yaml:"storage"`
}

func MustLoad() *Config {
	return pnlconfig.MustLoad[Config](
		pnlconfig.WithPaths(
			"./config/config.yaml",
		),
	)
}
