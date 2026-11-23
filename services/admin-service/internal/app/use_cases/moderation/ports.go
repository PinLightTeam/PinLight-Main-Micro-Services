package moderation

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Provider — moderation-service, владелец тикетов. Источник обязательный.
type Provider interface {
	ListQueue(context.Context, moderation.ListParams) (moderation.QueuePage, error)
	TakeQueue(context.Context, uint, uint) (moderation.Case, error)
	List(ctx context.Context, params moderation.ListParams) (moderation.Page, error)
	Get(ctx context.Context, id uint) (moderation.Case, error)
	// Assign назначает тикет модератору и отдаёт его в новом состоянии.
	Assign(ctx context.Context, id, moderatorID, assignedBy uint) (moderation.Case, error)
	Review(ctx context.Context, id, moderatorID uint, status, verdict string) (moderation.Case, error)
}
