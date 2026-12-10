package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/middleware"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func TestUserHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("TOKEN_SECRET", "test-secret")
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	if _, err := op.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES
		(1, 'admin', 'admin@example.com', 'x', 'admin'), (2, 'view', 'view@example.com', 'x', 'viewer')`); err != nil {
		t.Fatal(err)
	}
	repo := db.NewRepo(op, ts)
	h := NewUserHandler(services.NewUserManagementService(context.Background(), repo))

	// Same wiring as cmd/app: signed in, then admin-only.
	r := gin.New()
	users := r.Group("/users", middleware.JwtAuthMiddleware(repo.Queries), middleware.RequireRole(roles.Admin))
	users.GET("", h.List)
	users.POST("", h.Create)
	users.PUT("/:id/role", h.UpdateRole)
	users.PUT("/:id/password", h.ResetPassword)
	users.DELETE("/:id", h.Delete)

	expect := func(as int32, method, path, body string, wantCode int, wantBody string) string {
		t.Helper()
		token, err := utils.GenerateToken(as, 0)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "__tkn__", Value: token})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if got := w.Body.String(); w.Code != wantCode || !strings.Contains(got, wantBody) {
			t.Fatalf("%s %s as %d: got %d %s, want %d containing %s", method, path, as, w.Code, got, wantCode, wantBody)
		}
		return w.Body.String()
	}

	expect(2, "GET", "/users", "", 403, "your role does not allow this")
	expect(2, "POST", "/users", `{"username":"x","email":"x@example.com","password":"longenough","role":"admin"}`, 403, "")

	expect(1, "POST", "/users", `{"username":"ops","email":"ops@example.com","password":"longenough","role":"operator"}`,
		201, `"username":"ops","email":"ops@example.com","role":"operator"`)
	expect(1, "POST", "/users", `{"username":"ops","email":"o2@example.com","password":"longenough","role":"viewer"}`, 409, "already exists")
	expect(1, "POST", "/users", `{"username":"x","email":"x@example.com","password":"short","role":"viewer"}`, 400, "password must be 8 to 72")
	expect(1, "POST", "/users", `not json`, 400, "body must be JSON")

	if list := expect(1, "GET", "/users", "", 200, `"username":"view"`); strings.Contains(list, "password") {
		t.Fatalf("user list leaks password data: %s", list)
	}

	expect(1, "PUT", "/users/2/role", `{"role":"operator"}`, 200, `"role":"operator"`)
	expect(1, "PUT", "/users/2/role", `{"role":"root"}`, 400, "role must be")
	expect(1, "PUT", "/users/1/role", `{"role":"viewer"}`, 409, "your own role")
	expect(1, "PUT", "/users/99/role", `{"role":"viewer"}`, 404, "user not found")
	expect(1, "PUT", "/users/abc/role", `{"role":"viewer"}`, 400, "invalid user ID")

	// A reset ends the user's sessions: their old token (version 0) stops
	// working and one with the new version is accepted.
	expect(1, "PUT", "/users/2/password", `{"password":"short"}`, 400, "password must be")
	expect(1, "PUT", "/users/99/password", `{"password":"longenough"}`, 404, "user not found")
	if _, err := op.Exec(`UPDATE users SET role = 'admin' WHERE id = 2`); err != nil { // so 2 can call /users
		t.Fatal(err)
	}
	expect(2, "GET", "/users", "", 200, "")
	expect(1, "PUT", "/users/2/password", `{"password":"longenough"}`, 200, "sessions have ended")
	expect(2, "GET", "/users", "", 401, "")
	var sv int64
	if err := op.QueryRow(`SELECT session_version FROM users WHERE id = 2`).Scan(&sv); err != nil || sv != 1 {
		t.Fatalf("session_version = %d, %v; want 1", sv, err)
	}

	expect(1, "DELETE", "/users/1", "", 409, "remove yourself")
	expect(1, "DELETE", "/users/2", "", 200, "user removed")
	expect(1, "DELETE", "/users/2", "", 404, "user not found")
	// The removed user's session stops working at once.
	expect(2, "GET", "/users", "", 401, "")
}
