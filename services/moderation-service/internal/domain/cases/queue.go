package cases

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/pagination"
	"gorm.io/datatypes"
)

// QueueItem is intake for automated checks and subsequent manual review, not a case.
type QueueItem struct {
	ID           uint `gorm:"primaryKey"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	EntityType   string `gorm:"uniqueIndex:idx_moderation_queue_entity;not null"`
	EntityID     uint   `gorm:"uniqueIndex:idx_moderation_queue_entity;not null"`
	AuthorID     uint
	Snapshot     datatypes.JSON `gorm:"type:jsonb"`
	ReportsCount int64          `gorm:"not null;default:0;index:idx_moderation_queue_priority,sort:desc"`
	CaseID       *uint          `gorm:"index"`
}

func (QueueItem) TableName() string { return "moderation_queue" }

type Report struct {
	QueueID    uint `gorm:"primaryKey"`
	ReporterID uint `gorm:"primaryKey"`
	CreatedAt  time.Time
}

func (Report) TableName() string { return "moderation_reports" }

type QueueRepository interface {
	Enqueue(ctx context.Context, item *QueueItem) error
	Report(ctx context.Context, item *QueueItem, reporterID uint) error
	ListQueue(ctx context.Context, filter Filter) ([]QueueItem, int64, error)
	Take(ctx context.Context, id, moderatorID uint) (*Model, error)
}

type ContentReader interface {
	Get(ctx context.Context, entityType string, entityID uint) (authorID uint, snapshot any, err error)
}

type QueueService struct {
	repo    QueueRepository
	content ContentReader
	access  AccessGateway
}

func NewQueueService(repo QueueRepository, content ContentReader, access AccessGateway) *QueueService {
	return &QueueService{repo: repo, content: content, access: access}
}

func validateEntity(entityType string, id uint) error {
	if entityType != EntityMark && entityType != EntityComment {
		return ErrCaseEntityUnsupported(entityType)
	}
	if id == 0 || uint64(id) > math.MaxUint32 {
		return apperror.NewFieldValidationError("entityId", "must be a positive uint32", "value_error", id)
	}
	return nil
}

func (s *QueueService) Enqueue(ctx context.Context, params CreateCaseParams) (*QueueItem, error) {
	if err := validateEntity(params.EntityType, params.EntityID); err != nil {
		return nil, err
	}
	if params.AuthorID == 0 {
		return nil, apperror.NewRequiredError("authorId")
	}
	raw, err := json.Marshal(params.Snapshot)
	if err != nil {
		return nil, ErrCaseSnapshotInvalid()
	}
	item := &QueueItem{EntityType: params.EntityType, EntityID: params.EntityID, AuthorID: params.AuthorID, Snapshot: raw}
	if err := s.repo.Enqueue(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *QueueService) Report(ctx context.Context, entityType string, entityID, reporterID uint) error {
	if err := validateEntity(entityType, entityID); err != nil {
		return err
	}
	if reporterID == 0 {
		return apperror.NewForbiddenError("reporter identity is required")
	}
	authorID, snapshot, err := s.content.Get(ctx, entityType, entityID)
	if err != nil {
		return err
	}
	if authorID == 0 {
		return ErrContentUnavailable(entityType, errors.New("content author is missing"))
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return ErrCaseSnapshotInvalid()
	}
	return s.repo.Report(ctx, &QueueItem{EntityType: entityType, EntityID: entityID, AuthorID: authorID, Snapshot: raw}, reporterID)
}

func (s *QueueService) ListQueue(ctx context.Context, params GetCasesParams) (pagination.Response[QueueItem], error) {
	if params.EntityType != nil && *params.EntityType != EntityMark && *params.EntityType != EntityComment {
		return pagination.Response[QueueItem]{}, ErrCaseEntityUnsupported(*params.EntityType)
	}
	params.Pagination.Defaults()
	items, total, err := s.repo.ListQueue(ctx, Filter{Pagination: params.Pagination, EntityType: params.EntityType})
	if err != nil {
		return pagination.Response[QueueItem]{}, err
	}
	return pagination.NewResponse(items, params.Pagination, total), nil
}

func (s *QueueService) Take(ctx context.Context, id, moderatorID uint) (*Model, error) {
	if moderatorID == 0 {
		return nil, ErrCaseModeratorRequired()
	}
	if s.access == nil {
		return nil, ErrAccessUnavailable(errors.New("auth-service client is not configured"))
	}
	ok, err := s.access.IsModerator(ctx, moderatorID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrModeratorRequired()
	}
	return s.repo.Take(ctx, id, moderatorID)
}
