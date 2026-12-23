package mcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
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

// viaProxy sends requests as a reverse proxy on the hub's machine does: over
// loopback, with the public Host.
type viaProxy struct{ token string }

func (p viaProxy) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Host = "hub.example.com"
	r.Header.Set("Authorization", "Bearer "+p.token)
	return http.DefaultTransport.RoundTrip(r)
}

// connect signs in with an MCP client.
func (h *testHub) connect(t *testing.T, token string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: h.url, HTTPClient: &http.Client{Transport: viaProxy{token}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// call returns a tool's text content and whether it failed.
func call(t *testing.T, s *mcp.ClientSession, tool string, args any) (string, bool) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return err.Error(), true
	}
	if len(res.Content) == 0 {
		return "", res.IsError
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

type echo struct {
	Text string `json:"text"`
}

func addEcho(s *Server, name string, min roles.Role, ran *int) {
	addTool(s, min, readOnly(name, name, "test"), func(_ context.Context, _ *mcp.CallToolRequest, in echo) (*mcp.CallToolResult, echo, error) {
		*ran++
		if in.Text == "panic" {
			panic("boom")
		}
		return nil, in, nil
	})
}

func TestToolCallsAreCheckedAndRecorded(t *testing.T) {
	h := newTestHub(t)
	var ran int
	addEcho(h.Server, "read", roles.Viewer, &ran)
	addEcho(h.Server, "act", roles.Operator, &ran)
	viewer, operator := h.connect(t, h.token(t, "viewer")), h.connect(t, h.token(t, "operator"))

	steps := []struct {
		as      *mcp.ClientSession
		tool    string
		args    any
		wantRan int
		result  string
		text    string // in the answer; for a failure, in the audit log too
	}{
		{viewer, "read", echo{"secret output"}, 1, "ok", "secret output"},
		{viewer, "act", echo{"x"}, 0, "refused", "needs the operator role; this token has viewer"},
		{operator, "act", echo{"x"}, 1, "ok", "x"},
		{operator, "act", map[string]any{"text": 5}, 0, "error", "validating"},
		{operator, "nope", echo{"x"}, 0, "error", "nope"},
		{operator, "read", echo{"panic"}, 1, "error", "internal error"},
		{operator, "read", echo{"still up"}, 1, "ok", "still up"},
	}
	for i, st := range steps {
		ran = 0
		text, failed := call(t, st.as, st.tool, st.args)
		if ran != st.wantRan || failed != (st.result != "ok") || !strings.Contains(text, st.text) {
			t.Errorf("step %d, %s: ran %d times, failed %v, %q; want %d, result %s, %q", i, st.tool, ran, failed, text, st.wantRan, st.result, st.text)
		}
		var user, tokenName, tool, args, result, msg string
		var n int
		if err := h.repo.OperationalDB.QueryRow(`SELECT COUNT(*) OVER (), username, token_name, tool, arguments, result, error
			FROM mcp_calls ORDER BY id DESC LIMIT 1`).Scan(&n, &user, &tokenName, &tool, &args, &result, &msg); err != nil {
			t.Fatal(err)
		}
		sent, _ := json.Marshal(st.args)
		if n != i+1 || user != "ops" || tool != st.tool || args != string(sent) || result != st.result {
			t.Errorf("step %d: entry %d is %s %s %s %s; want %s %s %s", i, n, user, tool, args, result, st.tool, sent, st.result)
		}
		if failed != strings.Contains(msg, st.text) {
			t.Errorf("step %d: recorded error %q for answer %q", i, msg, text)
		}
	}

	// A demotion applies to the next call.
	mustExec(t, h.repo.OperationalDB, `UPDATE users SET role = 'viewer' WHERE id = 1`)
	if text, failed := call(t, operator, "act", echo{"x"}); !failed || !strings.Contains(text, "this token has viewer") {
		t.Errorf("after a demotion: failed %v, %q", failed, text)
	}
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
