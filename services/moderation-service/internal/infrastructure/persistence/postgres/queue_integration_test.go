package postgres

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnldbtest "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func queueDB(t *testing.T, migrate bool) *gorm.DB {
	t.Helper()
	base := pnldbtest.Open(t, "pl_moderator")
	schema := "moderation_test_" + fmt.Sprintf("%x", uuid.New())
	require.NoError(t, base.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, base.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	db, err := gorm.Open(pgdriver.Open(base.Dialector.(*pgdriver.Dialector).DSN+" search_path="+schema), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	if migrate {
		require.NoError(t, Migrate(db))
	}
	return db
}

func queueItem(id uint) *cases.QueueItem {
	return &cases.QueueItem{EntityType: cases.EntityMark, EntityID: id, AuthorID: 7, Snapshot: datatypes.JSON(`{"markName":"Park"}`)}
}

func TestIntegrationCreatedReasonIsPublicAndCanBeReported(t *testing.T) {
	db := queueDB(t, true)
	repo := NewQueueRepository(db)
	ctx := context.Background()
	item, err := cases.NewQueueService(repo, nil, nil).CreateReportReason(ctx, "Новая причина")
	require.NoError(t, err)
	require.NotZero(t, item.ID)
	reasons, err := repo.ListReportReasons(ctx)
	require.NoError(t, err)
	require.Contains(t, reasons, *item)
	require.NoError(t, repo.Report(ctx, queueItem(44), cases.ReportInput{ClientIP: "192.0.2.44", ReasonID: item.ID}))
	var saved cases.ReportSubmission
	require.NoError(t, db.Where("reason_id = ?", item.ID).First(&saved).Error)
}

func TestIntegrationVerdictTemplatesPersistAndPaginate(t *testing.T) {
	db := queueDB(t, true)
	repo := NewQueueRepository(db)
	first := &cases.VerdictTemplate{Title: "first", Text: "details", CreatedBy: 7}
	second := &cases.VerdictTemplate{Title: "second", Text: "another", CreatedBy: 8}
	require.NoError(t, repo.CreateVerdictTemplate(context.Background(), first))
	require.NoError(t, repo.CreateVerdictTemplate(context.Background(), second))
	require.NoError(t, Migrate(db))
	page, err := repo.ListVerdictTemplates(context.Background(), pnlpagination.Params{Page: 1, PageSize: 1})
	require.NoError(t, err)
	require.Equal(t, int64(2), page.Total)
	require.Len(t, page.Items, 1)
	require.Equal(t, second.ID, page.Items[0].ID)
	require.Equal(t, uint(8), page.Items[0].CreatedBy)
}

func TestIntegrationQueueReportsPriorityAndClaim(t *testing.T) {
	db := queueDB(t, true)
	r := NewQueueRepository(db)
	ctx := context.Background()
	require.NoError(t, r.Enqueue(ctx, queueItem(1)))
	require.NoError(t, r.Enqueue(ctx, queueItem(1)))
	var count int64
	require.NoError(t, db.Model(&cases.Model{}).Count(&count).Error)
	require.Zero(t, count, "intake must not create cases")

	var wg sync.WaitGroup
	errs := make(chan error, 24)
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := uint(i%12 + 1)
			errs <- r.Report(ctx, queueItem(2), cases.ReportInput{ClientIP: fmt.Sprintf("192.0.2.%d", id), ReporterID: &id, ReasonID: 1})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	list, total, err := r.ListQueue(ctx, cases.Filter{Pagination: pnlpagination.Params{Page: 1, PageSize: 20}})
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Equal(t, uint(2), list[0].EntityID)
	require.Equal(t, int64(12), list[0].ReportsCount)
	require.Zero(t, list[1].ReportsCount)

	claims := make(chan error, 2)
	for _, moderator := range []uint{9, 10} {
		wg.Add(1)
		go func(m uint) { defer wg.Done(); _, err := r.Take(ctx, list[0].ID, m); claims <- err }(moderator)
	}
	wg.Wait()
	close(claims)
	var wins, conflicts int
	for err := range claims {
		if err == nil {
			wins++
			continue
		}
		var domain pnlapperror.DomainError
		require.ErrorAs(t, err, &domain)
		require.Equal(t, 409, domain.HTTPStatus())
		conflicts++
	}
	require.Equal(t, 1, wins)
	require.Equal(t, 1, conflicts)
	require.NoError(t, db.Model(&cases.Model{}).Count(&count).Error)
	require.Equal(t, int64(1), count)
	var obj cases.Model
	require.NoError(t, db.First(&obj).Error)
	require.Equal(t, cases.Pending, obj.Status)
	require.NotNil(t, obj.ModeratorID)
	_, total, err = r.ListQueue(ctx, cases.Filter{Pagination: pnlpagination.Params{Page: 1, PageSize: 20}})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)

	require.NoError(t, db.Model(&obj).Update("status", cases.Confirmed).Error)
	require.NoError(t, r.Report(ctx, queueItem(2), cases.ReportInput{ClientIP: "192.0.2.1", ReasonID: 1}))
	var item cases.QueueItem
	require.NoError(t, db.First(&item, list[0].ID).Error)
	require.NotNil(t, item.CaseID, "same reporter cannot reopen a reviewed item")
	require.NoError(t, r.Report(ctx, queueItem(2), cases.ReportInput{ClientIP: "192.0.2.99", ReasonID: 1, Description: "details"}))
	require.NoError(t, db.First(&item, list[0].ID).Error)
	require.Nil(t, item.CaseID)
	require.Equal(t, int64(13), item.ReportsCount)
	reports, err := r.ListReports(ctx, item.ID, pnlpagination.Params{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Len(t, reports.Items, 13)
	require.Nil(t, reports.Items[0].ReporterID)
	require.Equal(t, "details", reports.Items[0].Description)
	require.Equal(t, "spam", reports.Items[0].Reason.Code)
	require.NoError(t, db.Create(&cases.Report{QueueID: item.ID, ReporterID: 456}).Error)
	history, err := r.ListCaseReports(ctx, obj.ID, pnlpagination.Params{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Equal(t, int64(14), history.Total)
	require.True(t, history.Items[0].Legacy)
	require.Equal(t, uint(456), *history.Items[0].ReporterID)
	require.Empty(t, history.Items[0].Reason.Title)
	require.Error(t, r.Report(ctx, queueItem(3), cases.ReportInput{ClientIP: "192.0.2.1", ReasonID: 99999}))
	require.NoError(t, db.Model(&cases.QueueItem{}).Where("entity_id = ?", 3).Count(&count).Error)
	require.Zero(t, count, "invalid reasons cannot enqueue content")
	comment := queueItem(2)
	comment.EntityType = cases.EntityComment
	require.NoError(t, r.Report(ctx, comment, cases.ReportInput{ClientIP: "192.0.2.1", ReasonID: 1}))
	var commentItem cases.QueueItem
	require.NoError(t, db.Where("entity_type = ? AND entity_id = ?", cases.EntityComment, 2).First(&commentItem).Error)
	require.Equal(t, int64(1), commentItem.ReportsCount, "the same IP may report a different entity type")
}

func TestIntegrationModerationMigrationPreservesWork(t *testing.T) {
	db := queueDB(t, false)
	require.NoError(t, db.Table("moderator_cases").AutoMigrate(&cases.Model{}))
	old := []cases.Model{
		{EntityType: "mark_action", EntityID: 1, AuthorID: 7, Status: cases.New, Snapshot: datatypes.JSON(`{"title":"legacy"}`)},
		{EntityType: cases.EntityComment, EntityID: 2, AuthorID: 8, Status: cases.Pending, ModeratorID: ptrID(9), Snapshot: datatypes.JSON(`{}`)},
		{EntityType: cases.EntityMark, EntityID: 3, AuthorID: 8, Status: cases.Rejected, Verdict: "old decision", Snapshot: datatypes.JSON(`{}`)},
	}
	require.NoError(t, db.Table("moderator_cases").Create(&old).Error)
	require.NoError(t, db.AutoMigrate(&cases.Report{}))
	require.NoError(t, db.Create(&cases.Report{QueueID: 123, ReporterID: 456}).Error)
	require.NoError(t, Migrate(db))
	require.NoError(t, Migrate(db))
	var legacy cases.Report
	require.NoError(t, db.First(&legacy, "queue_id = ? AND reporter_id = ?", 123, 456).Error)
	require.False(t, db.Migrator().HasTable("moderator_cases"))
	var count int64
	require.NoError(t, db.Model(&cases.Model{}).Count(&count).Error)
	require.Equal(t, int64(2), count)
	require.NoError(t, db.Unscoped().Model(&cases.Model{}).Count(&count).Error)
	require.Equal(t, int64(3), count, "legacy intake stays archived")
	var items []cases.QueueItem
	require.NoError(t, db.Order("entity_id ASC").Find(&items).Error)
	require.Len(t, items, 3)
	require.Nil(t, items[0].CaseID)
	require.Equal(t, cases.EntityMark, items[0].EntityType)
	require.JSONEq(t, `{"title":"legacy"}`, string(items[0].Snapshot))
	require.Equal(t, old[1].ID, *items[1].CaseID)
	require.Equal(t, old[2].ID, *items[2].CaseID)
}

func TestIntegrationRejectionNotificationSurvivesPublisherFailure(t *testing.T) {
	db := queueDB(t, true)
	repo := NewPgCasesRepository(db, zap.NewNop())
	ctx := context.Background()
	obj := &cases.Model{EntityType: cases.EntityMark, EntityID: 1, AuthorID: 7, Status: cases.Pending, ModeratorID: ptrID(9), Snapshot: datatypes.JSON(`{}`)}
	require.NoError(t, repo.Create(ctx, obj))
	_, err := repo.Reject(ctx, obj.ID, 9, "Нарушение", func(*cases.Model) error { return nil })
	require.NoError(t, err)
	store := NewNotificationStore(db)
	require.Error(t, store.Drain(ctx, func(pnlevents.ModerationRejectedEvent) error { return errors.New("broker down") }))
	var saved cases.Model
	require.NoError(t, db.First(&saved, obj.ID).Error)
	require.True(t, saved.NotificationPending)
	var sent []pnlevents.ModerationRejectedEvent
	require.NoError(t, store.Drain(ctx, func(e pnlevents.ModerationRejectedEvent) error { sent = append(sent, e); return nil }))
	require.Len(t, sent, 1)
	require.Equal(t, uint(7), sent[0].Payload.AuthorID)
	require.Equal(t, "Нарушение", sent[0].Payload.Verdict)
	require.NoError(t, store.Drain(ctx, func(e pnlevents.ModerationRejectedEvent) error { sent = append(sent, e); return nil }))
	require.Len(t, sent, 1)
}

func ptrID(id uint) *uint { return &id }
