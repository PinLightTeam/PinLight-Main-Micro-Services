// Package moderationadmin — клиент тикетов moderation-service
// для admin-service.
package moderationadmin

import (
	"context"
	"errors"
	"strings"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Cases адаптирует общий клиент к порту use case.
type Cases struct {
	client *client.Client
}

func NewCases(c *client.Client) *Cases {
	return &Cases{client: c}
}

func (c *Cases) ListQueue(ctx context.Context, params moderation.ListParams) (moderation.QueuePage, error) {
	page, err := c.client.ListQueue(ctx, client.ListParams{Page: params.Page, PageSize: params.PageSize, EntityType: params.EntityType})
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

func (c *Cases) List(ctx context.Context, params moderation.ListParams) (moderation.Page, error) {
	page, err := c.client.ListCases(ctx, client.ListParams{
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
		if errors.Is(err, client.ErrInvalidRequest) {
			return moderation.Case{}, apperror.NewFieldValidationError("case", detail(err, client.ErrInvalidRequest), "value_error", id)
		}
		return moderation.Case{}, wrapErr(err, id, moderatorID)
	}
	return toDomain(item), nil
}

func toDomain(src client.Case) moderation.Case {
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
	case errors.Is(err, client.ErrCaseNotFound):
		return moderation.ErrNotFound(id)
	case errors.Is(err, client.ErrCaseConflict):
		return moderation.ErrConflict(id, detail(err, client.ErrCaseConflict))
	case errors.Is(err, client.ErrInvalidRequest):
		return moderation.ErrInvalidAssignee(moderatorID, detail(err, client.ErrInvalidRequest))
	case errors.Is(err, client.ErrForbidden):
		return apperror.NewForbiddenError(detail(err, client.ErrForbidden))
	case errors.Is(err, client.ErrServiceUnavailable):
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
