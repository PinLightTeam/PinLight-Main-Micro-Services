package cases

import (
	"context"
	"errors"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/stretchr/testify/require"
)

type queueRepoStub struct {
	QueueRepository
	item       *QueueItem
	reporterID uint
	taken      bool
	err        error
}

func (r *queueRepoStub) Enqueue(_ context.Context, item *QueueItem) error {
	r.item = item
	return r.err
}
func (r *queueRepoStub) Report(_ context.Context, item *QueueItem, reporterID uint) error {
	r.item, r.reporterID = item, reporterID
	return r.err
}
func (r *queueRepoStub) Take(_ context.Context, _, moderatorID uint) (*Model, error) {
	r.taken = true
	return &Model{ModeratorID: &moderatorID, Status: Pending}, r.err
}

type readerStub struct {
	calls int
	err   error
}

func (r *readerStub) Get(context.Context, string, uint) (uint, any, error) {
	r.calls++
	return 7, map[string]any{"content": "original"}, r.err
}

func TestReportValidatesBoundaryAndUsesContentOwner(t *testing.T) {
	ctx := context.Background()
	for _, entity := range []string{EntityMark, EntityComment} {
		repo, reader := &queueRepoStub{}, &readerStub{}
		s := NewQueueService(repo, reader, nil)
		require.NoError(t, s.Report(ctx, entity, 42, 9))
		require.Equal(t, uint(7), repo.item.AuthorID)
		require.Equal(t, uint(9), repo.reporterID)
		require.JSONEq(t, `{"content":"original"}`, string(repo.item.Snapshot))
	}
	for _, tc := range []struct {
		entity       string
		id, reporter uint
		status       int
	}{
		{"unknown", 1, 9, 422}, {EntityMark, 0, 9, 422}, {EntityComment, 1, 0, 403},
	} {
		repo, reader := &queueRepoStub{}, &readerStub{}
		err := NewQueueService(repo, reader, nil).Report(ctx, tc.entity, tc.id, tc.reporter)
		var domain apperror.DomainError
		require.ErrorAs(t, err, &domain)
		require.Equal(t, tc.status, domain.HTTPStatus())
		require.Zero(t, reader.calls)
		require.Nil(t, repo.item)
	}
	repo, reader := &queueRepoStub{}, &readerStub{err: errors.New("owner down")}
	require.Error(t, NewQueueService(repo, reader, nil).Report(ctx, EntityMark, 1, 9))
	require.Nil(t, repo.item)
}

func TestEnqueueDoesNotClaimCaseAndTakeChecksAuthoritativeRole(t *testing.T) {
	repo := &queueRepoStub{}
	s := NewQueueService(repo, nil, fakeAccess{moderators: map[uint]bool{9: true}})
	item, err := s.Enqueue(context.Background(), CreateCaseParams{EntityType: EntityMark, EntityID: 42, AuthorID: 7, Snapshot: map[string]any{"title": "original"}})
	require.NoError(t, err)
	require.Nil(t, item.CaseID)
	require.Zero(t, item.ReportsCount)
	_, err = s.Take(context.Background(), 1, 8)
	require.Error(t, err)
	require.False(t, repo.taken)
	obj, err := s.Take(context.Background(), 1, 9)
	require.NoError(t, err)
	require.Equal(t, Pending, obj.Status)
	require.True(t, repo.taken)
}
