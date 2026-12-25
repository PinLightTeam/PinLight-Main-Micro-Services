package cases

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

func validateCatalogID(id uint) error {
	if id == 0 || uint64(id) > math.MaxUint32 {
		return pnlapperror.NewFieldValidationError("id", "must be a positive uint32", "value_error", id)
	}
	return nil
}

func (s *QueueService) GetReportReason(ctx context.Context, id uint) (*ReportReason, error) {
	if err := validateCatalogID(id); err != nil {
		return nil, err
	}
	return s.repo.GetReportReason(ctx, id)
}

func (s *QueueService) UpdateReportReason(ctx context.Context, id uint, title string) (*ReportReason, error) {
	if err := validateCatalogID(id); err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return nil, pnlapperror.NewFieldValidationError("title", "must contain 1 to 120 characters", "value_error", nil)
	}
	return s.repo.UpdateReportReason(ctx, id, title)
}

func (s *QueueService) DeleteReportReason(ctx context.Context, id uint) error {
	if err := validateCatalogID(id); err != nil {
		return err
	}
	return s.repo.DeleteReportReason(ctx, id)
}

func (s *QueueService) GetVerdictTemplate(ctx context.Context, id uint) (*VerdictTemplate, error) {
	if err := validateCatalogID(id); err != nil {
		return nil, err
	}
	return s.repo.GetVerdictTemplate(ctx, id)
}

func (s *QueueService) UpdateVerdictTemplate(ctx context.Context, id uint, title, text string) (*VerdictTemplate, error) {
	if err := validateCatalogID(id); err != nil {
		return nil, err
	}
	title, text = strings.TrimSpace(title), strings.TrimSpace(text)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return nil, pnlapperror.NewFieldValidationError("title", "must contain 1 to 120 characters", "value_error", nil)
	}
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return nil, pnlapperror.NewFieldValidationError("text", "must contain 1 to 2000 characters", "value_error", nil)
	}
	return s.repo.UpdateVerdictTemplate(ctx, id, title, text)
}

func (s *QueueService) DeleteVerdictTemplate(ctx context.Context, id uint) error {
	if err := validateCatalogID(id); err != nil {
		return err
	}
	return s.repo.DeleteVerdictTemplate(ctx, id)
}
