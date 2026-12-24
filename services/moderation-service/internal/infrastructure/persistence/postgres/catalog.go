package postgres

import (
	"context"
	"errors"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *QueueRepository) GetReportReason(ctx context.Context, id uint) (*cases.ReportReason, error) {
	var item cases.ReportReason
	if err := r.db.WithContext(ctx).Where("id = ? AND active = ?", id, true).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pnlapperror.NewNotFoundErrorByID("report reason", id)
		}
		return nil, cases.ErrCaseDatabase("get report reason", err)
	}
	return &item, nil
}

func (r *QueueRepository) UpdateReportReason(ctx context.Context, id uint, title string) (*cases.ReportReason, error) {
	var item cases.ReportReason
	result := r.db.WithContext(ctx).Model(&item).Clauses(clause.Returning{}).Where("id = ? AND active = ?", id, true).Update("title", title)
	if result.Error != nil {
		return nil, cases.ErrCaseDatabase("update report reason", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, pnlapperror.NewNotFoundErrorByID("report reason", id)
	}
	return &item, nil
}

func (r *QueueRepository) DeleteReportReason(ctx context.Context, id uint) error {
	// Жалобы сохраняют ссылку на причину; удаление только выключает её для новых жалоб.
	result := r.db.WithContext(ctx).Model(&cases.ReportReason{}).Where("id = ? AND active = ?", id, true).Update("active", false)
	if result.Error != nil {
		return cases.ErrCaseDatabase("delete report reason", result.Error)
	}
	if result.RowsAffected == 0 {
		return pnlapperror.NewNotFoundErrorByID("report reason", id)
	}
	return nil
}

func (r *QueueRepository) GetVerdictTemplate(ctx context.Context, id uint) (*cases.VerdictTemplate, error) {
	var item cases.VerdictTemplate
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pnlapperror.NewNotFoundErrorByID("verdict template", id)
		}
		return nil, cases.ErrCaseDatabase("get verdict template", err)
	}
	return &item, nil
}

func (r *QueueRepository) UpdateVerdictTemplate(ctx context.Context, id uint, title, text string) (*cases.VerdictTemplate, error) {
	var item cases.VerdictTemplate
	result := r.db.WithContext(ctx).Model(&item).Clauses(clause.Returning{}).Where("id = ?", id).Updates(map[string]any{"title": title, "text": text})
	if result.Error != nil {
		return nil, cases.ErrCaseDatabase("update verdict template", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, pnlapperror.NewNotFoundErrorByID("verdict template", id)
	}
	return &item, nil
}

func (r *QueueRepository) DeleteVerdictTemplate(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&cases.VerdictTemplate{}, id)
	if result.Error != nil {
		return cases.ErrCaseDatabase("delete verdict template", result.Error)
	}
	if result.RowsAffected == 0 {
		return pnlapperror.NewNotFoundErrorByID("verdict template", id)
	}
	return nil
}
