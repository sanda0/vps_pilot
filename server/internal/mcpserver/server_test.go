package mcpserver

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/services"
)

// testHub is an MCP server on a hub with one user, ops (an operator).
type testHub struct {
	*Server
	repo *db.Repo
	url  string
}

func newTestHub(t *testing.T) *testHub {
	t.Helper()
	op, ts, err := db.InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { op.Close(); ts.Close() })
	h := &testHub{repo: db.NewRepo(op, ts)}
	mustExec(t, op, `INSERT INTO users (id, username, email, password_hash, role) VALUES (1, 'ops', 'ops@example.com', 'x', 'operator')`)
	ctx := context.Background()
	h.Server = newServer("v0.0.0-test", services.NewApiTokenService(ctx, h.repo), services.NewMcpAuditService(ctx, h.repo))
	srv := httptest.NewServer(h.Handler())
	t.Cleanup(srv.Close)
	h.url = srv.URL
	return h
}

func mustExec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func (h *testHub) token(t *testing.T, role string) string {
	t.Helper()
	tok, err := h.tokens.Create(1, dto.CreateApiTokenRequest{Name: role, Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return tok.Token
}

func TestRequestsNeedAValidToken(t *testing.T) {
	h := newTestHub(t)
	token := h.token(t, "viewer")
	const body = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	send := func(method, auth, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, h.url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode, res.Header.Get("Content-Type")
	}
	for _, c := range []struct {
		name, method, auth, body string
		want                     int
	}{
		{"valid", "POST", "Bearer " + token, body, 200},
		{"none", "POST", "", body, 401},
		{"unknown", "POST", "Bearer vpspat_x", body, 401},
		{"not a stream", "GET", "Bearer " + token, "", 405},
		{"too big", "POST", "Bearer " + token, `"` + strings.Repeat("a", maxRequestBytes) + `"`, 413},
	} {
		got, contentType := send(c.method, c.auth, c.body)
		if got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
		if got == 200 && contentType != "application/json" {
			t.Errorf("%s: answered with %s, want plain JSON", c.name, contentType)
		}
	}
	mustExec(t, h.repo.OperationalDB, `DELETE FROM api_tokens`)
	if got, _ := send("POST", "Bearer "+token, body); got != 401 {
		t.Errorf("revoked: %d, want 401", got)
	}
	var n int
	if h.repo.OperationalDB.QueryRow(`SELECT COUNT(*) FROM mcp_calls`).Scan(&n); n != 0 {
		t.Errorf("%d audit entries without a tool call", n)
	}
}
