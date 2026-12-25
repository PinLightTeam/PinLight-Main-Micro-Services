package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	pnltxmanager "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	integrationcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/integration"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/integration"
)

// integrationRecord — одна строка на интеграцию. Token и ChannelID —
// шифротекст AES-GCM, открытым текстом в базе их нет.
type integrationRecord struct {
	Kind          string `gorm:"primaryKey;size:32"`
	Token         string `gorm:"type:text;not null"`
	ChannelID     string `gorm:"type:text;not null"`
	Version       uint   `gorm:"not null"`
	UpdatedAt     time.Time
	UpdatedByID   uint
	UpdatedByName string `gorm:"size:255"`
}

func (integrationRecord) TableName() string { return "integrations" }

// Secrets шифрует поля записи. context у каждого поля свой: шифротекст
// токена не расшифруется как id канала.
type Secrets interface {
	Encrypt(value, context string) (string, error)
	Decrypt(encoded, context string) (string, error)
}

const (
	telegramTokenContext   = "integration.telegram.token"
	telegramChannelContext = "integration.telegram.channel_id"
)

type Integrations struct {
	db      *gorm.DB
	secrets Secrets
}

func NewIntegrations(db *gorm.DB, secrets Secrets) integrationcases.Repository {
	return &Integrations{db: db, secrets: secrets}
}

func (r *Integrations) conn(ctx context.Context) *gorm.DB {
	return pnltxmanager.DBFromCtx(ctx, r.db).WithContext(ctx)
}

func (r *Integrations) GetTelegram(ctx context.Context) (*integration.Telegram, error) {
	return r.getTelegram(r.conn(ctx))
}

func (r *Integrations) GetTelegramForUpdate(ctx context.Context) (*integration.Telegram, error) {
	return r.getTelegram(r.conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}))
}

func (r *Integrations) getTelegram(db *gorm.DB) (*integration.Telegram, error) {
	var record integrationRecord
	err := db.First(&record, "kind = ?", integration.KindTelegram).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	token, err := r.secrets.Decrypt(record.Token, telegramTokenContext)
	if err != nil {
		return nil, err
	}
	channelID, err := r.secrets.Decrypt(record.ChannelID, telegramChannelContext)
	if err != nil {
		return nil, err
	}
	return &integration.Telegram{
		Token:     token,
		ChannelID: channelID,
		Version:   record.Version,
		UpdatedAt: record.UpdatedAt,
		UpdatedBy: integration.Actor{ID: record.UpdatedByID, Name: record.UpdatedByName},
	}, nil
}

func (r *Integrations) SaveTelegram(ctx context.Context, t *integration.Telegram) error {
	token, err := r.secrets.Encrypt(t.Token, telegramTokenContext)
	if err != nil {
		return err
	}
	channelID, err := r.secrets.Encrypt(t.ChannelID, telegramChannelContext)
	if err != nil {
		return err
	}
	// Upsert: первое подключение из двух вкладок сразу не упадёт на
	// уникальности ключа.
	return r.conn(ctx).Clauses(clause.OnConflict{UpdateAll: true}).Create(&integrationRecord{
		Kind:          integration.KindTelegram,
		Token:         token,
		ChannelID:     channelID,
		Version:       t.Version,
		UpdatedAt:     t.UpdatedAt,
		UpdatedByID:   t.UpdatedBy.ID,
		UpdatedByName: t.UpdatedBy.Name,
	}).Error
}

func (r *Integrations) DeleteTelegram(ctx context.Context) error {
	return r.conn(ctx).Delete(&integrationRecord{}, "kind = ?", integration.KindTelegram).Error
}

// IntegrationEvents пишет integration.updated в тот же outbox, что и посты:
// бот читает один топик и узнаёт о смене настроек по порядку с постами.
type IntegrationEvents struct {
	db    *gorm.DB
	topic string
}

func NewIntegrationEvents(db *gorm.DB, topic string) integrationcases.Events {
	return &IntegrationEvents{db: db, topic: topic}
}

func (e *IntegrationEvents) EnqueueIntegration(ctx context.Context, kind string, version uint, configured bool) error {
	body, err := json.Marshal(pnlevents.NewIntegrationEvent(pnlevents.IntegrationPayload{
		Kind: kind, Version: version, Configured: configured,
	}))
	if err != nil {
		return err
	}
	return pnltxmanager.DBFromCtx(ctx, e.db).Create(&outboxRecord{
		Topic:     e.topic,
		Key:       "integration:" + kind,
		EventType: pnlevents.IntegrationUpdated,
		SourceID:  kind,
		Payload:   body,
	}).Error
}
