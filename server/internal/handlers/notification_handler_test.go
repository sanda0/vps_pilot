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
	"github.com/sanda0/vps_pilot/internal/tcpserver"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func TestNotificationHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("TOKEN_SECRET", "test-secret")
	t.Setenv("MAIL_HOST", "")
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	if _, err := op.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES
		(1, 'admin', 'admin@example.com', 'x', 'admin'), (2, 'ops', 'ops@example.com', 'x', 'operator')`); err != nil {
		t.Fatal(err)
	}
	repo := db.NewRepo(op, ts)
	h := NewNotificationHandler(services.NewNotificationService(context.Background(), repo, tcpserver.Notifier{}))

	// Same wiring as cmd/app: signed in, then admin-only.
	r := gin.New()
	g := r.Group("/notifications", middleware.JwtAuthMiddleware(repo.Queries), middleware.RequireRole(roles.Admin))
	g.GET("", h.List)
	g.POST("", h.Create)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
	g.POST("/:id/test", h.Test)

	expect := func(as int32, method, path, body string, wantCode int, wantBody string) {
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
	}

	// Operators can't read webhook URLs or change where alerts go.
	expect(2, "GET", "/notifications", "", 403, "your role does not allow this")
	expect(2, "POST", "/notifications", `{"kind":"email","target":"x@example.com"}`, 403, "")

	expect(1, "POST", "/notifications", `{"kind":"email","target":"alerts@example.com"}`, 201, `"id":1,"kind":"email","target":"alerts@example.com","enabled":true`)
	expect(1, "POST", "/notifications", `{"kind":"slack","target":"https://127.0.0.1:1/x"}`, 201, `"id":2`)
	expect(1, "POST", "/notifications", `{"kind":"email","target":"alerts@example.com"}`, 409, "already in the list")
	expect(1, "POST", "/notifications", `{"kind":"discord","target":"http://example.com"}`, 400, "https://")
	expect(1, "POST", "/notifications", `nope`, 400, "body must be JSON")
	expect(1, "GET", "/notifications", "", 200, `"email_configured":false`)

	expect(1, "PUT", "/notifications/1", `{"enabled":false}`, 200, `"enabled":false`)
	expect(1, "PUT", "/notifications/9", `{"enabled":false}`, 404, "not found")
	expect(1, "PUT", "/notifications/x", `{"enabled":false}`, 400, "invalid destination ID")

	// Email without MAIL_* settings, and a webhook nothing listens on, both
	// say why.
	expect(1, "POST", "/notifications/1/test", "", 502, "MAIL_HOST")
	expect(1, "POST", "/notifications/2/test", "", 502, "test message not sent: Post")

	expect(1, "DELETE", "/notifications/1", "", 200, "destination removed")
	expect(1, "DELETE", "/notifications/1", "", 404, "not found")
}
