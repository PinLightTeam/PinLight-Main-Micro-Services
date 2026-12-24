package caseadmin

import (
	"context"
	"net"
	"testing"
	"time"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/moderationadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

type fakeService struct{ verdict string }

func (*fakeService) GetCases(context.Context, cases.GetCasesParams) (pnlpagination.Response[cases.Model], error) {
	return pnlpagination.Response[cases.Model]{}, nil
}

type fakeQueue struct {
	QueueService
	created *cases.VerdictTemplate
	reason  *cases.ReportReason
}

func (q *fakeQueue) ListReportReasons(context.Context) ([]cases.ReportReason, error) {
	return []cases.ReportReason{*q.reason}, nil
}

func (q *fakeQueue) CreateReportReason(_ context.Context, title string) (*cases.ReportReason, error) {
	q.reason = &cases.ReportReason{ID: 8, Code: "custom", Title: title, Active: true}
	return q.reason, nil
}

func (*fakeQueue) ListCaseReports(_ context.Context, id uint, _ pnlpagination.Params) (pnlpagination.Response[cases.ReportSubmission], error) {
	reporter := uint(21)
	return pnlpagination.Response[cases.ReportSubmission]{Items: []cases.ReportSubmission{
		{ReporterID: &reporter, Legacy: true},
		{ReasonID: 1, Reason: cases.ReportReason{Title: "Спам"}, Description: "Реклама", CreatedAt: time.Unix(1, 0)},
	}, Total: 2, Page: 1, PageSize: 20}, nil
}

func (q *fakeQueue) CreateVerdictTemplate(_ context.Context, title, text string, actor uint) (*cases.VerdictTemplate, error) {
	q.created = &cases.VerdictTemplate{ID: 3, Title: title, Text: text, CreatedBy: actor}
	return q.created, nil
}

func (q *fakeQueue) GetReportReason(_ context.Context, id uint) (*cases.ReportReason, error) {
	return &cases.ReportReason{ID: id, Code: "spam", Title: "Спам", Active: true}, nil
}
func (q *fakeQueue) UpdateReportReason(_ context.Context, id uint, title string) (*cases.ReportReason, error) {
	q.reason = &cases.ReportReason{ID: id, Code: "spam", Title: title, Active: true}
	return q.reason, nil
}
func (q *fakeQueue) DeleteReportReason(_ context.Context, id uint) error {
	q.reason = &cases.ReportReason{ID: id}
	return nil
}
func (q *fakeQueue) GetVerdictTemplate(_ context.Context, id uint) (*cases.VerdictTemplate, error) {
	return &cases.VerdictTemplate{ID: id, Title: "Спам", Text: "Текст", CreatedBy: 37}, nil
}
func (q *fakeQueue) UpdateVerdictTemplate(_ context.Context, id uint, title, text string) (*cases.VerdictTemplate, error) {
	q.created = &cases.VerdictTemplate{ID: id, Title: title, Text: text, CreatedBy: 37}
	return q.created, nil
}
func (q *fakeQueue) DeleteVerdictTemplate(_ context.Context, id uint) error {
	q.created = &cases.VerdictTemplate{ID: id}
	return nil
}

func TestHistoryAndTemplateOverGRPC(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	queue := &fakeQueue{}
	pnlpb.RegisterModerationAdminServiceServer(server, NewHandler(nil, queue, zap.NewNop()))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///moderation", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	client := pnlpb.NewModerationAdminServiceClient(conn)
	reason, err := client.CreateReportReason(context.Background(), &pnlpb.CreateReportReasonRequest{Title: "Новая причина"})
	require.NoError(t, err)
	require.Equal(t, uint32(8), reason.GetId())
	reasons, err := client.ListReportReasons(context.Background(), &pnlpb.ListReportReasonsRequest{})
	require.NoError(t, err)
	require.Len(t, reasons.GetItems(), 1)
	require.Equal(t, "Новая причина", reasons.GetItems()[0].GetTitle())
	history, err := client.ListReports(context.Background(), &pnlpb.ListReportsRequest{CaseId: 7})
	require.NoError(t, err)
	require.Equal(t, int64(2), history.GetTotal())
	require.True(t, history.GetItems()[0].GetLegacy())
	require.Equal(t, uint32(21), history.GetItems()[0].GetReporterId())
	require.Equal(t, "Реклама", history.GetItems()[1].GetDescription())
	created, err := client.CreateVerdictTemplate(context.Background(), &pnlpb.CreateVerdictTemplateRequest{Title: "Спам", Text: "Запись содержит спам", CreatedBy: 37})
	require.NoError(t, err)
	require.Equal(t, uint32(37), created.GetCreatedBy())
	require.Equal(t, "Запись содержит спам", queue.created.Text)
	ctx := context.Background()
	gotReason, err := client.GetReportReason(ctx, &pnlpb.CatalogItemRequest{Id: 8})
	require.NoError(t, err)
	require.Equal(t, uint32(8), gotReason.GetId())
	updatedReason, err := client.UpdateReportReason(ctx, &pnlpb.UpdateReportReasonRequest{Id: 8, Title: "Новое"})
	require.NoError(t, err)
	require.Equal(t, "Новое", updatedReason.GetTitle())
	require.Equal(t, uint(8), queue.reason.ID)
	_, err = client.DeleteReportReason(ctx, &pnlpb.CatalogItemRequest{Id: 8})
	require.NoError(t, err)
	require.False(t, queue.reason.Active)
	gotTemplate, err := client.GetVerdictTemplate(ctx, &pnlpb.CatalogItemRequest{Id: 3})
	require.NoError(t, err)
	require.Equal(t, uint32(37), gotTemplate.GetCreatedBy())
	updatedTemplate, err := client.UpdateVerdictTemplate(ctx, &pnlpb.UpdateVerdictTemplateRequest{Id: 3, Title: "Новое", Text: "Новый текст"})
	require.NoError(t, err)
	require.Equal(t, "Новый текст", updatedTemplate.GetText())
	require.Equal(t, uint(3), queue.created.ID)
	_, err = client.DeleteVerdictTemplate(ctx, &pnlpb.CatalogItemRequest{Id: 3})
	require.NoError(t, err)
	require.Empty(t, queue.created.Text)
	_, err = client.ListReports(context.Background(), &pnlpb.ListReportsRequest{CaseId: 1, QueueId: 1})
	require.Error(t, err)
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
	got, err := handler.ReviewCase(context.Background(), &pnlpb.ReviewCaseRequest{
		Id: 1, ModeratorId: 7, Status: "rejected", Verdict: "Нарушение",
	})
	require.NoError(t, err)
	require.Equal(t, "Нарушение", service.verdict)
	require.Equal(t, "Нарушение", got.GetVerdict())
}
