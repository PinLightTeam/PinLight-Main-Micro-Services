package auth

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/rbac"
)

// RequireModerator пускает пользователей с ролью moderator или выше.
// Роли приходят от auth-бэкенда в X-User-Roles; суперпользователь
// (X-User-Admin) проходит независимо от ролей.
func RequireModerator() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := loadPermissions(c); !ok {
			return
		}
		isSuperuser, _ := strconv.ParseBool(c.GetHeader("X-User-Admin"))
		if !rbac.IsModeratorOrHigher(GetRoles(c), isSuperuser) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":  "forbidden",
				"detail": "moderator role required",
			})
			return
		}
		if isSuperuser {
			c.Set(UserIsAdminKey, true)
		}
		c.Next()
	}
}
