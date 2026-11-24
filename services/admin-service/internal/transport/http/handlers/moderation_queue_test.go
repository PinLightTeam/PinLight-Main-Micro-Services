package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	usecases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/moderation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type queueProviderStub struct {
	usecases.Provider
	id, actor   uint
	title, text string
}

func (s *queueProviderStub) ListReportReasons(context.Context) ([]moderation.ReportReason, error) {
	return []moderation.ReportReason{{ID: 1, Code: "spam", Title: "Spam"}}, nil
}

func (s *queueProviderStub) CreateReportReason(_ context.Context, title string) (moderation.ReportReason, error) {
	s.title = title
	return moderation.ReportReason{ID: 2, Code: "custom", Title: title}, nil
}

func (s *queueProviderStub) ListReports(_ context.Context, queueID, caseID uint, page, pageSize int) (moderation.ReportPage, error) {
	s.id = queueID + caseID
	return moderation.ReportPage{Items: []moderation.Report{{ReasonTitle: "Спам"}}, Total: 1, Page: 1, PageSize: 20}, nil
}
func (s *queueProviderStub) ListVerdictTemplates(context.Context, int, int) (moderation.VerdictTemplatePage, error) {
	return moderation.VerdictTemplatePage{Items: []moderation.VerdictTemplate{{ID: 1, Title: "Спам", Text: "Запись содержит спам."}}}, nil
}
func (s *queueProviderStub) CreateVerdictTemplate(_ context.Context, title, text string, actor uint) (moderation.VerdictTemplate, error) {
	s.title, s.text, s.actor = title, text, actor
	return moderation.VerdictTemplate{ID: 1, Title: title, Text: text, CreatedBy: actor}, nil
}
func (s *queueProviderStub) ListQueue(context.Context, moderation.ListParams) (moderation.QueuePage, error) {
	return moderation.QueuePage{Items: []moderation.QueueItem{{ID: 3, ReportsCount: 12}}, Total: 1, Page: 1, PageSize: 20}, nil
}
func (s *queueProviderStub) TakeQueue(_ context.Context, id, actor uint) (moderation.Case, error) {
	s.id, s.actor = id, actor
	return moderation.Case{ID: 99, Status: "pending", ModeratorID: actor}, nil
}

func TestAdminReportHistoryAndTemplatePermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	provider := &queueProviderStub{}
	r := gin.New()
	NewModerationHandler(r.Group("/api/v2/admin"), ModerationHandlerDeps{UseCase: &usecases.Application{Queue: usecases.NewQueueHandler(provider)}, Logger: zap.NewNop()})
	for _, tc := range []struct {
		method, path, permission, body string
		status                         int
	}{
		{http.MethodGet, "/api/v2/admin/moderation/queue/3/reports", "admin.moderation.read", "", 200},
		{http.MethodGet, "/api/v2/admin/moderation/cases/4/reports", "admin.moderation.read", "", 200},
		{http.MethodGet, "/api/v2/admin/moderation/cases/4294967296/reports", "admin.moderation.read", "", 422},
		{http.MethodGet, "/api/v2/admin/moderation/queue/3/reports?page=100001", "admin.moderation.read", "", 422},
		{http.MethodGet, "/api/v2/admin/moderation/verdict-templates", "admin.moderation.read", "", 200},
		{http.MethodPost, "/api/v2/admin/moderation/verdict-templates", "admin.moderation.read", `{"title":"t","text":"x"}`, 403},
		{http.MethodPost, "/api/v2/admin/moderation/verdict-templates", "admin.moderation.review", `{"title":"t","text":"x","createdBy":999}`, 201},
		{http.MethodPost, "/api/v2/admin/moderation/verdict-templates", "admin.moderation.review", `{"title":"","text":"x"}`, 422},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", "37")
		req.Header.Set("X-User-Name", "moderator")
		req.Header.Set("X-User-Permissions", tc.permission)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		require.Equal(t, tc.status, res.Code, tc.path+": "+res.Body.String())
		if tc.status == 201 {
			require.Equal(t, uint(37), provider.actor)
			require.Equal(t, "t", provider.title)
			require.Equal(t, "x", provider.text)
		}
	}
}

func TestAdminReportReasonsRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	provider := &queueProviderStub{}
	r := gin.New()
	NewModerationHandler(r.Group("/api/v2/admin"), ModerationHandlerDeps{UseCase: &usecases.Application{Queue: usecases.NewQueueHandler(provider)}, Logger: zap.NewNop()})
	for _, tc := range []struct {
		method, permission, body string
		status                   int
	}{
		{http.MethodGet, "admin.moderation.read", "", http.StatusOK},
		{http.MethodPost, "admin.moderation.read", `{"title":"Spam"}`, http.StatusForbidden},
		{http.MethodPost, "admin.moderation.review", `{"title":"Spam"}`, http.StatusCreated},
		{http.MethodPost, "admin.moderation.review", `{"title":""}`, http.StatusUnprocessableEntity},
	} {
		req := httptest.NewRequest(tc.method, "/api/v2/admin/moderation/report-reasons", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User-ID", "37")
		req.Header.Set("X-User-Permissions", tc.permission)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		require.Equal(t, tc.status, res.Code, res.Body.String())
	}
}

func (s *queueProviderStub) Review(_ context.Context, id, actor uint, status, verdict string) (moderation.Case, error) {
	s.id, s.actor = id, actor
	return moderation.Case{ID: id, Status: status, Verdict: verdict}, nil
}

func TestAdminConfirmAcceptsNoBodyAndRejectsMalformedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		body string
		want int
	}{
		{"", http.StatusOK},
		{"{}", http.StatusOK},
		{"{", http.StatusUnprocessableEntity},
	} {
		provider := &queueProviderStub{}
		router := gin.New()
		NewModerationHandler(router.Group("/api/v2/admin"), ModerationHandlerDeps{
			UseCase: &usecases.Application{Review: usecases.NewReviewHandler(provider)}, Logger: zap.NewNop(),
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v2/admin/moderation/cases/3/confirm", strings.NewReader(tc.body))
		req.Header.Set("X-User-ID", "37")
		req.Header.Set("X-User-Permissions", "admin.moderation.review")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		require.Equal(t, tc.want, res.Code, tc.body)
		if tc.want == http.StatusOK {
			require.Equal(t, uint(37), provider.actor)
		}
	}
}

func TestAdminQueueUsesPermissionsAndAuthenticatedActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		method, path, permission string
		status                   int
	}{
		{http.MethodGet, "/api/v2/admin/moderation/queue", "admin.moderation.read", 200},
		{http.MethodPost, "/api/v2/admin/moderation/queue/3/take", "admin.moderation.take", 200},
		{http.MethodPost, "/api/v2/admin/moderation/queue/3/take", "admin.moderation.read", 403},
	} {
		t.Run(tc.method+tc.permission, func(t *testing.T) {
			provider := &queueProviderStub{}
			r := gin.New()
			NewModerationHandler(r.Group("/api/v2/admin"), ModerationHandlerDeps{UseCase: &usecases.Application{Queue: usecases.NewQueueHandler(provider)}, Logger: zap.NewNop()})
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("X-User-ID", "37")
			req.Header.Set("X-User-Name", "moderator")
			req.Header.Set("X-User-Permissions", tc.permission)
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			require.Equal(t, tc.status, res.Code, res.Body.String())
			if tc.status == 200 && tc.method == http.MethodPost {
				require.Equal(t, uint(37), provider.actor)
				require.Equal(t, uint(3), provider.id)
				require.Contains(t, res.Body.String(), `"id":99`)
			}
			if tc.method == http.MethodGet {
				require.Contains(t, res.Body.String(), `"reportsCount":12`)
			}
		})
	}
}
