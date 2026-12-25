package config

import (
	pnlcfg "github.com/PinLightTeam/pnl-pkg/config"
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

// Kafka — шина событий. По ней gamification-service узнаёт о подтверждённых
// багах и награждает их авторов.
type Kafka struct {
	Enabled       bool     `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"false"`
	Brokers       []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	ProducerTopic string   `yaml:"producerTopic" env:"KAFKA_PRODUCER_TOPIC" env-default:"feedback-service.events"`

	// Topics — подписки консьюмера. Нужен только топик auth-сервиса: из него
	// приходит user.deleted. Пустой список — консьюмер не запускается.
	Topics  []string `yaml:"topics" env:"KAFKA_TOPICS" env-separator:","`
	GroupID string   `yaml:"group_id" env:"KAFKA_GROUP_ID" env-default:"feedback-service"`
}

type Config struct {
	Env      string         `env:"ENV" env-default:"local"`
	Http     pnlhttp.Config `yaml:"http"`
	Database pnldb.Config   `yaml:"database"`
	Kafka    Kafka          `yaml:"kafka"`

	// ServiceApiKey — ключ, по которому в сервис ходят другие сервисы
	// платформы (сейчас — таск-менеджер за перечнем багов и обратной
	// синхронизацией статуса).
	//
	// Пустое значение закрывает межсервисные маршруты: ненастроенный
	// ключ означает «эта интеграция здесь не поднята», а не «пускать всех».
	ServiceApiKey string `yaml:"service_api_key" env:"SERVICE_API_KEY"`
}

func MustLoad() *Config {
	return pnlcfg.MustLoad[Config](
		pnlcfg.WithPaths(
			"./config/config.yaml",
		),
	)
}
