package postgres

import (
	"context"
	"errors"
	"time"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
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

func (r *QueueRepository) Report(ctx context.Context, item *cases.QueueItem, report cases.ReportInput) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var reason cases.ReportReason
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ? AND active = ?", report.ReasonID, true).First(&reason).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return pnlapperror.NewFieldValidationError("reasonId", "unknown or inactive reason", "value_error", report.ReasonID)
			}
			return err
		}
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
		result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "queue_id"}, {Name: "client_ip"}}, DoNothing: true}).Create(&cases.ReportSubmission{
			QueueID: current.ID, ClientIP: report.ClientIP, ReporterID: report.ReporterID, ReasonID: report.ReasonID, ReasonTitle: reason.Title, Description: report.Description,
		})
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
		var domain pnlapperror.DomainError
		if errors.As(err, &domain) {
			return err
		}
		return cases.ErrCaseDatabase("report", err)
	}
	return nil
}

func (r *QueueRepository) ListReportReasons(ctx context.Context) ([]cases.ReportReason, error) {
	reasons := make([]cases.ReportReason, 0)
	if err := r.db.WithContext(ctx).Where("active = ?", true).Order("id").Find(&reasons).Error; err != nil {
		return nil, cases.ErrCaseDatabase("list report reasons", err)
	}
	return reasons, nil
}

func (r *QueueRepository) CreateReportReason(ctx context.Context, item *cases.ReportReason) error {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return cases.ErrCaseDatabase("create report reason", err)
	}
	return nil
}

func (r *QueueRepository) ListReports(ctx context.Context, queueID uint, params pnlpagination.Params) (pnlpagination.Response[cases.ReportSubmission], error) {
	db := r.db.WithContext(ctx)
	var count int64
	if err := db.Model(&cases.QueueItem{}).Where("id = ?", queueID).Count(&count).Error; err != nil {
		return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseDatabase("find queue item", err)
	}
	if count == 0 {
		return pnlpagination.Response[cases.ReportSubmission]{}, pnlapperror.NewNotFoundErrorByID("moderation queue item", queueID)
	}
	const historySQL = `SELECT s.id, s.reporter_id, s.reason_id, s.description, s.created_at,
		false AS legacy, COALESCE(r.code, '') AS reason_code, COALESCE(NULLIF(s.reason_title, ''), r.title, '') AS reason_title
		FROM moderation_report_submissions s LEFT JOIN moderation_report_reasons r ON r.id = s.reason_id
		WHERE s.queue_id = ?
		UNION ALL
		SELECT 0 AS id, reporter_id, 0 AS reason_id, '' AS description, created_at,
		true AS legacy, '' AS reason_code, '' AS reason_title
		FROM moderation_reports WHERE queue_id = ?`
	if err := db.Raw("SELECT count(*) FROM ("+historySQL+") AS reports", queueID, queueID).Scan(&count).Error; err != nil {
		return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseDatabase("count reports", err)
	}
	var rows []struct {
		ID          uint
		ReporterID  *uint
		ReasonID    uint
		Description string
		CreatedAt   time.Time
		Legacy      bool
		ReasonCode  string
		ReasonTitle string
	}
	if err := db.Raw("SELECT * FROM ("+historySQL+") AS reports ORDER BY created_at DESC, legacy, id DESC, reporter_id DESC LIMIT ? OFFSET ?", queueID, queueID, params.Limit(), params.Offset()).Scan(&rows).Error; err != nil {
		return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseDatabase("list reports", err)
	}
	items := make([]cases.ReportSubmission, 0)
	for _, row := range rows {
		items = append(items, cases.ReportSubmission{ID: row.ID, ReporterID: row.ReporterID, ReasonID: row.ReasonID,
			Reason:      cases.ReportReason{ID: row.ReasonID, Code: row.ReasonCode, Title: row.ReasonTitle},
			Description: row.Description, CreatedAt: row.CreatedAt, Legacy: row.Legacy})
	}
	return pnlpagination.NewResponse(items, params, count), nil
}

func (r *QueueRepository) ListCaseReports(ctx context.Context, caseID uint, params pnlpagination.Params) (pnlpagination.Response[cases.ReportSubmission], error) {
	var obj cases.Model
	db := r.db.WithContext(ctx)
	if err := db.First(&obj, caseID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseNotFound(caseID)
		}
		return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseDatabase("find case", err)
	}
	var item cases.QueueItem
	if err := db.Where("entity_type = ? AND entity_id = ?", obj.EntityType, obj.EntityID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return pnlpagination.NewResponse([]cases.ReportSubmission{}, params, 0), nil
		}
		return pnlpagination.Response[cases.ReportSubmission]{}, cases.ErrCaseDatabase("find case queue", err)
	}
	return r.ListReports(ctx, item.ID, params)
}

func (r *QueueRepository) ListVerdictTemplates(ctx context.Context, params pnlpagination.Params) (pnlpagination.Response[cases.VerdictTemplate], error) {
	db := r.db.WithContext(ctx).Model(&cases.VerdictTemplate{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return pnlpagination.Response[cases.VerdictTemplate]{}, cases.ErrCaseDatabase("count verdict templates", err)
	}
	items := make([]cases.VerdictTemplate, 0)
	if err := db.Order("created_at DESC, id DESC").Limit(params.Limit()).Offset(params.Offset()).Find(&items).Error; err != nil {
		return pnlpagination.Response[cases.VerdictTemplate]{}, cases.ErrCaseDatabase("list verdict templates", err)
	}
	return pnlpagination.NewResponse(items, params, total), nil
}

func (r *QueueRepository) CreateVerdictTemplate(ctx context.Context, item *cases.VerdictTemplate) error {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return cases.ErrCaseDatabase("create verdict template", err)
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
				return pnlapperror.NewNotFoundErrorByID("moderation queue item", id)
			}
			return cases.ErrCaseDatabase("queue lock", err)
		}
		if item.CaseID != nil {
			return pnlapperror.NewConflictError("queue", "queue item is already taken", id)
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
