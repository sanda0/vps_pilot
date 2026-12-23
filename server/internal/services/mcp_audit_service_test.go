package services

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"
)

func TestMcpAuditRecord(t *testing.T) {
	tokens, repo := newApiTokens(t)
	tok := mustCreateToken(t, tokens, 2, "laptop", "")
	who, err := tokens.Authenticate(context.Background(), tok.Token)
	if err != nil {
		t.Fatal(err)
	}
	s := NewMcpAuditService(context.Background(), repo)
	if err := s.Record(McpCall{
		User: who, Tool: "run_command", Arguments: `{"command":"build"}`,
		Result: McpResultRefused, Error: "needs operator", Duration: 1500 * time.Millisecond,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.Record(McpCall{User: who, Tool: "x", Result: "maybe"}); err == nil {
		t.Error("an unknown result was accepted")
	}

	// The entry outlives its user and token.
	if err := NewUserManagementService(context.Background(), repo).Delete(1, 2); err != nil {
		t.Fatal(err)
	}
	var userID sql.NullInt64
	var got [6]string
	var ms int64
	if err := repo.OperationalDB.QueryRow(`SELECT user_id, username, token_name, tool, arguments, result, error, duration_ms FROM mcp_calls`).
		Scan(&userID, &got[0], &got[1], &got[2], &got[3], &got[4], &got[5], &ms); err != nil {
		t.Fatal(err)
	}
	want := [6]string{"ops", "laptop", "run_command", `{"command":"build"}`, "refused", "needs operator"}
	if userID.Valid || got != want || ms != 1500 {
		t.Errorf("stored user_id %v, %q, %d ms; want NULL, %q, 1500 ms", userID, got, ms, want)
	}
}

func TestShorten(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want string
	}{
		{"abc", 3, "abc"},
		{"abcd", 3, "abc…"},
		{"aéé", 4, "aé…"}, // never cuts inside a character
		{"a\xffb", 10, "a\uFFFDb"},
		{strings.Repeat("a", 2000), maxMcpArguments, strings.Repeat("a", maxMcpArguments) + "…"},
	} {
		if got := shorten(c.in, c.max); got != c.want {
			t.Errorf("shorten(%.10q, %d) = %.20q, want %.20q", c.in, c.max, got, c.want)
		}
	}
}
