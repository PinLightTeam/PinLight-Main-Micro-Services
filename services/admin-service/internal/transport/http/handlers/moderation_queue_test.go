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
	id, actor uint
}

func (s *queueProviderStub) ListQueue(context.Context, moderation.ListParams) (moderation.QueuePage, error) {
	return moderation.QueuePage{Items: []moderation.QueueItem{{ID: 3, ReportsCount: 12}}, Total: 1, Page: 1, PageSize: 20}, nil
}
func (s *queueProviderStub) TakeQueue(_ context.Context, id, actor uint) (moderation.Case, error) {
	s.id, s.actor = id, actor
	return moderation.Case{ID: 99, Status: "pending", ModeratorID: actor}, nil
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
