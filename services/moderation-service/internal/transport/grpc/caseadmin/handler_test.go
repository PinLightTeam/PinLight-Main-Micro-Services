package caseadmin

import (
	"context"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/pagination"
	pb "github.com/RealTimeMap/RealTimeMap-backend/pkg/pb/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeService struct{ verdict string }

func (*fakeService) GetCases(context.Context, cases.GetCasesParams) (pagination.Response[cases.Model], error) {
	return pagination.Response[cases.Model]{}, nil
}
func (*fakeService) GetCase(context.Context, uint) (*cases.Model, error) { return &cases.Model{}, nil }
func (*fakeService) AssignCase(context.Context, uint, uint, uint) (*cases.Model, error) {
	return &cases.Model{}, nil
}
func (s *fakeService) ReviewAdminCase(_ context.Context, _ uint, status cases.Status, _ uint, verdict string) (*cases.Model, error) {
	s.verdict = verdict
	return &cases.Model{Status: status, Verdict: verdict}, nil
}

func TestReviewTransportsVerdict(t *testing.T) {
	service := &fakeService{}
	handler := NewHandler(service, nil, zap.NewNop())
	got, err := handler.ReviewCase(context.Background(), &pb.ReviewCaseRequest{
		Id: 1, ModeratorId: 7, Status: "rejected", Verdict: "Нарушение",
	})
	require.NoError(t, err)
	require.Equal(t, "Нарушение", service.verdict)
	require.Equal(t, "Нарушение", got.GetVerdict())
}
