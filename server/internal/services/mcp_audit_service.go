package services

import (
	"context"
	"database/sql"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
)

// Results of an MCP tool call, as stored in mcp_calls.result.
const (
	McpResultOK      = "ok"
	McpResultRefused = "refused" // the token's role doesn't allow the tool
	McpResultError   = "error"
)

const (
	maxMcpTool      = 128  // bytes; clients can ask for tools that don't exist
	maxMcpArguments = 1024 // bytes
	maxMcpError     = 512  // bytes
)

// McpCall is a finished tool call. It has no field for the tool's output,
// which must not be stored.
type McpCall struct {
	User      ApiTokenUser
	Tool      string
	Arguments string // JSON as the client sent it
	Result    string
	Error     string
	Duration  time.Duration
}

// McpAuditService keeps the audit log of MCP tool calls; see docs/MCP.md.
// Old entries are trimmed by the db package's retention service.
type McpAuditService interface {
	Record(call McpCall) error
	// List returns recorded calls, newest first.
	List(filter dto.McpCallFilter) (dto.McpCallPage, error)
}

type mcpAuditService struct {
	ctx  context.Context
	repo *db.Repo
}

func NewMcpAuditService(ctx context.Context, repo *db.Repo) McpAuditService {
	return &mcpAuditService{ctx: ctx, repo: repo}
}

// Record uses the hub's context, not the request's, so a call is logged even
// if its client has gone away.
func (s *mcpAuditService) Record(call McpCall) error {
	return s.repo.Queries.InsertMcpCall(s.ctx, db.InsertMcpCallParams{
		UserID:     sql.NullInt64{Int64: call.User.UserID, Valid: call.User.UserID != 0},
		Username:   call.User.Username,
		TokenName:  call.User.TokenName,
		Tool:       shorten(call.Tool, maxMcpTool),
		Arguments:  shorten(call.Arguments, maxMcpArguments),
		Result:     call.Result,
		Error:      shorten(call.Error, maxMcpError),
		DurationMs: call.Duration.Milliseconds(),
	})
}

func (s *mcpAuditService) List(f dto.McpCallFilter) (dto.McpCallPage, error) {
	before := f.Before
	if before <= 0 {
		before = math.MaxInt64
	}
	// One more than asked for tells whether there is a next page.
	rows, err := s.repo.Queries.ListMcpCalls(s.ctx, db.ListMcpCallsParams{
		Before: before, Username: f.Username, Tool: f.Tool, Result: f.Result, Limit: f.Limit + 1,
	})
	if err != nil {
		return dto.McpCallPage{}, err
	}
	page := dto.McpCallPage{Calls: make([]dto.McpCallDto, 0, len(rows))}
	for i, r := range rows {
		if int64(i) == f.Limit {
			page.Next = &page.Calls[i-1].ID
			break
		}
		page.Calls = append(page.Calls, dto.NewMcpCallDto(r))
	}
	return page, nil
}

// shorten cuts s to at most max bytes of valid UTF-8, plus "…" if it was cut.
func shorten(s string, max int) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max] + "…"
}
