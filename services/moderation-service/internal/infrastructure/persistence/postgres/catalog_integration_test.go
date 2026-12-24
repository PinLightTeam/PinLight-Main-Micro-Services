package postgres

import (
	"context"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/stretchr/testify/require"
)

func TestIntegrationReasonCRUDPreservesHistory(t *testing.T) {
	db := queueDB(t, true)
	r := NewQueueRepository(db)
	ctx := context.Background()
	reason, err := r.GetReportReason(ctx, 1)
	require.NoError(t, err)
	originalTitle, originalCode := reason.Title, reason.Code
	require.NoError(t, r.Report(ctx, queueItem(42), cases.ReportInput{ClientIP: "192.0.2.1", ReasonID: reason.ID}))
	// Имитируем старую запись до появления снимка подписи.
	require.NoError(t, db.Exec("UPDATE moderation_report_submissions SET reason_title = ''").Error)
	require.NoError(t, Migrate(db))
	updated, err := r.UpdateReportReason(ctx, reason.ID, "Новое название")
	require.NoError(t, err)
	require.Equal(t, reason.ID, updated.ID)
	require.Equal(t, originalCode, updated.Code)
	require.Equal(t, "Новое название", updated.Title)
	require.True(t, updated.Active)
	require.NoError(t, r.Report(ctx, queueItem(42), cases.ReportInput{ClientIP: "192.0.2.2", ReasonID: reason.ID}))
	require.NoError(t, r.DeleteReportReason(ctx, reason.ID))
	require.NoError(t, Migrate(db))
	_, err = r.GetReportReason(ctx, reason.ID)
	assertCatalogNotFound(t, err)
	_, err = r.UpdateReportReason(ctx, reason.ID, "Недоступно")
	assertCatalogNotFound(t, err)
	assertCatalogNotFound(t, r.DeleteReportReason(ctx, reason.ID))
	reasons, err := r.ListReportReasons(ctx)
	require.NoError(t, err)
	for _, item := range reasons {
		require.NotEqual(t, reason.ID, item.ID)
	}
	require.Error(t, r.Report(ctx, queueItem(42), cases.ReportInput{ClientIP: "192.0.2.3", ReasonID: reason.ID}))
	var item cases.QueueItem
	require.NoError(t, db.Where("entity_id = ?", 42).First(&item).Error)
	history, err := r.ListReports(ctx, item.ID, pnlpagination.Params{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Equal(t, int64(2), history.Total)
	require.Equal(t, "Новое название", history.Items[0].Reason.Title)
	require.Equal(t, originalTitle, history.Items[1].Reason.Title)
}

func TestIntegrationTemplateCRUDDoesNotChangeDecisions(t *testing.T) {
	db := queueDB(t, true)
	r := NewQueueRepository(db)
	ctx := context.Background()
	item := &cases.VerdictTemplate{Title: "Название", Text: "Исходный вердикт", CreatedBy: 7}
	require.NoError(t, r.CreateVerdictTemplate(ctx, item))
	decision := &cases.Model{EntityType: cases.EntityMark, EntityID: 42, AuthorID: 9, Status: cases.Confirmed, Verdict: item.Text}
	require.NoError(t, db.Create(decision).Error)
	updated, err := r.UpdateVerdictTemplate(ctx, item.ID, "Новое название", "Новый вердикт")
	require.NoError(t, err)
	require.Equal(t, "Новый вердикт", updated.Text)
	require.Equal(t, "Новое название", updated.Title)
	require.Equal(t, item.CreatedBy, updated.CreatedBy)
	require.Equal(t, item.CreatedAt.UnixMicro(), updated.CreatedAt.UnixMicro())
	got, err := r.GetVerdictTemplate(ctx, item.ID)
	require.NoError(t, err)
	require.Equal(t, updated, got)
	require.NoError(t, r.DeleteVerdictTemplate(ctx, item.ID))
	_, err = r.GetVerdictTemplate(ctx, item.ID)
	assertCatalogNotFound(t, err)
	_, err = r.UpdateVerdictTemplate(ctx, item.ID, "Нет", "Нет")
	assertCatalogNotFound(t, err)
	assertCatalogNotFound(t, r.DeleteVerdictTemplate(ctx, item.ID))
	page, err := r.ListVerdictTemplates(ctx, pnlpagination.Params{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Zero(t, page.Total)
	require.Empty(t, page.Items)
	require.NoError(t, db.First(decision, decision.ID).Error)
	require.Equal(t, "Исходный вердикт", decision.Verdict)
}

func assertCatalogNotFound(t *testing.T, err error) {
	t.Helper()
	var domain pnlapperror.DomainError
	require.ErrorAs(t, err, &domain)
	require.Equal(t, 404, domain.HTTPStatus())
}
