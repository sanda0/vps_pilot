package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/middleware"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func TestMcpCallHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("TOKEN_SECRET", "test-secret")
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
	audit := services.NewMcpAuditService(context.Background(), repo)
	r := gin.New()
	r.GET("/mcp-calls", middleware.JwtAuthMiddleware(repo.Queries), middleware.RequireRole(roles.Admin), NewMcpCallHandler(audit).List)

	get := func(as int32, query string, wantCode int) (page dto.McpCallPage, body string) {
		t.Helper()
		session, err := utils.GenerateToken(as, 0)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", "/mcp-calls"+query, nil)
		req.AddCookie(&http.Cookie{Name: "__tkn__", Value: session})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != wantCode {
			t.Fatalf("GET %s as %d: %d %s, want %d", query, as, w.Code, w.Body, wantCode)
		}
		json.Unmarshal(w.Body.Bytes(), &page)
		return page, w.Body.String()
	}
	record := func(user, tool, result, msg string) {
		t.Helper()
		if err := audit.Record(services.McpCall{
			User: services.ApiTokenUser{Username: user, TokenName: "laptop"}, Tool: tool, Arguments: `{}`,
			Result: result, Error: msg, Duration: 5 * time.Millisecond,
		}); err != nil {
			t.Fatal(err)
		}
	}

	get(2, "", http.StatusForbidden)
	if _, body := get(1, "", http.StatusOK); body != `{"data":[],"next":null}` {
		t.Errorf("empty log: %s", body)
	}

	record("ops", "list_nodes", "ok", "")            // 1
	record("ops", "run_command", "ok", "")           // 2
	record("eve", "run_command", "refused", "no")    // 3
	record("ops", "run_command", "error", "offline") // 4
	record("eve", "list_nodes", "ok", "")            // 5

	page, _ := get(1, "?limit=1&result=error", http.StatusOK)
	want := dto.McpCallDto{ID: 4, Username: "ops", TokenName: "laptop", Tool: "run_command", Arguments: "{}", Result: "error", Error: "offline", DurationMs: 5}
	if len(page.Calls) != 1 || page.Calls[0].CreatedAt == 0 {
		t.Fatalf("errors: %+v", page)
	}
	page.Calls[0].CreatedAt = 0
	if page.Calls[0] != want {
		t.Errorf("entry %+v, want %+v", page.Calls[0], want)
	}

	for query, want := range map[string]string{
		"":                                    "[5 4 3 2 1] last",
		"?limit=2":                            "[5 4] next 4",
		"?limit=2&before=4":                   "[3 2] next 2",
		"?limit=2&before=2":                   "[1] last",
		"?limit=5":                            "[5 4 3 2 1] last",
		"?limit=0":                            "[5 4 3 2 1] last", // the default
		"?username=ops":                       "[4 2 1] last",
		"?username=ops&tool=run_command":      "[4 2] last",
		"?tool=run_command&limit=1&result=ok": "[2] last",
		"?username=nobody":                    "[] last",
	} {
		page, _ := get(1, query, http.StatusOK)
		ids := []int64{}
		for _, c := range page.Calls {
			ids = append(ids, c.ID)
		}
		got := fmt.Sprint(ids, " last")
		if page.Next != nil {
			got = fmt.Sprint(ids, " next ", *page.Next)
		}
		if got != want {
			t.Errorf("GET %s: %s, want %s", query, got, want)
		}
	}
	for _, query := range []string{"?result=maybe", "?before=x", "?before=-1"} {
		get(1, query, http.StatusBadRequest)
	}
}
