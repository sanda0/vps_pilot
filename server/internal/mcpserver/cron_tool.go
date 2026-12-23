package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

const (
	defaultCronRuns = 5
	maxCronRuns     = 50 // the hub keeps the last 50 of each job
)

type cronRunsInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
	Command   string `json:"command" jsonschema:"the cron job's command name, from get_project"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"how many to list, newest first; default 5, at most 50. Fewer runs leave more room for each one's output"`
}

type cronRun struct {
	ScheduledAt string `json:"scheduled_at"`
	Status      string `json:"status" jsonschema:"exited, timeout, skipped, rejected or failed; see exit_code for whether an exited command succeeded"`
	ExitCode    *int64 `json:"exit_code,omitempty"`
	Error       string `json:"error,omitempty"`
	RunAs       string `json:"run_as,omitempty" jsonschema:"the server's user that ran it"`
	DurationMs  int64  `json:"duration_ms,omitempty"`
	untrustedOutput
}

type cronRunList struct {
	Runs []cronRun `json:"runs"`
}

// newCronRuns shares maxOutput equally between the runs.
func newCronRuns(rows []dto.CronRunDto) cronRunList {
	out := cronRunList{Runs: make([]cronRun, len(rows))}
	for i, r := range rows {
		out.Runs[i] = cronRun{
			ScheduledAt: utcTime(r.ScheduledAt), Status: r.Status, ExitCode: r.ExitCode, Error: r.Error,
			RunAs: r.RunAs, DurationMs: r.DurationMs, untrustedOutput: tail(r.Output, maxOutput/len(rows)),
		}
		// The agent sends only the end of a long output.
		out.Runs[i].Cut = out.Runs[i].Cut || r.Truncated
	}
	return out
}

func addCronRunsTool(s *Server, cron services.CronService) {
	addTool(s, roles.Viewer, readOnly("list_cron_runs", "List cron runs",
		"List the latest scheduled runs of one of a project's cron jobs with the end of their output, newest first."),
		func(_ context.Context, _ *mcp.CallToolRequest, in cronRunsInput) (*mcp.CallToolResult, cronRunList, error) {
			if in.Command == "" {
				return nil, cronRunList{}, services.ErrCronCommandRequired
			}
			rows, err := cron.ListRuns(in.ProjectID, in.Command, historyLimit(in.Limit, defaultCronRuns, maxCronRuns), 0)
			if err != nil {
				return nil, cronRunList{}, projectError("list cron runs", err)
			}
			return nil, newCronRuns(rows), nil
		})
}
