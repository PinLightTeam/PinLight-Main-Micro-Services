// Package moderationadmin — клиент тикетов moderation-service
// для admin-service.
package moderationadmin

import (
	"context"
	"errors"
	"strings"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Cases адаптирует общий клиент к порту use case.
type Cases struct {
	client *pnlclient.Client
}

func NewCases(c *pnlclient.Client) *Cases {
	return &Cases{client: c}
}

func (c *Cases) ListQueue(ctx context.Context, params moderation.ListParams) (moderation.QueuePage, error) {
	page, err := c.client.ListQueue(ctx, pnlclient.ListParams{Page: params.Page, PageSize: params.PageSize, EntityType: params.EntityType})
	if err != nil {
		return moderation.QueuePage{}, wrapErr(err, 0, 0)
	}
	items := make([]moderation.QueueItem, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, moderation.QueueItem{ID: item.ID, EntityType: item.EntityType, EntityID: item.EntityID, AuthorID: item.AuthorID, Snapshot: item.Snapshot, ReportsCount: item.ReportsCount, CreatedAt: item.CreatedAt})
	}
	return moderation.QueuePage{Items: items, Total: page.Total, Page: page.Page, PageSize: page.PageSize}, nil
}

func (c *Cases) TakeQueue(ctx context.Context, id, moderatorID uint) (moderation.Case, error) {
	item, err := c.client.TakeQueue(ctx, id, moderatorID)
	if err != nil {
		return moderation.Case{}, wrapErr(err, id, moderatorID)
	}
	return toDomain(item), nil
}

func (c *Cases) ListReports(ctx context.Context, queueID, caseID uint, page, pageSize int) (moderation.ReportPage, error) {
	result, err := c.client.ListReports(ctx, queueID, caseID, page, pageSize)
	if err != nil {
		return moderation.ReportPage{}, wrapErr(err, queueID+caseID, 0)
	}
	items := make([]moderation.Report, 0, len(result.Items))
	for _, report := range result.Items {
		item := moderation.Report{ID: report.ID, ReasonID: report.ReasonID, ReasonTitle: report.ReasonTitle, Description: report.Description, CreatedAt: report.CreatedAt, Legacy: report.Legacy}
		if report.ReporterID != 0 {
			id := report.ReporterID
			item.ReporterID = &id
		}
		items = append(items, item)
	}
	return moderation.ReportPage{Items: items, Total: result.Total, Page: result.Page, PageSize: result.PageSize}, nil
}

func (c *Cases) ListReportReasons(ctx context.Context) ([]moderation.ReportReason, error) {
	result, err := c.client.ListReportReasons(ctx)
	if err != nil {
		return nil, wrapErr(err, 0, 0)
	}
	items := make([]moderation.ReportReason, 0, len(result))
	for _, item := range result {
		items = append(items, moderation.ReportReason{ID: item.ID, Code: item.Code, Title: item.Title})
	}
	return items, nil
}

func (c *Cases) CreateReportReason(ctx context.Context, title string) (moderation.ReportReason, error) {
	item, err := c.client.CreateReportReason(ctx, title)
	if err != nil {
		if errors.Is(err, pnlclient.ErrInvalidRequest) {
			return moderation.ReportReason{}, pnlapperror.NewFieldValidationError("title", detail(err, pnlclient.ErrInvalidRequest), "value_error", nil)
		}
		return moderation.ReportReason{}, wrapErr(err, 0, 0)
	}
	return moderation.ReportReason{ID: item.ID, Code: item.Code, Title: item.Title}, nil
}

func (c *Cases) ListVerdictTemplates(ctx context.Context, page, pageSize int) (moderation.VerdictTemplatePage, error) {
	result, err := c.client.ListVerdictTemplates(ctx, page, pageSize)
	if err != nil {
		return moderation.VerdictTemplatePage{}, wrapErr(err, 0, 0)
	}
	items := make([]moderation.VerdictTemplate, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, moderation.VerdictTemplate{ID: item.ID, Title: item.Title, Text: item.Text, CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt})
	}
	return moderation.VerdictTemplatePage{Items: items, Total: result.Total, Page: result.Page, PageSize: result.PageSize}, nil
}

