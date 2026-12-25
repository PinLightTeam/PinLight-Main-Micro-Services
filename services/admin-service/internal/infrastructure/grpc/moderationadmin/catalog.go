package moderationadmin

import (
	"context"
	"errors"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlclient "github.com/PinLightTeam/pnl-pkg/grpcclients/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

func catalogError(err error, resource string, id uint) error {
	if errors.Is(err, pnlclient.ErrCaseNotFound) {
		return pnlapperror.NewNotFoundErrorByID(resource, id)
	}
	if errors.Is(err, pnlclient.ErrInvalidRequest) {
		return pnlapperror.NewFieldValidationError("catalog", detail(err, pnlclient.ErrInvalidRequest), "value_error", nil)
	}
	return wrapErr(err, id, 0)
}

func (c *Cases) GetReportReason(ctx context.Context, id uint) (moderation.ReportReason, error) {
	item, err := c.client.GetReportReason(ctx, id)
	if err != nil {
		return moderation.ReportReason{}, catalogError(err, "report reason", id)
	}
	return moderation.ReportReason{ID: item.ID, Code: item.Code, Title: item.Title}, nil
}
func (c *Cases) UpdateReportReason(ctx context.Context, id uint, title string) (moderation.ReportReason, error) {
	item, err := c.client.UpdateReportReason(ctx, id, title)
	if err != nil {
		return moderation.ReportReason{}, catalogError(err, "report reason", id)
	}
	return moderation.ReportReason{ID: item.ID, Code: item.Code, Title: item.Title}, nil
}
func (c *Cases) DeleteReportReason(ctx context.Context, id uint) error {
	return catalogError(c.client.DeleteReportReason(ctx, id), "report reason", id)
}
func (c *Cases) GetVerdictTemplate(ctx context.Context, id uint) (moderation.VerdictTemplate, error) {
	item, err := c.client.GetVerdictTemplate(ctx, id)
	if err != nil {
		return moderation.VerdictTemplate{}, catalogError(err, "verdict template", id)
	}
	return moderation.VerdictTemplate{ID: item.ID, Title: item.Title, Text: item.Text, CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt}, nil
}
func (c *Cases) UpdateVerdictTemplate(ctx context.Context, id uint, title, text string) (moderation.VerdictTemplate, error) {
	item, err := c.client.UpdateVerdictTemplate(ctx, id, title, text)
	if err != nil {
		return moderation.VerdictTemplate{}, catalogError(err, "verdict template", id)
	}
	return moderation.VerdictTemplate{ID: item.ID, Title: item.Title, Text: item.Text, CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt}, nil
}
func (c *Cases) DeleteVerdictTemplate(ctx context.Context, id uint) error {
	return catalogError(c.client.DeleteVerdictTemplate(ctx, id), "verdict template", id)
}
