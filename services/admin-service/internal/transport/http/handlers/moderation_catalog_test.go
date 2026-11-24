package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	usecases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/moderation"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/moderation"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type catalogProviderStub struct {
	queueProviderStub
	calls int
	err   error
}

func (s *catalogProviderStub) GetReportReason(_ context.Context, id uint) (moderation.ReportReason, error) {
	s.calls++
	s.id = id
	return moderation.ReportReason{ID: id, Code: "spam", Title: "Спам"}, s.err
}
func (s *catalogProviderStub) UpdateReportReason(_ context.Context, id uint, title string) (moderation.ReportReason, error) {
	s.calls++
	s.id = id
	s.title = title
	return moderation.ReportReason{ID: id, Code: "spam", Title: title}, s.err
}
func (s *catalogProviderStub) DeleteReportReason(_ context.Context, id uint) error {
	s.calls++
	s.id = id
	return s.err
}
func (s *catalogProviderStub) GetVerdictTemplate(_ context.Context, id uint) (moderation.VerdictTemplate, error) {
	s.calls++
	s.id = id
	return moderation.VerdictTemplate{ID: id, Title: "Спам", Text: "Реклама", CreatedBy: 7}, s.err
}
func (s *catalogProviderStub) UpdateVerdictTemplate(_ context.Context, id uint, title, text string) (moderation.VerdictTemplate, error) {
	s.calls++
	s.id = id
	s.title = title
	s.text = text
	return moderation.VerdictTemplate{ID: id, Title: title, Text: text, CreatedBy: 7}, s.err
}
func (s *catalogProviderStub) DeleteVerdictTemplate(_ context.Context, id uint) error {
	s.calls++
	s.id = id
	return s.err
}

func TestModerationCatalogRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, resource := range []string{"report-reasons", "verdict-templates"} {
		for _, tc := range []struct {
			method, permission, id, body string
			status                       int
		}{
			{"GET", "admin.moderation.read", "9", "", 200},
			{"PATCH", "admin.moderation.review", "9", `{"title":"Новое","text":"Текст","createdBy":999}`, 200},
			{"DELETE", "admin.moderation.review", "9", "", 204},
			{"GET", "", "9", "", 403},
			{"PATCH", "admin.moderation.read", "9", `{"title":"Новое","text":"Текст"}`, 403},
			{"DELETE", "admin.moderation.read", "9", "", 403},
			{"GET", "admin.moderation.read", "0", "", 422},
			{"GET", "admin.moderation.read", "4294967296", "", 422},
			{"PATCH", "admin.moderation.review", "9", `{"title":""}`, 422},
			{"PATCH", "admin.moderation.review", "9", `{"title":"` + strings.Repeat("ж", 121) + `","text":"Текст"}`, 422},
			{"PATCH", "admin.moderation.review", "9", "{", 422},
			{"DELETE", "admin.moderation.review", "0", "", 422},
		} {
			t.Run(resource+tc.method+tc.permission+tc.id+tc.body, func(t *testing.T) {
				provider := &catalogProviderStub{}
				r := gin.New()
				NewModerationHandler(r.Group("/api/v2/admin"), ModerationHandlerDeps{UseCase: &usecases.Application{Queue: usecases.NewQueueHandler(provider)}, Logger: zap.NewNop()})
				req := httptest.NewRequest(tc.method, "/api/v2/admin/moderation/"+resource+"/"+tc.id, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-User-ID", "37")
				req.Header.Set("X-User-Permissions", tc.permission)
				res := httptest.NewRecorder()
				r.ServeHTTP(res, req)
				require.Equal(t, tc.status, res.Code, res.Body.String())
				if tc.status < 300 {
					require.Equal(t, 1, provider.calls)
					require.Equal(t, uint(9), provider.id)
					if tc.method == http.MethodPatch {
						require.Equal(t, "Новое", provider.title)
					}
					if tc.method == http.MethodDelete {
						require.Empty(t, res.Body.String())
					}
					if resource == "verdict-templates" && tc.method == http.MethodPatch {
						require.Contains(t, res.Body.String(), `"createdBy":7`)
					}
				} else {
					require.Zero(t, provider.calls)
				}
			})
		}
		for _, method := range []string{"GET", "PATCH", "DELETE"} {
			provider := &catalogProviderStub{err: apperror.NewNotFoundErrorByID(resource, 9)}
			r := gin.New()
			NewModerationHandler(r.Group("/api/v2/admin"), ModerationHandlerDeps{UseCase: &usecases.Application{Queue: usecases.NewQueueHandler(provider)}, Logger: zap.NewNop()})
			req := httptest.NewRequest(method, "/api/v2/admin/moderation/"+resource+"/9", strings.NewReader(`{"title":"t","text":"x"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-User-ID", "37")
			req.Header.Set("X-User-Permissions", "admin.moderation.read,admin.moderation.review")
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			require.Equal(t, 404, res.Code, res.Body.String())
		}
	}
}