func (c *Cases) CreateVerdictTemplate(ctx context.Context, title, text string, actor uint) (moderation.VerdictTemplate, error) {
	item, err := c.client.CreateVerdictTemplate(ctx, title, text, actor)
	if err != nil {
		if errors.Is(err, pnlclient.ErrInvalidRequest) {
			return moderation.VerdictTemplate{}, pnlapperror.NewFieldValidationError("template", detail(err, pnlclient.ErrInvalidRequest), "value_error", nil)
		}
		return moderation.VerdictTemplate{}, wrapErr(err, 0, 0)
	}
	return moderation.VerdictTemplate{ID: item.ID, Title: item.Title, Text: item.Text, CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt}, nil
}

func (c *Cases) List(ctx context.Context, params moderation.ListParams) (moderation.Page, error) {
	page, err := c.client.ListCases(ctx, pnlclient.ListParams{
		Page:       params.Page,
		PageSize:   params.PageSize,
		Status:     params.Status,
		EntityType: params.EntityType,
	})
	if err != nil {
		return moderation.Page{}, wrapErr(err, 0, 0)
	}

	items := make([]moderation.Case, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toDomain(item))
	}
	return moderation.Page{
		Items:    items,
		Total:    page.Total,
		Page:     page.Page,
		PageSize: page.PageSize,
	}, nil
}

func (c *Cases) Get(ctx context.Context, id uint) (moderation.Case, error) {
	item, err := c.client.GetCase(ctx, id)
	if err != nil {
		return moderation.Case{}, wrapErr(err, id, 0)
	}
	return toDomain(item), nil
}

func (c *Cases) Assign(ctx context.Context, id, moderatorID, assignedBy uint) (moderation.Case, error) {
	item, err := c.client.AssignCase(ctx, id, moderatorID, assignedBy)
	if err != nil {
		return moderation.Case{}, wrapErr(err, id, moderatorID)
	}

	return toDomain(item), nil
}

func (c *Cases) Review(ctx context.Context, id, moderatorID uint, status, verdict string) (moderation.Case, error) {
	item, err := c.client.ReviewCase(ctx, id, moderatorID, status, verdict)
	if err != nil {
		if errors.Is(err, pnlclient.ErrInvalidRequest) {
			return moderation.Case{}, pnlapperror.NewFieldValidationError("case", detail(err, pnlclient.ErrInvalidRequest), "value_error", id)
		}
		return moderation.Case{}, wrapErr(err, id, moderatorID)
	}
	return toDomain(item), nil
}

func toDomain(src pnlclient.Case) moderation.Case {
	return moderation.Case{
		ID:          src.ID,
		EntityType:  src.EntityType,
		EntityID:    src.EntityID,
		AuthorID:    src.AuthorID,
		Snapshot:    src.Snapshot,
		Status:      src.Status,
		Type:        src.Type,
		ModeratorID: src.ModeratorID,
		CreatedAt:   src.CreatedAt,
		UpdatedAt:   src.UpdatedAt,
		Verdict:     src.Verdict,
	}
}

// wrapErr переводит ошибки клиента в доменные: по ним транспорт выбирает HTTP-код.
func wrapErr(err error, id, moderatorID uint) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pnlclient.ErrCaseNotFound):
		return moderation.ErrNotFound(id)
	case errors.Is(err, pnlclient.ErrCaseConflict):
		return moderation.ErrConflict(id, detail(err, pnlclient.ErrCaseConflict))
	case errors.Is(err, pnlclient.ErrInvalidRequest):
		return moderation.ErrInvalidAssignee(moderatorID, detail(err, pnlclient.ErrInvalidRequest))
	case errors.Is(err, pnlclient.ErrForbidden):
		return pnlapperror.NewForbiddenError(detail(err, pnlclient.ErrForbidden))
	case errors.Is(err, pnlclient.ErrServiceUnavailable):
		return moderation.ErrModerationUnavailable(err)
	default:
		return err
	}
}

func detail(err, sentinel error) string {
	message := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if message == "" {
		return sentinel.Error()
	}
	return message
}
