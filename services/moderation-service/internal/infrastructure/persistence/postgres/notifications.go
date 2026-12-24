package postgres

import (
	"context"

	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotificationStore struct{ db *gorm.DB }

func NewNotificationStore(db *gorm.DB) *NotificationStore { return &NotificationStore{db: db} }

func (s *NotificationStore) Drain(ctx context.Context, send func(pnlevents.ModerationRejectedEvent) error) error {
	var sendErr error
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var records []cases.Model
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND notification_pending = true", cases.Rejected).Order("id ASC").Limit(20).Find(&records).Error; err != nil {
			return err
		}
		for _, obj := range records {
			event := pnlevents.NewModerationRejected(pnlevents.ModerationRejectedPayload{CaseID: obj.ID, EntityType: obj.EntityType, EntityID: obj.EntityID, AuthorID: obj.AuthorID, Verdict: obj.Verdict}, obj.UpdatedAt)
			if sendErr = send(event); sendErr != nil {
				break
			}
			if err := tx.Model(&obj).UpdateColumn("notification_pending", false).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return sendErr
}
