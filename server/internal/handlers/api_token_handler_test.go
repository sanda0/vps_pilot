package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/middleware"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func TestApiTokenHandler(t *testing.T) {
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
	h := NewApiTokenHandler(services.NewApiTokenService(context.Background(), repo))

	// Same wiring as cmd/app: any signed-in user.
	r := gin.New()
	tokens := r.Group("/tokens", middleware.JwtAuthMiddleware(repo.Queries))
	tokens.GET("", h.List)
	tokens.POST("", h.Create)
	tokens.DELETE("/:id", h.Revoke)

	send := func(req *http.Request, wantCode int, wantBody string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if got := w.Body.String(); w.Code != wantCode || !strings.Contains(got, wantBody) {
			t.Fatalf("%s %s: got %d %s, want %d containing %s", req.Method, req.URL, w.Code, got, wantCode, wantBody)
		}
		return w
	}
	expect := func(as int32, method, path, body string, wantCode int, wantBody string) *httptest.ResponseRecorder {
		t.Helper()
		session, err := utils.GenerateToken(as, 0)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "__tkn__", Value: session})
		return send(req, wantCode, wantBody)
	}

	send(httptest.NewRequest("GET", "/tokens", nil), 401, "")
	expect(2, "GET", "/tokens", "", 200, `{"data":[]}`)

	w := expect(2, "POST", "/tokens", `{"name":"laptop"}`, 201, `"role":"viewer"`)
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var created struct {
		Data struct {
			ID    int64  `json:"id"`
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || !strings.HasPrefix(created.Data.Token, "vpspat_") {
		t.Fatalf("created %s, %v", w.Body, err)
	}
	expect(2, "POST", "/tokens", `{"name":"ci","expires_in_days":0}`, 201, `"expires_at":null`)
	expect(2, "POST", "/tokens", `{"name":"laptop"}`, 409, "already have")
	expect(2, "POST", "/tokens", `{"name":"x","role":"operator"}`, 400, "higher than your own")
	expect(2, "POST", "/tokens", `{"name":""}`, 400, "name must be")
	expect(2, "POST", "/tokens", `not json`, 400, "body must be JSON")

	list := expect(2, "GET", "/tokens", "", 200, `"name":"laptop"`).Body.String()
	if strings.Contains(list, "vpspat_") || strings.Contains(list, "hash") {
		t.Errorf("list leaks the token: %s", list)
	}

	// An API token doesn't sign in to the dashboard API.
	req := httptest.NewRequest("GET", "/tokens", nil)
	req.Header.Set("Authorization", "Bearer "+created.Data.Token)
	send(req, 401, "")

	// Not even an admin sees or revokes another user's tokens.
	path := fmt.Sprintf("/tokens/%d", created.Data.ID)
	expect(1, "GET", "/tokens", "", 200, `{"data":[]}`)
	expect(1, "DELETE", path, "", 404, "token not found")
	expect(2, "DELETE", path, "", 200, "token revoked")
	expect(2, "DELETE", path, "", 404, "token not found")
	expect(2, "DELETE", "/tokens/abc", "", 400, "invalid token ID")
}
