package handlers

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

// Ответ Prometheus за неделю с шагом в 10 минут по всем сервисам —
// десятки килобайт; 8 МиБ хватает с запасом и не дают положить сервис.
const monitoringMaxBody = 8 << 20

// Loki отдаёт строки целиком: без потолка один запрос вытянул бы
// мегабайты логов. Панели хватает последних строк.
const lokiMaxLimit = 500

type MonitoringHandlerDeps struct {
	Logger        *zap.Logger
	PrometheusURL string
	LokiURL       string
	Timeout       time.Duration
}

type MonitoringHandler struct {
	client     *http.Client
	prometheus string
	loki       string
	logger     *zap.Logger
}

// NewMonitoringHandler регистрирует read-only прокси к Prometheus и Loki
// для раздела «Сервисы».
//
// Наружу уходят только GET на перечисленные эндпоинты и только строка
// запроса: заголовки панели (токен, X-User-*) до Prometheus и Loki не
// доходят, а остальной их API — админка, удаление серий — недоступен.
func NewMonitoringHandler(g *gin.RouterGroup, deps MonitoringHandlerDeps) {
	h := &MonitoringHandler{
		client:     &http.Client{Timeout: deps.Timeout},
		prometheus: strings.TrimRight(deps.PrometheusURL, "/"),
		loki:       strings.TrimRight(deps.LokiURL, "/"),
		logger:     deps.Logger,
	}

	r := g.Group("/monitoring", pnlauth.RequirePermission(permission.MonitoringRead))

	if h.prometheus != "" {
		p := r.Group("/prometheus/api/v1")
		p.GET("/query", h.forward(h.prometheus, "/api/v1/query", nil))
		p.GET("/query_range", h.forward(h.prometheus, "/api/v1/query_range", nil))
	}

	if h.loki != "" {
		r.GET("/loki/loki/api/v1/query_range",
			h.forward(h.loki, "/loki/api/v1/query_range", capLokiLimit))
	}
}

// capLokiLimit не даёт запросить больше lokiMaxLimit строк.
func capLokiLimit(query url.Values) {
	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit <= 0 || limit > lokiMaxLimit {
		query.Set("limit", strconv.Itoa(lokiMaxLimit))
	}
}

func (h *MonitoringHandler) forward(base, path string, adjust func(url.Values)) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Request.URL.Query()
		if adjust != nil {
			adjust(query)
		}

		status, contentType, body, err := h.get(c.Request.Context(), base+path+"?"+query.Encode())
		if err != nil {
			h.logger.Warn("monitoring source unavailable",
				zap.String("path", path),
				zap.Error(err),
			)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "monitoring source unavailable",
			})
			return
		}

		// Ответ отдаём как есть: при ошибке в запросе Prometheus объясняет
		// её в теле, и панели нужен именно этот текст.
		c.Data(status, contentType, body)
	}
}

func (h *MonitoringHandler) get(ctx context.Context, target string) (int, string, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Accept", "application/json")

	res, err := h.client.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, monitoringMaxBody+1))
	if err != nil {
		return 0, "", nil, err
	}
	if len(body) > monitoringMaxBody {
		return http.StatusRequestEntityTooLarge, "application/json",
			[]byte(`{"error":"monitoring response too large"}`), nil
	}

	contentType := res.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	return res.StatusCode, contentType, body, nil
}
