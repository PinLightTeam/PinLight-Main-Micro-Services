package config

import (
	"time"

	pnlpkgconfig "github.com/PinLightTeam/pnl-pkg/config"
	pnldatabase "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlstorage "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlservergrpc "github.com/PinLightTeam/pnl-pkg/transport/grpc"
	pnlhttp "github.com/PinLightTeam/pnl-pkg/transport/http"
)

// AuthGRPC — UserAdminService auth-бэкенда (Python, run_grpc.py).
type AuthGRPC struct {
	Address string        `yaml:"address" env:"AUTH_GRPC_ADDRESS" env-default:"localhost:50052"`
	Timeout time.Duration `yaml:"timeout" env:"AUTH_GRPC_TIMEOUT" env-default:"3s"`
}

// MarkStats — MarkStatsService mark-service: счётчики и активность по меткам.
// Источник необязательный: его отказ гасит блок статистики, но не карточку.
type MarkStats struct {
	Address string        `yaml:"address" env:"MARK_STATS_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MARK_STATS_TIMEOUT" env-default:"2s"`
}

// Gamification — ProgressService: уровень и опыт. Тоже необязательный.
type Gamification struct {
	Address string        `yaml:"address" env:"GAMIFICATION_GRPC_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"GAMIFICATION_GRPC_TIMEOUT" env-default:"2s"`
}

// MarkAdmin — CategoryAdminService mark-service: управление категориями.
// В отличие от статистики источник обязательный: без него раздел не работает.
type MarkAdmin struct {
	Address string        `yaml:"address" env:"MARK_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MARK_ADMIN_TIMEOUT" env-default:"3s"`
}

// ModerationAdmin — ModerationAdminService moderation-service: тикеты модерации
// и их назначение. Пустой адрес выключает раздел.
type ModerationAdmin struct {
	Address string        `yaml:"address" env:"MODERATION_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"MODERATION_ADMIN_TIMEOUT" env-default:"3s"`
}

// CommentAdmin — CommentAdminService comment-service: лента под меткой
// и её модерация. Пустой адрес выключает раздел: метка откроется
// без комментариев, а не упадёт.
type CommentAdmin struct {
	Address string        `yaml:"address" env:"COMMENT_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"COMMENT_ADMIN_TIMEOUT" env-default:"3s"`
}

// NotificationAdmin — NotificationAdminService notification-service:
// ручные push. Пустой адрес выключает раздел.
type NotificationAdmin struct {
	Address string        `yaml:"address" env:"NOTIFICATION_ADMIN_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"NOTIFICATION_ADMIN_TIMEOUT" env-default:"10s"`
}

// Profile — ProfileService social-service: профиль текущего пользователя
// для шапки панели. Необязательный: без него имя берётся из токена.
type Profile struct {
	Address string        `yaml:"address" env:"PROFILE_GRPC_ADDRESS"`
	Timeout time.Duration `yaml:"timeout" env:"PROFILE_GRPC_TIMEOUT" env-default:"2s"`
}

// Monitoring — Prometheus и Loki для раздела «Сервисы». Панель не ходит
// в них сама: наружу они не открыты, а права проверяет admin-service.
// Пустой адрес выключает свою половину раздела.
type Monitoring struct {
	PrometheusURL string        `yaml:"prometheusUrl" env:"MONITORING_PROMETHEUS_URL"`
	LokiURL       string        `yaml:"lokiUrl" env:"MONITORING_LOKI_URL"`
	Timeout       time.Duration `yaml:"timeout" env:"MONITORING_TIMEOUT" env-default:"10s"`
}

// Database — база rtm_admin. Свой тип, а не pnldatabase.Config: тому нужны
// env-теги, чтобы docker-compose переопределял хост без правки файла.
type Database struct {
	Host     string `yaml:"host" env:"DB_HOST"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	DBName   string `yaml:"db_name" env:"DB_NAME" env-default:"rtm_admin"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`
}

func (d Database) Config() pnldatabase.Config {
	return pnldatabase.Config{
		Host: d.Host, Port: d.Port, User: d.User, Password: d.Password,
		DBName: d.DBName, SSLMode: d.SSLMode,
	}
}

// Kafka — шина для событий постов. Выключенная шина событий не теряет:
// они копятся в outbox и уйдут, когда её включат.
type Kafka struct {
	Enabled bool     `yaml:"enabled" env:"KAFKA_ENABLED" env-default:"false"`
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	Topic   string   `yaml:"topic" env:"KAFKA_PRODUCER_TOPIC" env-default:"admin-service.events"`
}

// Integrations — ключ AES-256 для токена бота и id канала в базе
// (openssl rand -base64 32). Без ключа раздел интеграций выключен:
// открытым текстом секреты не сохраняются. Смена ключа делает
// сохранённые настройки нечитаемыми — их придётся ввести заново.
type Integrations struct {
	SecretKey string `yaml:"secretKey" env:"INTEGRATION_SECRET_KEY"`
}

type Config struct {
	Env          string         `env:"ENV" env-default:"local"`
	Http         pnlhttp.Config `yaml:"http"`
	Auth         AuthGRPC       `yaml:"auth"`
	MarkStats    MarkStats      `yaml:"markStats"`
	Gamification Gamification   `yaml:"gamification"`
	MarkAdmin    MarkAdmin      `yaml:"markAdmin"`
	CommentAdmin CommentAdmin   `yaml:"commentAdmin"`
	// ModerationAdmin — ModerationAdminService moderation-service: тикеты.
	ModerationAdmin ModerationAdmin `yaml:"moderationAdmin"`

	NotificationAdmin NotificationAdmin `yaml:"notificationAdmin"`
	Profile           Profile           `yaml:"profile"`
	Monitoring        Monitoring        `yaml:"monitoring"`

	// Посты Telegram-канала — единственные собственные данные сервиса
	// (база rtm_admin). Пустой pnldatabase.host выключает раздел.
	Database Database                 `yaml:"database"`
	Storage  pnlstorage.StorageConfig `yaml:"storage"`
	Kafka    Kafka                    `yaml:"kafka"`

	Integrations Integrations `yaml:"integrations"`
	// GrpcServer — внутренний gRPC для бота. Порт 0 выключает его.
	GrpcServer pnlservergrpc.Config `yaml:"grpcServer"`
}

func MustLoad() *Config {
	return pnlpkgconfig.MustLoad[Config](
		pnlpkgconfig.WithPaths(
			"./config/config.yaml",
		),
	)
}
