package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeCasesService struct {
	moderatorID uint
	status      cases.Status
}

func (f *fakeCasesService) GetCases(_ context.Context, _ cases.GetCasesParams) (pnlpagination.Response[cases.Model], error) {
	return pnlpagination.Response[cases.Model]{}, nil
}

func (f *fakeCasesService) GetCase(_ context.Context, id uint) (*cases.Model, error) {
	return &cases.Model{}, nil
}

func (f *fakeCasesService) ReviewCase(_ context.Context, _ uint, status cases.Status, moderatorID uint, verdict string) (*cases.Model, error) {
	f.status = status
	f.moderatorID = moderatorID
	return &cases.Model{Status: status}, nil
}

func TestReviewUsesAuthenticatedAdminID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeCasesService{}
	router := gin.New()
	group := router.Group("/api/v2/moderation")
	NewCasesHandler(group, CasesHandlerDeps{Service: service, Logger: zap.NewNop()})

	request := httptest.NewRequest(http.MethodPatch, "/api/v2/moderation/cases/12/status", strings.NewReader(`{"status":"confirmed"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-ID", "37")
	request.Header.Set("X-User-Admin", "true")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, uint(37), service.moderatorID)
	require.Equal(t, cases.Confirmed, service.status)
}

func TestReviewRejectsNonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewCasesHandler(router.Group("/api/v2/moderation"), CasesHandlerDeps{
		Service: &fakeCasesService{},
		Logger:  zap.NewNop(),
	})

	request := httptest.NewRequest(http.MethodPatch, "/api/v2/moderation/cases/12/status", strings.NewReader(`{"status":"confirmed"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-User-ID", "37")
	request.Header.Set("X-User-Admin", "false")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusForbidden, response.Code)
}

func TestActionEndpointsSetFixedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := map[string]cases.Status{
		"take":    cases.Pending,
		"confirm": cases.Confirmed,
		"reject":  cases.Rejected,
	}

	for action, want := range tests {
		t.Run(action, func(t *testing.T) {
			service := &fakeCasesService{}
			router := gin.New()
			NewCasesHandler(router.Group("/api/v2/moderation"), CasesHandlerDeps{Service: service, Logger: zap.NewNop()})

			request := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/cases/12/"+action, strings.NewReader(`{"verdict":"Решение"}`))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-User-ID", "37")
			request.Header.Set("X-User-Admin", "true")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			require.Equal(t, http.StatusOK, response.Code)
			require.Equal(t, want, service.status)
			require.Equal(t, uint(37), service.moderatorID)
		})
	}
}

func TestConfirmAcceptsNoBodyAndRejectsMalformedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		body string
		want int
	}{
		{"", http.StatusOK},
		{"{}", http.StatusOK},
		{"{", http.StatusUnprocessableEntity},
	} {
		service := &fakeCasesService{}
		router := gin.New()
		NewCasesHandler(router.Group("/api/v2/moderation"), CasesHandlerDeps{Service: service, Logger: zap.NewNop()})
		request := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/cases/12/confirm", strings.NewReader(tc.body))
		request.Header.Set("X-User-ID", "37")
		request.Header.Set("X-User-Admin", "true")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		require.Equal(t, tc.want, response.Code, tc.body)
	}
}

func TestCasesRequireModeratorRoleOrHigher(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := map[string]int{
		"user":       http.StatusForbidden,
		"":           http.StatusForbidden,
		"moderator":  http.StatusOK,
		"user,admin": http.StatusOK,
		"owner":      http.StatusOK,
	}

	for roles, want := range tests {
		t.Run(roles, func(t *testing.T) {
			service := &fakeCasesService{}
			router := gin.New()
			NewCasesHandler(router.Group("/api/v2/moderation"), CasesHandlerDeps{Service: service, Logger: zap.NewNop()})

			request := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/cases/12/take", nil)
			request.Header.Set("X-User-ID", "37")
			request.Header.Set("X-User-Roles", roles)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			require.Equal(t, want, response.Code)
		})
	}
}
