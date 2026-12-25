package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type queueStub struct {
	QueueService
	report cases.ReportInput
	calls  int
}

func (s *queueStub) Report(_ context.Context, report cases.ReportInput) error {
	s.report = report
	s.calls++
	return nil
}
func (s *queueStub) Take(_ context.Context, _, moderator uint) (*cases.Model, error) {
	return &cases.Model{ModeratorID: &moderator}, nil
}

func TestReportEndpointValidatesAndUsesAuthenticatedIdentity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, body, user string
		status           int
	}{
		{"mark", `{"entityType":"mark","entityId":42,"reasonId":1,"reporterId":999}`, "37", 202},
		{"comment", `{"entityType":"comment","entityId":81,"reasonId":1}`, "37", 202},
		{"guest", `{"entityType":"mark","entityId":42,"reasonId":1}`, "", 202},
		{"missing reason", `{"entityType":"mark","entityId":42}`, "37", 422},
		{"unknown", `{"entityType":"user","entityId":42,"reasonId":1}`, "37", 422},
		{"zero", `{"entityType":"mark","entityId":0,"reasonId":1}`, "37", 422},
		{"overflow", `{"entityType":"mark","entityId":4294967296,"reasonId":1}`, "37", 422},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &queueStub{}
			r := gin.New()
			require.NoError(t, r.SetTrustedProxies(nil))
			NewQueueHandler(r.Group("/api/v2/moderation", pnlauth.NotBanned()), svc, zap.NewNop())
			req := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/reports", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-User-ID", tc.user)
			req.Header.Set("X-User-Name", "reporter")
			req.Header.Set("X-Forwarded-For", "203.0.113.99")
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			require.Equal(t, tc.status, res.Code, res.Body.String())
			if tc.status == 202 {
				if tc.user == "" {
					require.Nil(t, svc.report.ReporterID)
				} else {
					require.Equal(t, uint(37), *svc.report.ReporterID)
				}
				require.Equal(t, "192.0.2.1", svc.report.ClientIP)
				require.Equal(t, 1, svc.calls)
			} else {
				require.Zero(t, svc.calls)
			}
		})
	}
}

func TestQueueClaimRequiresModerator(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, roles := range []string{"user", "moderator"} {
		r := gin.New()
		NewQueueHandler(r.Group("/api/v2/moderation"), &queueStub{}, zap.NewNop())
		req := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/queue/1/take", nil)
		req.Header.Set("X-User-ID", "37")
		req.Header.Set("X-User-Roles", roles)
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if roles == "moderator" {
			require.Equal(t, 200, res.Code)
		} else {
			require.Equal(t, 403, res.Code)
		}

	}
}

func TestReportUsesForwardedIPOnlyFromTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &queueStub{}
	r := gin.New()
	require.NoError(t, r.SetTrustedProxies([]string{"10.0.0.0/8"}))
	NewQueueHandler(r.Group("/api/v2/moderation"), svc, zap.NewNop())
	req := httptest.NewRequest(http.MethodPost, "/api/v2/moderation/reports", strings.NewReader(`{"entityType":"mark","entityId":1,"reasonId":1}`))
	req.RemoteAddr = "10.0.0.2:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.8")
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	require.Equal(t, 202, res.Code)
	require.Equal(t, "203.0.113.8", svc.report.ClientIP)
}
