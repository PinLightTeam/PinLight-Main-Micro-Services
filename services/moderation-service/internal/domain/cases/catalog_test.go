package cases

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type catalogRepoStub struct {
	QueueRepository
	reason   ReportReason
	template VerdictTemplate
	err      error
	deleted  uint
}

func (r *catalogRepoStub) GetReportReason(context.Context, uint) (*ReportReason, error) {
	return &r.reason, r.err
}
func (r *catalogRepoStub) UpdateReportReason(_ context.Context, id uint, title string) (*ReportReason, error) {
	r.reason = ReportReason{ID: id, Title: title}
	return &r.reason, r.err
}
func (r *catalogRepoStub) DeleteReportReason(_ context.Context, id uint) error {
	r.deleted = id
	return r.err
}
func (r *catalogRepoStub) GetVerdictTemplate(context.Context, uint) (*VerdictTemplate, error) {
	return &r.template, r.err
}
func (r *catalogRepoStub) UpdateVerdictTemplate(_ context.Context, id uint, title, text string) (*VerdictTemplate, error) {
	r.template = VerdictTemplate{ID: id, Title: title, Text: text}
	return &r.template, r.err
}
func (r *catalogRepoStub) DeleteVerdictTemplate(_ context.Context, id uint) error {
	r.deleted = id
	return r.err
}

func TestCatalogCRUDValidatesAndTrims(t *testing.T) {
	ctx := context.Background()
	repo := &catalogRepoStub{}
	s := NewQueueService(repo, nil, nil)
	for _, id := range []uint{0, uint(math.MaxUint32) + 1} {
		_, err := s.GetReportReason(ctx, id)
		require.Error(t, err)
		_, err = s.GetVerdictTemplate(ctx, id)
		require.Error(t, err)
		_, err = s.UpdateReportReason(ctx, id, "title")
		require.Error(t, err)
		_, err = s.UpdateVerdictTemplate(ctx, id, "title", "text")
		require.Error(t, err)
		require.Error(t, s.DeleteReportReason(ctx, id))
		require.Error(t, s.DeleteVerdictTemplate(ctx, id))
	}
	for _, title := range []string{" ", strings.Repeat("ж", 121)} {
		_, err := s.UpdateReportReason(ctx, 1, title)
		require.Error(t, err)
		_, err = s.UpdateVerdictTemplate(ctx, 1, title, "text")
		require.Error(t, err)
	}
	for _, text := range []string{" ", strings.Repeat("ж", 2001)} {
		_, err := s.UpdateVerdictTemplate(ctx, 1, "title", text)
		require.Error(t, err)
	}
	reason, err := s.UpdateReportReason(ctx, 1, "  "+strings.Repeat("ж", 120)+"  ")
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("ж", 120), reason.Title)
	template, err := s.UpdateVerdictTemplate(ctx, 2, " title ", " text ")
	require.NoError(t, err)
	require.Equal(t, "title", template.Title)
	require.Equal(t, "text", template.Text)
	require.NoError(t, s.DeleteReportReason(ctx, 1))
	require.Equal(t, uint(1), repo.deleted)
	require.NoError(t, s.DeleteVerdictTemplate(ctx, 2))
	require.Equal(t, uint(2), repo.deleted)
	_, err = s.GetReportReason(ctx, 1)
	require.NoError(t, err)
	_, err = s.GetVerdictTemplate(ctx, 2)
	require.NoError(t, err)
}

func TestCatalogPropagatesRepositoryErrors(t *testing.T) {
	ctx := context.Background()
	repo := &catalogRepoStub{err: errors.New("storage unavailable")}
	s := NewQueueService(repo, nil, nil)
	_, err := s.GetReportReason(ctx, 1)
	require.ErrorIs(t, err, repo.err)
	_, err = s.GetVerdictTemplate(ctx, 1)
	require.ErrorIs(t, err, repo.err)
	_, err = s.UpdateReportReason(ctx, 1, "title")
	require.ErrorIs(t, err, repo.err)
	_, err = s.UpdateVerdictTemplate(ctx, 1, "title", "text")
	require.ErrorIs(t, err, repo.err)
	require.ErrorIs(t, s.DeleteReportReason(ctx, 1), repo.err)
	require.ErrorIs(t, s.DeleteVerdictTemplate(ctx, 1), repo.err)
}
