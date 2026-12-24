package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

func getPermissions(t *testing.T, granted string) PermissionsResponse {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewPermissionHandler(r.Group("", pnlauth.WithPermissions()))

	req := httptest.NewRequest(http.MethodGet, "/permissions", nil)
	req.Header.Set("X-User-ID", "7")
	req.Header.Set("X-User-Permissions", granted)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var res PermissionsResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res
}

func TestPermissionsCatalog(t *testing.T) {
	res := getPermissions(t, permission.PostRead)
	require.Len(t, res.Items, len(permission.All))
	assert.False(t, res.Wildcard)

	for _, item := range res.Items {
		_, titled := permission.Sections[item.Section]
		assert.True(t, titled, "у раздела %q кода %s нет названия", item.Section, item.Code)
		assert.NotEmpty(t, item.Action, item.Code)
		assert.Equal(t, item.Code == permission.PostRead, item.Granted, item.Code)
	}
}

func TestPermissionsWildcardGrantsAll(t *testing.T) {
	res := getPermissions(t, "*")
	assert.True(t, res.Wildcard)
	for _, item := range res.Items {
		assert.True(t, item.Granted, item.Code)
	}
}
