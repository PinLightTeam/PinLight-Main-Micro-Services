package postgres

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/outbox"
)

type OutboxStore struct {
	db *gorm.DB
}

func NewOutboxStore(db *gorm.DB) *OutboxStore {
	return &OutboxStore{db: db}
}

// Drain держит выбранные строки под SKIP LOCKED до отметки: вторая реплика
// admin-service возьмёт другие события, а не отправит те же повторно.
func (s *OutboxStore) Drain(ctx context.Context, limit int, send func(outbox.Message) error) (int, error) {
	sent := 0
	var sendErr error
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var records []outboxRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("sent_at IS NULL").
			Order("id").
			Limit(limit).
			Find(&records).Error
		if err != nil {
			return err
		}

		ids := make([]uint64, 0, len(records))
		for _, r := range records {
			sendErr = send(outbox.Message{
				Topic:     r.Topic,
				Key:       r.Key,
				EventType: r.EventType,
				UserID:    r.UserID,
				SourceID:  r.SourceID,
				Payload:   r.Payload,
				CreatedAt: r.CreatedAt,
			})
			if sendErr != nil {
				break
			}
			ids = append(ids, r.ID)
		}

		// Отправленные отмечаем даже при ошибке на середине пачки: иначе
		// они ушли бы в шину второй раз.
		if len(ids) > 0 {
			err := tx.Model(&outboxRecord{}).Where("id IN ?", ids).Update("sent_at", time.Now().UTC()).Error
			if err != nil {
				return err
			}
		}
		sent = len(ids)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return sent, sendErr
}

func (s *OutboxStore) Cleanup(ctx context.Context, before time.Time) error {
	return s.db.WithContext(ctx).Where("sent_at IS NOT NULL AND sent_at < ?", before).Delete(&outboxRecord{}).Error
}
