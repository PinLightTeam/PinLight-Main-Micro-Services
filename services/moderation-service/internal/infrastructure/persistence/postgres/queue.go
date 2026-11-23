package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type QueueRepository struct{ db *gorm.DB }

func NewQueueRepository(db *gorm.DB) *QueueRepository { return &QueueRepository{db: db} }

func enqueue(db *gorm.DB, item *cases.QueueItem) error {
	return db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "entity_type"}, {Name: "entity_id"}}, DoNothing: true}).Create(item).Error
}

func (r *QueueRepository) Enqueue(ctx context.Context, item *cases.QueueItem) error {
	if err := enqueue(r.db.WithContext(ctx), item); err != nil {
		return cases.ErrCaseDatabase("enqueue", err)
	}
	return nil
}

func (r *QueueRepository) Report(ctx context.Context, item *cases.QueueItem, reporterID uint) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := enqueue(tx, item); err != nil {
			return err
		}
		var current cases.QueueItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("entity_type = ? AND entity_id = ?", item.EntityType, item.EntityID).First(&current).Error; err != nil {
			return err
		}
		var reviewed *cases.Model
		if current.CaseID != nil {
			var obj cases.Model
			if err := tx.First(&obj, *current.CaseID).Error; err != nil {
				return err
			}
			if obj.Status == cases.Rejected {
				return cases.ErrCaseAlreadyReviewed(obj.ID, obj.Status)
			}
			reviewed = &obj
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&cases.Report{QueueID: current.ID, ReporterID: reporterID})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}
		updates := map[string]any{"reports_count": gorm.Expr("reports_count + 1"), "updated_at": time.Now().UTC()}
		if reviewed == nil || reviewed.Status == cases.Confirmed {
			updates["snapshot"], updates["author_id"] = item.Snapshot, item.AuthorID
			updates["case_id"] = nil
		}
		return tx.Model(&current).Updates(updates).Error
	})
	if err != nil {
		var domain apperror.DomainError
		if errors.As(err, &domain) {
			return err
		}
		return cases.ErrCaseDatabase("report", err)
	}
	return nil
}

func (r *QueueRepository) ListQueue(ctx context.Context, filter cases.Filter) ([]cases.QueueItem, int64, error) {
	query := r.db.WithContext(ctx).Model(&cases.QueueItem{}).Where("case_id IS NULL")
	if filter.EntityType != nil {
		query = query.Where("entity_type = ?", *filter.EntityType)
	}
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, cases.ErrCaseDatabase("queue count", err)
	}
	items := make([]cases.QueueItem, 0)
	err := query.Order("reports_count DESC, created_at ASC, id ASC").Limit(filter.Pagination.Limit()).Offset(filter.Pagination.Offset()).Find(&items).Error
	if err != nil {
		return nil, 0, cases.ErrCaseDatabase("queue list", err)
	}
	return items, total, nil
}

func (r *QueueRepository) Take(ctx context.Context, id, moderatorID uint) (*cases.Model, error) {
	var obj cases.Model
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item cases.QueueItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.NewNotFoundErrorByID("moderation queue item", id)
			}
			return cases.ErrCaseDatabase("queue lock", err)
		}
		if item.CaseID != nil {
			return apperror.NewConflictError("queue", "queue item is already taken", id)
		}
		obj = cases.Model{EntityType: item.EntityType, EntityID: item.EntityID, AuthorID: item.AuthorID, Snapshot: item.Snapshot, Status: cases.Pending, Type: cases.Moderator, ModeratorID: &moderatorID}
		if err := tx.Create(&obj).Error; err != nil {
			return cases.ErrCaseDatabase("take", err)
		}
		if err := tx.Model(&item).Update("case_id", obj.ID).Error; err != nil {
			return cases.ErrCaseDatabase("take", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &obj, nil
}
