package postgres

import (
	"context"
	"testing"
	"time"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnldb "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestIntegrationEditMarkContent(t *testing.T) {
	db := pnldb.Open(t, "rtm_marks")
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	var cat category.Category
	require.NoError(t, tx.First(&cat).Error)
	now := time.Now()
	item := &mark.Mark{MarkName: "before", UserID: 900000001, UserName: "test", CategoryID: cat.ID,
		StartAt: now, EndAt: now.Add(time.Hour), Geom: pnltypes.Point{Point: orb.Point{37.6, 55.7}}, Geohash: "ucfv0"}
	require.NoError(t, tx.Create(item).Error)
	repo := NewMarkAdminRepository(tx, zap.NewNop())
	require.NoError(t, repo.UpdateContent(context.Background(), item.ID, "after", "description"))
	got, err := repo.GetForAdmin(context.Background(), item.ID)
	require.NoError(t, err)
	require.Equal(t, "after", got.MarkName)
	require.Equal(t, "description", *got.AdditionalInfo)

	require.NoError(t, tx.Delete(item).Error)
	err = repo.UpdateContent(context.Background(), item.ID, "must not change", "")
	var domainErr pnlerror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 409, domainErr.HTTPStatus())
}

func TestIntegrationHiddenMarkExcludedFromPublicUserList(t *testing.T) {
	db := pnldb.Open(t, "rtm_marks")
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	var cat category.Category
	require.NoError(t, tx.First(&cat).Error)
	now := time.Now()
	userID := uint(900000001)
	item := &mark.Mark{MarkName: "hidden test", UserID: userID, UserName: "test", CategoryID: cat.ID,
		StartAt: now, EndAt: now.Add(time.Hour), Geom: pnltypes.Point{Point: orb.Point{37.6, 55.7}}, Geohash: "ucfv0"}
	require.NoError(t, tx.Create(item).Error)

	repo := NewMarkRepositoryV2(tx, zap.NewNop())
	results, _, err := repo.GetUserMarks(context.Background(), userID, pnlpagination.Params{Page: 1, PageSize: 200})
	require.NoError(t, err)
	var found bool
	for _, result := range results {
		if result.ID == item.ID {
			found = true
		}
	}
	require.True(t, found)
	require.NoError(t, tx.Model(item).Update("is_hidden", true).Error)
	results, _, err = repo.GetUserMarks(context.Background(), userID, pnlpagination.Params{Page: 1, PageSize: 200})
	require.NoError(t, err)
	for _, result := range results {
		require.NotEqual(t, item.ID, result.ID)
	}
}
