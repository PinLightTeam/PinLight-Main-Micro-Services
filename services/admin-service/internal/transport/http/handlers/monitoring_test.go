package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

// upstream запоминает последний запрос, который дошёл до «Prometheus».
type upstream struct {
	server *httptest.Server
	last   *http.Request
}

func newUpstream(t *testing.T) *upstream {
	t.Helper()
	u := &upstream{}
	u.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.last = r
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	t.Cleanup(u.server.Close)
	return u
}

func monitoringRouter(prometheusURL, lokiURL string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewMonitoringHandler(r.Group("/api/v2/admin"), MonitoringHandlerDeps{
		Logger:        zap.NewNop(),
		PrometheusURL: prometheusURL,
		LokiURL:       lokiURL,
		Timeout:       time.Second,
	})
	return r
}

func get(r *gin.Engine, target, perms string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Header.Set("X-User-ID", "1")
	req.Header.Set("X-User-Permissions", perms)
	req.Header.Set("Authorization", "Bearer secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestMonitoringProxiesQueryWithoutHeaders(t *testing.T) {
	prom := newUpstream(t)
	r := monitoringRouter(prom.server.URL, "")

	w := get(r, "/api/v2/admin/monitoring/prometheus/api/v1/query?query=up", permission.MonitoringRead)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if prom.last == nil || prom.last.URL.Path != "/api/v1/query" {
		t.Fatalf("upstream path = %v, want /api/v1/query", prom.last)
	}
	if got := prom.last.URL.Query().Get("query"); got != "up" {
		t.Errorf("query = %q, want up", got)
	}
	// Токен и права панели не должны уходить в Prometheus.
	if h := prom.last.Header.Get("Authorization"); h != "" {
		t.Errorf("Authorization leaked upstream: %q", h)
	}
	if h := prom.last.Header.Get("X-User-Permissions"); h != "" {
		t.Errorf("X-User-Permissions leaked upstream: %q", h)
	}
}

func TestMonitoringRequiresPermission(t *testing.T) {
	prom := newUpstream(t)
	r := monitoringRouter(prom.server.URL, "")

	w := get(r, "/api/v2/admin/monitoring/prometheus/api/v1/query?query=up", "admin.user.read")

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
	if prom.last != nil {
		t.Error("request without permission reached upstream")
	}
}

func TestMonitoringExposesOnlyReadEndpoints(t *testing.T) {
	prom := newUpstream(t)
	r := monitoringRouter(prom.server.URL, "")

	for _, path := range []string{
		"/api/v2/admin/monitoring/prometheus/api/v1/admin/tsdb/delete_series",
		"/api/v2/admin/monitoring/prometheus/api/v1/series",
	} {
		if w := get(r, path, "*"); w.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", path, w.Code)
		}
	}
}

func TestMonitoringCapsLokiLimit(t *testing.T) {
	loki := newUpstream(t)
	r := monitoringRouter("", loki.server.URL)

	get(r, "/api/v2/admin/monitoring/loki/loki/api/v1/query_range?query=%7Ba%3D%22b%22%7D&limit=100000", "*")

	if loki.last == nil {
		t.Fatal("request did not reach Loki")
	}
	if got := loki.last.URL.Query().Get("limit"); got != "500" {
		t.Errorf("limit = %q, want 500", got)
	}
}

func TestMonitoringUnavailableUpstream(t *testing.T) {
	r := monitoringRouter("http://127.0.0.1:1", "")

	w := get(r, "/api/v2/admin/monitoring/prometheus/api/v1/query?query=up", "*")

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
}
