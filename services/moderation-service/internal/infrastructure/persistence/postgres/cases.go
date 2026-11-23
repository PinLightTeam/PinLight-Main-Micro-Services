package postgres

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type PgCasesRepository struct {
	db *gorm.DB

	logger *zap.Logger
}

func NewPgCasesRepository(db *gorm.DB, log *zap.Logger) cases.Repository {
	return &PgCasesRepository{
		db:     db,
		logger: log,
	}
}

func (r *PgCasesRepository) Create(ctx context.Context, obj *cases.Model) error {
	r.logger.Info("start create moderation case")
	err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(obj).Error
	if err != nil {
		r.logger.Error("create moderation case", zap.Error(err))
		return cases.ErrCaseDatabase("create", err)
	}
	return nil
}

func (r *PgCasesRepository) GetByID(ctx context.Context, id uint) (*cases.Model, error) {
	var obj cases.Model
	err := r.db.WithContext(ctx).First(&obj, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, cases.ErrCaseNotFound(id)
		}
		r.logger.Error("get moderation case", zap.Uint("id", id), zap.Error(err))
		return nil, cases.ErrCaseDatabase("get", err)
	}
	return &obj, nil
}

func (r *PgCasesRepository) GetList(ctx context.Context, filter cases.Filter) ([]cases.Model, int64, error) {
	query := r.db.WithContext(ctx).Model(&cases.Model{})
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.EntityType != nil && *filter.EntityType != "" {
		query = query.Where("entity_type = ?", *filter.EntityType)
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		r.logger.Error("count moderation cases", zap.Error(err))
		return nil, 0, cases.ErrCaseDatabase("list", err)
	}

	var records []cases.Model
	err := query.Session(&gorm.Session{}).
		Order("created_at ASC").
		Limit(filter.Pagination.Limit()).
		Offset(filter.Pagination.Offset()).
		Find(&records).Error
	if err != nil {
		r.logger.Error("list moderation cases", zap.Error(err))
		return nil, 0, cases.ErrCaseDatabase("list", err)
	}
	return records, total, nil
}

func (r *PgCasesRepository) Update(ctx context.Context, obj *cases.Model) error {
	if obj == nil {
		return cases.ErrCaseRequired()
	}

	result := r.db.WithContext(ctx).
		Model(&cases.Model{}).
		Where("id = ?", obj.ID).
		Updates(map[string]interface{}{
			"entity_type":  obj.EntityType,
			"entity_id":    obj.EntityID,
			"author_id":    obj.AuthorID,
			"snapshot":     obj.Snapshot,
			"status":       obj.Status,
			"type":         obj.Type,
			"moderator_id": obj.ModeratorID,
			"verdict":      obj.Verdict,
		})
	if result.Error != nil {
		r.logger.Error("update moderation case", zap.Uint("id", obj.ID), zap.Error(result.Error))
		return cases.ErrCaseDatabase("update", result.Error)
	}
	if result.RowsAffected == 0 {
		return cases.ErrCaseNotFound(obj.ID)
	}
	return nil
}

func (r *PgCasesRepository) Review(ctx context.Context, id uint, status cases.Status, moderatorID uint, verdict string) error {
	query := r.db.WithContext(ctx).Model(&cases.Model{}).Where("id = ?", id)
	// Решать может только взявший тикет модератор либо любой — пока тикет новый.
	query = query.Where(
		"status = ? OR (status = ? AND (moderator_id = ? OR moderator_id IS NULL))",
		cases.New, cases.Pending, moderatorID,
	)

	result := query.Updates(map[string]interface{}{
		"status":       status,
		"moderator_id": moderatorID,
		"type":         cases.Moderator,
		"verdict":      verdict,
		"updated_at":   time.Now().UTC(),
	})
	if result.Error != nil {
		r.logger.Error("review moderation case", zap.Uint("id", id), zap.Error(result.Error))
		return cases.ErrCaseDatabase("review", result.Error)
	}
	if result.RowsAffected == 0 {
		obj, err := r.GetByID(ctx, id)
		if err != nil {
			return err
		}
		return cases.ErrCaseAlreadyReviewed(id, obj.Status)
	}
	return nil
}

func (r *PgCasesRepository) Reject(ctx context.Context, id uint, moderatorID uint, verdict string, deactivate func(*cases.Model) error) (*cases.Model, error) {
	var obj cases.Model
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&obj, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return cases.ErrCaseNotFound(id)
			}
			return cases.ErrCaseDatabase("lock", err)
		}
		if obj.Status != cases.New && obj.Status != cases.Pending {
			return cases.ErrCaseAlreadyReviewed(id, obj.Status)
		}
		if obj.Status == cases.Pending && obj.ModeratorID != nil && *obj.ModeratorID != moderatorID {
			return cases.ErrCaseAlreadyReviewed(id, obj.Status)
		}
		if err := deactivate(&obj); err != nil {
			return err
		}
		if err := tx.Model(&obj).Updates(map[string]interface{}{
			"status": cases.Rejected, "moderator_id": moderatorID,
			"type": cases.Moderator, "updated_at": time.Now().UTC(),
			"verdict": verdict, "notification_pending": true,
		}).Error; err != nil {
			return cases.ErrCaseDatabase("reject", err)
		}
		obj.Status, obj.ModeratorID, obj.Type = cases.Rejected, &moderatorID, cases.Moderator
		obj.Verdict = verdict
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *PgCasesRepository) Assign(ctx context.Context, id uint, moderatorID uint, expectedModeratorID *uint) error {
	query := r.db.WithContext(ctx).Model(&cases.Model{}).
		Where("id = ? AND status IN ?", id, []cases.Status{cases.New, cases.Pending})
	if expectedModeratorID == nil {
		query = query.Where("moderator_id IS NULL")
	} else {
		query = query.Where("moderator_id = ?", *expectedModeratorID)
	}
	result := query.Updates(map[string]interface{}{
		"status":       cases.Pending,
		"moderator_id": moderatorID,
		"type":         cases.Moderator,
		"updated_at":   time.Now().UTC(),
	})
	if result.Error != nil {
		r.logger.Error("assign moderation case", zap.Uint("id", id), zap.Error(result.Error))
		return cases.ErrCaseDatabase("assign", result.Error)
	}
	if result.RowsAffected == 0 {
		obj, err := r.GetByID(ctx, id)
		if err != nil {
			return err
		}
		return cases.ErrCaseAlreadyReviewed(id, obj.Status)
	}
	return nil
}

func (r *PgCasesRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&cases.Model{}, id)
	if result.Error != nil {
		r.logger.Error("delete moderation case", zap.Uint("id", id), zap.Error(result.Error))
		return cases.ErrCaseDatabase("delete", result.Error)
	}
	if result.RowsAffected == 0 {
		return cases.ErrCaseNotFound(id)
	}
	return nil
}
