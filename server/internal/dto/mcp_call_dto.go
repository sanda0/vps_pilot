package dto

import "github.com/sanda0/vps_pilot/internal/db"

// McpCallDto is one entry of the MCP audit log.
type McpCallDto struct {
	ID         int64  `json:"id"`
	Username   string `json:"username"`
	TokenName  string `json:"token_name"`
	Tool       string `json:"tool"`
	Arguments  string `json:"arguments"` // JSON, but cut short if it was long
	Result     string `json:"result"`    // ok, refused or error
	Error      string `json:"error"`
	DurationMs int64  `json:"duration_ms"`
	CreatedAt  int64  `json:"created_at"`
}

func NewMcpCallDto(c db.McpCall) McpCallDto {
	return McpCallDto{
		ID: c.ID, Username: c.Username, TokenName: c.TokenName, Tool: c.Tool, Arguments: c.Arguments,
		Result: c.Result, Error: c.Error, DurationMs: c.DurationMs, CreatedAt: c.CreatedAt,
	}
}

// McpCallFilter picks a page of the audit log. Empty fields match
// everything; Before 0 is the first page.
type McpCallFilter struct {
	Before   int64
	Limit    int64
	Username string
	Tool     string
	Result   string
}

// McpCallPage is a page of calls, newest first.
type McpCallPage struct {
	Calls []McpCallDto `json:"data"`
	// Next is the before of the next page, null on the last one.
	Next *int64 `json:"next"`
}
