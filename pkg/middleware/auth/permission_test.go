package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPermissionsHas(t *testing.T) {
	p := ParsePermissions("admin.user.read, chat.ban@chat:12,,")

	cases := []struct {
		code, scope string
		want        bool
	}{
		{"admin.user.read", "", true},
		{"admin.user.read", "chat:1", true},
		{"chat.ban", "", false},
		{"chat.ban", "chat:12", true},
		{"chat.ban", "chat:13", false},
		{"admin.user.ban", "", false},
	}
	for _, tc := range cases {
		if got := p.Has(tc.code, tc.scope); got != tc.want {
			t.Errorf("Has(%q, %q) = %v, want %v", tc.code, tc.scope, got, tc.want)
		}
	}

	if !ParsePermissions("*").Has("anything.at.all", "") {
		t.Error("wildcard must grant everything")
	}
	if ParsePermissions("").Has("admin.user.read", "") {
		t.Error("empty header must grant nothing")
	}
}

func serve(mw gin.HandlerFunc, headers map[string]string) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", mw, func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequirePermission(t *testing.T) {
	user := func(perms string) map[string]string {
		return map[string]string{"X-User-ID": "5", "X-User-Permissions": perms}
	}

	cases := []struct {
		name    string
		mw      gin.HandlerFunc
		headers map[string]string
		want    int
	}{
		{"no user id", RequirePermission("a.b.c"), map[string]string{"X-User-Permissions": "*"}, http.StatusUnauthorized},
		{"granted", RequirePermission("a.b.c"), user("a.b.c"), http.StatusOK},
		{"wildcard", RequirePermission("a.b.c", "x.y.z"), user("*"), http.StatusOK},
		{"missing one of all", RequirePermission("a.b.c", "x.y.z"), user("a.b.c"), http.StatusForbidden},
		{"scoped does not grant global", RequirePermission("a.b.c"), user("a.b.c@chat:1"), http.StatusForbidden},
		{"any granted", RequireAnyPermission("a.b.c", "x.y.z"), user("x.y.z"), http.StatusOK},
		{"any denied", RequireAnyPermission("a.b.c", "x.y.z"), user("q.w.e"), http.StatusForbidden},
		{"admin flag alone is not enough", RequirePermission("a.b.c"), map[string]string{"X-User-ID": "5", "X-User-Admin": "true"}, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := serve(tc.mw, tc.headers); got != tc.want {
				t.Fatalf("status = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestWithPermissionsExposesSetToHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var scoped bool
	var roles []string
	r.GET("/", WithPermissions(), func(c *gin.Context) {
		scoped = GetPermissions(c).Has("chat.ban", "chat:12")
		roles = GetRoles(c)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-User-ID", "5")
	req.Header.Set("X-User-Permissions", "chat.ban@chat:12")
	req.Header.Set("X-User-Roles", "user,moderator@chat:12")
	r.ServeHTTP(httptest.NewRecorder(), req)

	if !scoped || len(roles) != 2 {
		t.Fatalf("scoped=%v roles=%v", scoped, roles)
	}
}

func TestRequireModerator(t *testing.T) {
	user := func(roles, admin string) map[string]string {
		return map[string]string{"X-User-ID": "5", "X-User-Roles": roles, "X-User-Admin": admin}
	}

	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"no user id", map[string]string{"X-User-Roles": "moderator"}, http.StatusUnauthorized},
		{"plain user", user("user", "false"), http.StatusForbidden},
		{"no roles", user("", "false"), http.StatusForbidden},
		{"moderator", user("user,moderator", "false"), http.StatusOK},
		{"admin", user("admin", "false"), http.StatusOK},
		{"owner", user("owner", "false"), http.StatusOK},
		{"superuser flag", user("", "true"), http.StatusOK},
		{"scoped moderator is not global", user("user,moderator@chat:1", "false"), http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := serve(RequireModerator(), tc.headers); got != tc.want {
				t.Fatalf("status = %d, want %d", got, tc.want)
			}
		})
	}
}
