package cases

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/stretchr/testify/require"
)

type queueRepoStub struct {
	QueueRepository
	item     *QueueItem
	report   ReportInput
	taken    bool
	err      error
	template *VerdictTemplate
	reason   *ReportReason
}

func (r *queueRepoStub) CreateReportReason(_ context.Context, item *ReportReason) error {
	r.reason = item
	return r.err
}

func TestCreateReportReasonValidation(t *testing.T) {
	repo := &queueRepoStub{}
	s := NewQueueService(repo, nil, nil)
	for _, title := range []string{" ", strings.Repeat("ж", 121)} {
		_, err := s.CreateReportReason(context.Background(), title)
		require.Error(t, err)
		require.Nil(t, repo.reason)
	}
	item, err := s.CreateReportReason(context.Background(), "  Спам  ")
	require.NoError(t, err)
	require.Equal(t, "Спам", item.Title)
	require.True(t, item.Active)
	require.True(t, strings.HasPrefix(item.Code, "custom_"))
	require.Same(t, item, repo.reason)
}

func (r *queueRepoStub) CreateVerdictTemplate(_ context.Context, item *VerdictTemplate) error {
	r.template = item
	return r.err
}

func (r *queueRepoStub) Enqueue(_ context.Context, item *QueueItem) error {
	r.item = item
	return r.err
}
func (r *queueRepoStub) Report(_ context.Context, item *QueueItem, report ReportInput) error {
	r.item, r.report = item, report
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
		id := uint(9)
		require.NoError(t, s.Report(ctx, ReportInput{EntityType: entity, EntityID: 42, ReporterID: &id, ClientIP: "192.0.2.1", ReasonID: 1, Description: "  text  "}))
		require.Equal(t, uint(7), repo.item.AuthorID)
		require.Equal(t, uint(9), *repo.report.ReporterID)
		require.Equal(t, "text", repo.report.Description)
		require.JSONEq(t, `{"content":"original"}`, string(repo.item.Snapshot))
	}
	for _, tc := range []struct {
		input ReportInput
	}{
		{ReportInput{EntityType: "unknown", EntityID: 1, ClientIP: "192.0.2.1", ReasonID: 1}},
		{ReportInput{EntityType: EntityMark, ClientIP: "192.0.2.1", ReasonID: 1}},
		{ReportInput{EntityType: EntityComment, EntityID: 1, ClientIP: "bad", ReasonID: 1}},
		{ReportInput{EntityType: EntityComment, EntityID: 1, ClientIP: "192.0.2.1"}},
		{ReportInput{EntityType: EntityComment, EntityID: 1, ClientIP: "192.0.2.1", ReasonID: 1, Description: strings.Repeat("а", 2001)}},
	} {
		repo, reader := &queueRepoStub{}, &readerStub{}
		err := NewQueueService(repo, reader, nil).Report(ctx, tc.input)
		var domain apperror.DomainError
		require.ErrorAs(t, err, &domain)
		require.Equal(t, 422, domain.HTTPStatus())
		require.Zero(t, reader.calls)
		require.Nil(t, repo.item)
	}
	repo, reader := &queueRepoStub{}, &readerStub{err: errors.New("owner down")}
	require.Error(t, NewQueueService(repo, reader, nil).Report(ctx, ReportInput{EntityType: EntityMark, EntityID: 1, ClientIP: "192.0.2.1", ReasonID: 1}))
	require.Nil(t, repo.item)

	repo, reader = &queueRepoStub{}, &readerStub{}
	require.NoError(t, NewQueueService(repo, reader, nil).Report(ctx, ReportInput{EntityType: EntityMark, EntityID: 1, ClientIP: "::ffff:192.0.2.1", ReasonID: 1}))
	require.Nil(t, repo.report.ReporterID)
	require.Equal(t, "192.0.2.1", repo.report.ClientIP)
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

func TestVerdictTemplateValidation(t *testing.T) {
	repo := &queueRepoStub{}
	s := NewQueueService(repo, nil, nil)
	for _, v := range []struct {
		title, text string
		actor       uint
	}{
		{" ", "text", 7}, {"title", " ", 7}, {strings.Repeat("x", 121), "text", 7},
		{"title", strings.Repeat("x", 2001), 7}, {"title", "text", 0},
	} {
		_, err := s.CreateVerdictTemplate(context.Background(), v.title, v.text, v.actor)
		require.Error(t, err)
		require.Nil(t, repo.template)
	}
	item, err := s.CreateVerdictTemplate(context.Background(), " title ", " text ", 7)
	require.NoError(t, err)
	require.Equal(t, "title", item.Title)
	require.Equal(t, "text", item.Text)
	require.Equal(t, uint(7), item.CreatedBy)
	require.Same(t, item, repo.template)
}
