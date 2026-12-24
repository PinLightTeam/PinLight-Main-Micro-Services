package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

// NewPermissionHandler регистрирует каталог прав панели.
//
// Без отдельного права, как и /me: каталог не секрет, а понять, чего
// не хватает для раздела, нужно и тому, у кого прав нет совсем.
func NewPermissionHandler(g *gin.RouterGroup) {
	g.GET("/permissions", listPermissions)
}

type PermissionResponse struct {
	Code        string `json:"code"`
	Service     string `json:"service"`
	Section     string `json:"section"`
	SectionName string `json:"sectionName"`
	Action      string `json:"action"`
	Description string `json:"description"`
	// granted — право есть у текущего пользователя (с учётом "*").
	Granted bool `json:"granted"`
}

type PermissionsResponse struct {
	Items []PermissionResponse `json:"items"`
	// wildcard — у пользователя "*": разрешено всё, включая будущие коды.
	Wildcard bool `json:"wildcard"`
}

// listPermissions отдаёт коды в порядке permission.All: он сгруппирован
// по разделам, и панель показывает их в том же порядке.
func listPermissions(c *gin.Context) {
	granted := pnlauth.GetPermissions(c)
	_, wildcard := granted["*"]

	items := make([]PermissionResponse, 0, len(permission.All))
	for _, p := range permission.All {
		section, action := splitCode(p.Code)
		name := permission.Sections[section]
		if name == "" {
			name = section
		}
		items = append(items, PermissionResponse{
			Code:        p.Code,
			Service:     permission.Service,
			Section:     section,
			SectionName: name,
			Action:      action,
			Description: p.Description,
			Granted:     granted.Has(p.Code, ""),
		})
	}

	c.JSON(http.StatusOK, PermissionsResponse{Items: items, Wildcard: wildcard})
}

// splitCode разбирает admin.<ресурс>.<действие>.
func splitCode(code string) (section, action string) {
	parts := strings.SplitN(code, ".", 3)
	if len(parts) < 3 {
		return code, ""
	}
	return parts[1], parts[2]
}
