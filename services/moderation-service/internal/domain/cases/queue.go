package cases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"time"
	"unicode/utf8"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"github.com/google/uuid"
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

type ReportReason struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Code   string `json:"code" gorm:"uniqueIndex;not null"`
	Title  string `json:"title" gorm:"not null"`
	Active bool   `json:"-" gorm:"not null"`
}

func (ReportReason) TableName() string { return "moderation_report_reasons" }

type ReportSubmission struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	QueueID     uint         `json:"-" gorm:"not null;uniqueIndex:idx_report_queue_ip"`
	ClientIP    string       `json:"-" gorm:"type:inet;not null;uniqueIndex:idx_report_queue_ip"`
	ReporterID  *uint        `json:"reporterId" gorm:"index"`
	ReasonID    uint         `json:"reasonId" gorm:"not null"`
	ReasonTitle string       `json:"-" gorm:"not null;default:''"`
	Reason      ReportReason `json:"reason" gorm:"foreignKey:ReasonID"`
	Description string       `json:"description" gorm:"type:text;not null"`
	CreatedAt   time.Time    `json:"createdAt"`
	Legacy      bool         `json:"legacy" gorm:"-"`
}

func (ReportSubmission) TableName() string { return "moderation_report_submissions" }

type ReportInput struct {
	EntityType  string
	EntityID    uint
	ClientIP    string
	ReporterID  *uint
	ReasonID    uint
	Description string
}

type VerdictTemplate struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null;size:120"`
	Text      string    `json:"text" gorm:"not null;type:text"`
	CreatedBy uint      `json:"createdBy" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt"`
}

func (VerdictTemplate) TableName() string { return "moderation_verdict_templates" }

type QueueRepository interface {
	GetReportReason(context.Context, uint) (*ReportReason, error)
	UpdateReportReason(context.Context, uint, string) (*ReportReason, error)
	DeleteReportReason(context.Context, uint) error
	GetVerdictTemplate(context.Context, uint) (*VerdictTemplate, error)
	UpdateVerdictTemplate(context.Context, uint, string, string) (*VerdictTemplate, error)
	DeleteVerdictTemplate(context.Context, uint) error
	Enqueue(ctx context.Context, item *QueueItem) error
	Report(ctx context.Context, item *QueueItem, report ReportInput) error
	ListReportReasons(ctx context.Context) ([]ReportReason, error)
	CreateReportReason(ctx context.Context, item *ReportReason) error
	ListReports(ctx context.Context, queueID uint, params pnlpagination.Params) (pnlpagination.Response[ReportSubmission], error)
	ListCaseReports(ctx context.Context, caseID uint, params pnlpagination.Params) (pnlpagination.Response[ReportSubmission], error)
	ListVerdictTemplates(ctx context.Context, params pnlpagination.Params) (pnlpagination.Response[VerdictTemplate], error)
	CreateVerdictTemplate(ctx context.Context, item *VerdictTemplate) error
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
		return pnlapperror.NewFieldValidationError("entityId", "must be a positive uint32", "value_error", id)
	}
	return nil
}

func (s *QueueService) Enqueue(ctx context.Context, params CreateCaseParams) (*QueueItem, error) {
	if err := validateEntity(params.EntityType, params.EntityID); err != nil {
		return nil, err
	}
	if params.AuthorID == 0 {
		return nil, pnlapperror.NewRequiredError("authorId")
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

func (s *QueueService) Report(ctx context.Context, report ReportInput) error {
	if err := validateEntity(report.EntityType, report.EntityID); err != nil {
		return err
	}
	ip := net.ParseIP(report.ClientIP)
	if ip == nil {
		return pnlapperror.NewFieldValidationError("clientIp", "valid client IP is required", "value_error", nil)
	}
	report.ClientIP = ip.String()
	if report.ReasonID == 0 {
		return pnlapperror.NewRequiredError("reasonId")
	}
	report.Description = strings.TrimSpace(report.Description)
	if utf8.RuneCountInString(report.Description) > 2000 {
		return pnlapperror.NewFieldValidationError("description", "must not exceed 2000 characters", "value_error", nil)
	}
	authorID, snapshot, err := s.content.Get(ctx, report.EntityType, report.EntityID)
	if err != nil {
		return err
	}
	if authorID == 0 {
		return ErrContentUnavailable(report.EntityType, errors.New("content author is missing"))
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return ErrCaseSnapshotInvalid()
	}
	return s.repo.Report(ctx, &QueueItem{EntityType: report.EntityType, EntityID: report.EntityID, AuthorID: authorID, Snapshot: raw}, report)
}

func (s *QueueService) ListReportReasons(ctx context.Context) ([]ReportReason, error) {
	return s.repo.ListReportReasons(ctx)
}

func (s *QueueService) CreateReportReason(ctx context.Context, title string) (*ReportReason, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return nil, pnlapperror.NewFieldValidationError("title", "must contain 1 to 120 characters", "value_error", nil)
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("generate report reason code: %w", err)
	}
	item := &ReportReason{Code: "custom_" + id.String(), Title: title, Active: true}
	if err := s.repo.CreateReportReason(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *QueueService) ListReports(ctx context.Context, queueID uint, params pnlpagination.Params) (pnlpagination.Response[ReportSubmission], error) {
	params.Defaults()
	return s.repo.ListReports(ctx, queueID, params)
}

func (s *QueueService) ListCaseReports(ctx context.Context, caseID uint, params pnlpagination.Params) (pnlpagination.Response[ReportSubmission], error) {
	params.Defaults()
	return s.repo.ListCaseReports(ctx, caseID, params)
}

func (s *QueueService) ListVerdictTemplates(ctx context.Context, params pnlpagination.Params) (pnlpagination.Response[VerdictTemplate], error) {
	params.Defaults()
	return s.repo.ListVerdictTemplates(ctx, params)
}

func (s *QueueService) CreateVerdictTemplate(ctx context.Context, title, text string, createdBy uint) (*VerdictTemplate, error) {
	title, text = strings.TrimSpace(title), strings.TrimSpace(text)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return nil, pnlapperror.NewFieldValidationError("title", "must contain 1 to 120 characters", "value_error", nil)
	}
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return nil, pnlapperror.NewFieldValidationError("text", "must contain 1 to 2000 characters", "value_error", nil)
	}
	if createdBy == 0 {
		return nil, pnlapperror.NewRequiredError("createdBy")
	}
	item := &VerdictTemplate{Title: title, Text: text, CreatedBy: createdBy}
	if err := s.repo.CreateVerdictTemplate(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *QueueService) ListQueue(ctx context.Context, params GetCasesParams) (pnlpagination.Response[QueueItem], error) {
	if params.EntityType != nil && *params.EntityType != EntityMark && *params.EntityType != EntityComment {
		return pnlpagination.Response[QueueItem]{}, ErrCaseEntityUnsupported(*params.EntityType)
	}
	params.Pagination.Defaults()
	items, total, err := s.repo.ListQueue(ctx, Filter{Pagination: params.Pagination, EntityType: params.EntityType})
	if err != nil {
		return pnlpagination.Response[QueueItem]{}, err
	}
	return pnlpagination.NewResponse(items, params.Pagination, total), nil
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
