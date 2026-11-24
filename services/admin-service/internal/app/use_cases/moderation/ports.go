package moderation

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Provider — moderation-service, владелец тикетов. Источник обязательный.
type Provider interface {
	GetReportReason(context.Context, uint) (moderation.ReportReason, error)
	UpdateReportReason(context.Context, uint, string) (moderation.ReportReason, error)
	DeleteReportReason(context.Context, uint) error
	GetVerdictTemplate(context.Context, uint) (moderation.VerdictTemplate, error)
	UpdateVerdictTemplate(context.Context, uint, string, string) (moderation.VerdictTemplate, error)
	DeleteVerdictTemplate(context.Context, uint) error
	ListQueue(context.Context, moderation.ListParams) (moderation.QueuePage, error)
	TakeQueue(context.Context, uint, uint) (moderation.Case, error)
	ListReports(context.Context, uint, uint, int, int) (moderation.ReportPage, error)
	ListReportReasons(context.Context) ([]moderation.ReportReason, error)
	CreateReportReason(context.Context, string) (moderation.ReportReason, error)
	ListVerdictTemplates(context.Context, int, int) (moderation.VerdictTemplatePage, error)
	CreateVerdictTemplate(context.Context, string, string, uint) (moderation.VerdictTemplate, error)
	List(ctx context.Context, params moderation.ListParams) (moderation.Page, error)
	Get(ctx context.Context, id uint) (moderation.Case, error)
	// Assign назначает тикет модератору и отдаёт его в новом состоянии.
	Assign(ctx context.Context, id, moderatorID, assignedBy uint) (moderation.Case, error)
	Review(ctx context.Context, id, moderatorID uint, status, verdict string) (moderation.Case, error)
}
