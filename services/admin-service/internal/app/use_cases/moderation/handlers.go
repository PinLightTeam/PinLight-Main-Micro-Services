package moderation

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
)

// Хендлеры тонкие: правила назначения (статус тикета, роль исполнителя)
// живут в moderation-service — владельце данных.

type QueueHandler struct{ provider Provider }

func NewQueueHandler(provider Provider) *QueueHandler { return &QueueHandler{provider: provider} }

func (h *QueueHandler) List(ctx context.Context, params moderation.ListParams) (moderation.QueuePage, error) {
	return h.provider.ListQueue(ctx, params)
}

func (h *QueueHandler) Take(ctx context.Context, id, moderatorID uint) (moderation.Case, error) {
	return h.provider.TakeQueue(ctx, id, moderatorID)
}

func (h *QueueHandler) Reports(ctx context.Context, queueID, caseID uint, page, pageSize int) (moderation.ReportPage, error) {
	return h.provider.ListReports(ctx, queueID, caseID, page, pageSize)
}

func (h *QueueHandler) ReportReasons(ctx context.Context) ([]moderation.ReportReason, error) {
	return h.provider.ListReportReasons(ctx)
}

func (h *QueueHandler) CreateReportReason(ctx context.Context, title string) (moderation.ReportReason, error) {
	return h.provider.CreateReportReason(ctx, title)
}

func (h *QueueHandler) Templates(ctx context.Context, page, pageSize int) (moderation.VerdictTemplatePage, error) {
	return h.provider.ListVerdictTemplates(ctx, page, pageSize)
}

func (h *QueueHandler) GetReportReason(ctx context.Context, id uint) (moderation.ReportReason, error) {
	return h.provider.GetReportReason(ctx, id)
}
func (h *QueueHandler) UpdateReportReason(ctx context.Context, id uint, title string) (moderation.ReportReason, error) {
	return h.provider.UpdateReportReason(ctx, id, title)
}
func (h *QueueHandler) DeleteReportReason(ctx context.Context, id uint) error {
	return h.provider.DeleteReportReason(ctx, id)
}
func (h *QueueHandler) GetTemplate(ctx context.Context, id uint) (moderation.VerdictTemplate, error) {
	return h.provider.GetVerdictTemplate(ctx, id)
}
func (h *QueueHandler) UpdateTemplate(ctx context.Context, id uint, title, text string) (moderation.VerdictTemplate, error) {
	return h.provider.UpdateVerdictTemplate(ctx, id, title, text)
}
func (h *QueueHandler) DeleteTemplate(ctx context.Context, id uint) error {
	return h.provider.DeleteVerdictTemplate(ctx, id)
}

func (h *QueueHandler) CreateTemplate(ctx context.Context, title, text string, actor uint) (moderation.VerdictTemplate, error) {
	return h.provider.CreateVerdictTemplate(ctx, title, text, actor)
}

type ListHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewListHandler(provider Provider, logger *zap.Logger) *ListHandler {
	return &ListHandler{provider: provider, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, params moderation.ListParams) (moderation.Page, error) {
	return h.provider.List(ctx, params)
}

type GetHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewGetHandler(provider Provider, logger *zap.Logger) *GetHandler {
	return &GetHandler{provider: provider, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id uint) (moderation.Case, error) {
	return h.provider.Get(ctx, id)
}

type AssignHandler struct {
	provider Provider
	logger   *zap.Logger
}

func NewAssignHandler(provider Provider, logger *zap.Logger) *AssignHandler {
	return &AssignHandler{provider: provider, logger: logger}
}

func (h *AssignHandler) Handle(ctx context.Context, id, moderatorID, assignedBy uint) (moderation.Case, error) {
	return h.provider.Assign(ctx, id, moderatorID, assignedBy)
}

type ReviewHandler struct {
	provider Provider
}

func NewReviewHandler(provider Provider) *ReviewHandler {
	return &ReviewHandler{provider: provider}
}

func (h *ReviewHandler) Handle(ctx context.Context, id, moderatorID uint, status, verdict string) (moderation.Case, error) {
	return h.provider.Review(ctx, id, moderatorID, status, verdict)
}
