package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/utils"
)

type fakeUsers map[int64]string // id -> role

func (f fakeUsers) FindUserById(_ context.Context, id int64) (db.User, error) {
	role, ok := f[id]
	if !ok {
		return db.User{}, sql.ErrNoRows
	}
	return db.User{ID: id, Role: role}, nil
}

func serve(t *testing.T, users UserFinder, min roles.Role, userID int32) int {
	t.Helper()
	t.Setenv("TOKEN_SECRET", "test-secret")
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", JwtAuthMiddleware(users), RequireRole(min), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if userID != 0 {
		token, err := utils.GenerateToken(userID, 0)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: "__tkn__", Value: token})
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestRequireRole(t *testing.T) {
	users := fakeUsers{1: "admin", 2: "operator", 3: "viewer", 4: "bogus"}
	cases := []struct {
		name string
		user int32
		min  roles.Role
		want int
	}{
		{"admin on admin route", 1, roles.Admin, http.StatusOK},
		{"operator on admin route", 2, roles.Admin, http.StatusForbidden},
		{"operator on operator route", 2, roles.Operator, http.StatusOK},
		{"viewer on operator route", 3, roles.Operator, http.StatusForbidden},
		{"viewer on viewer route", 3, roles.Viewer, http.StatusOK},
		{"unknown role on viewer route", 4, roles.Viewer, http.StatusForbidden},
		{"removed user", 9, roles.Viewer, http.StatusUnauthorized},
		{"no session", 0, roles.Viewer, http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := serve(t, users, c.min, c.user); got != c.want {
				t.Errorf("status = %d, want %d", got, c.want)
			}
		})
	}
}

// Without JwtAuthMiddleware there is no role, so nothing is allowed.
func TestRequireRoleWithoutSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", RequireRole(roles.Viewer), func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
}
