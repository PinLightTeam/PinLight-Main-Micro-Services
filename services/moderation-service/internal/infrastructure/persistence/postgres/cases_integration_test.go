package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnldbtest "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

func TestIntegrationCasesCRUD(t *testing.T) {
	db := pnldbtest.Open(t, "pl_moderator")
	require.NoError(t, db.AutoMigrate(&cases.Model{}))

	repo := NewPgCasesRepository(db, zap.NewNop())
	ctx := context.Background()
	obj := &cases.Model{
		EntityType: "mark",
		EntityID:   42,
		AuthorID:   7,
		Snapshot:   datatypes.JSON(`{"title":"original"}`),
		Status:     cases.New,
		Type:       cases.System,
	}

	eventID := "moderation-case-crud-" + t.Name()
	obj.SourceEventID = &eventID
	require.NoError(t, repo.Create(ctx, obj))
	require.NoError(t, repo.Create(ctx, &cases.Model{
		EntityType:    obj.EntityType,
		EntityID:      obj.EntityID,
		AuthorID:      obj.AuthorID,
		Snapshot:      obj.Snapshot,
		SourceEventID: &eventID,
	}), "replayed Kafka event must not create another case")
	var caseCount int64
	require.NoError(t, db.Model(&cases.Model{}).Where("source_event_id = ?", eventID).Count(&caseCount).Error)
	require.Equal(t, int64(1), caseCount)
	t.Cleanup(func() {
		require.NoError(t, db.Unscoped().Delete(&cases.Model{}, obj.ID).Error)
	})

	got, err := repo.GetByID(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, obj.EntityID, got.EntityID)
	require.JSONEq(t, `{"title":"original"}`, string(got.Snapshot))
	filter := cases.Filter{}
	filter.Pagination.Page = 1
	filter.Pagination.PageSize = 10
	items, total, err := repo.GetList(ctx, filter)
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, int64(1))
	require.NotEmpty(t, items)

	moderatorID := uint(9)
	require.NoError(t, repo.Review(ctx, obj.ID, cases.Pending, moderatorID, ""))
	err = repo.Review(ctx, obj.ID, cases.Pending, moderatorID+1, "")
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 409, domainErr.HTTPStatus())

	got, err = repo.GetByID(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, cases.Pending, got.Status)
	require.Equal(t, &moderatorID, got.ModeratorID)

	got.EntityType = ""
	got.EntityID = 0
	got.AuthorID = 0
	got.Snapshot = datatypes.JSON(`{"reviewed":true}`)
	got.Status = cases.Rejected
	got.Type = cases.Moderator
	got.ModeratorID = &moderatorID
	require.NoError(t, repo.Update(ctx, got))

	updated, err := repo.GetByID(ctx, obj.ID)
	require.NoError(t, err)
	require.Empty(t, updated.EntityType)
	require.Zero(t, updated.EntityID)
	require.Zero(t, updated.AuthorID)
	require.JSONEq(t, `{"reviewed":true}`, string(updated.Snapshot))
	require.Equal(t, cases.Rejected, updated.Status)
	require.Equal(t, cases.Moderator, updated.Type)
	require.Equal(t, &moderatorID, updated.ModeratorID)

	require.NoError(t, repo.Delete(ctx, obj.ID))
	_, err = repo.GetByID(ctx, obj.ID)
	require.Error(t, err)
}

func TestIntegrationRejectSerializesAssignment(t *testing.T) {
	db := pnldbtest.Open(t, "pl_moderator")
	require.NoError(t, db.AutoMigrate(&cases.Model{}))
	repo := NewPgCasesRepository(db, zap.NewNop())
	ctx := context.Background()
	obj := &cases.Model{EntityType: "mark", EntityID: 42, AuthorID: 7, Snapshot: datatypes.JSON(`{}`), Status: cases.New, Type: cases.System}
	require.NoError(t, repo.Create(ctx, obj))
	t.Cleanup(func() { require.NoError(t, db.Unscoped().Delete(&cases.Model{}, obj.ID).Error) })

	locked := make(chan struct{})
	release := make(chan struct{})
	rejected := make(chan error, 1)
	go func() {
		_, err := repo.Reject(ctx, obj.ID, 7, "Нарушение", func(*cases.Model) error {
			close(locked)
			<-release
			return nil
		})
		rejected <- err
	}()
	<-locked
	assigned := make(chan error, 1)
	go func() { assigned <- repo.Assign(ctx, obj.ID, 8, nil) }()
	select {
	case err := <-assigned:
		close(release)
		t.Fatalf("assignment finished while rejection held the lock: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	require.NoError(t, <-rejected)
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, <-assigned, &domainErr)
	require.Equal(t, 409, domainErr.HTTPStatus())

	saved, err := repo.GetByID(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, "Нарушение", saved.Verdict)
	_, err = repo.Reject(ctx, obj.ID, 7, "Нарушение", func(*cases.Model) error {
		return errors.New("must not deactivate an already decided case")
	})
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 409, domainErr.HTTPStatus())
}

func TestIntegrationVerdictPersistsWithDecision(t *testing.T) {
	db := pnldbtest.Open(t, "pl_moderator")
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	repo := NewPgCasesRepository(tx, zap.NewNop())
	ctx := context.Background()
	obj := &cases.Model{EntityType: "mark", EntityID: 42, AuthorID: 7, Snapshot: datatypes.JSON(`{}`), Status: cases.New}
	require.NoError(t, repo.Create(ctx, obj))
	rejected, err := repo.Reject(ctx, obj.ID, 7, "Нарушение", func(*cases.Model) error { return nil })
	require.NoError(t, err)
	require.Equal(t, "Нарушение", rejected.Verdict)
	saved, err := repo.GetByID(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, cases.Rejected, saved.Status)
	require.Equal(t, "Нарушение", saved.Verdict)

	confirmed := &cases.Model{EntityType: "comment", EntityID: 43, AuthorID: 7, Snapshot: datatypes.JSON(`{}`), Status: cases.New}
	require.NoError(t, repo.Create(ctx, confirmed))
	require.NoError(t, repo.Review(ctx, confirmed.ID, cases.Confirmed, 7, "Допустимо"))
	saved, err = repo.GetByID(ctx, confirmed.ID)
	require.NoError(t, err)
	require.Equal(t, cases.Confirmed, saved.Status)
	require.Equal(t, "Допустимо", saved.Verdict)
}
