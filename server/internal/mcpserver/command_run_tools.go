package mcpserver

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

type historyInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"how many to list, newest first; default 20, at most 100"`
}

type runInput struct {
	RunID string `json:"run_id" jsonschema:"the run's ID, from list_command_runs"`
}

type commandRun struct {
	ID          string `json:"id"`
	Command     string `json:"command"`
	CommandLine string `json:"command_line"`
	Status      string `json:"status" jsonschema:"running, exited, timeout, cancelled, rejected, failed or lost; see exit_code for whether an exited command succeeded"`
	ExitCode    *int64 `json:"exit_code,omitempty"`
	Error       string `json:"error,omitempty"`
	StartedBy   string `json:"started_by"`
	RunAs       string `json:"run_as,omitempty" jsonschema:"the server's user that ran it"`
	StartedAt   string `json:"started_at"`
	FinishedAt  string `json:"finished_at,omitempty"`
	DurationMs  int64  `json:"duration_ms,omitempty"`
}

type commandRunList struct {
	Runs []commandRun `json:"runs"`
}

type commandRunDetails struct {
	commandRun
	NodeID      int64  `json:"node_id"`
	ProjectName string `json:"project_name"`
	untrustedOutput
	// The agent stops sending after 4 MiB.
	Truncated bool `json:"output_truncated,omitempty" jsonschema:"the command wrote more than the hub stores, so the output's real end is missing"`
}

func newCommandRun(r dto.CommandRunDto) commandRun {
	out := commandRun{
		ID: r.ID, Command: r.Command, CommandLine: r.CommandLine, Status: r.Status, ExitCode: r.ExitCode, Error: r.Error,
		StartedBy: r.Username, RunAs: r.RunAs, StartedAt: utcTime(r.StartedAt), DurationMs: r.DurationMs,
	}
	if r.FinishedAt != nil {
		out.FinishedAt = utcTime(*r.FinishedAt)
	}
	return out
}

func newCommandRunDetails(r dto.CommandRunDto, chunks []dto.CommandOutputDto) commandRunDetails {
	var text strings.Builder
	for _, c := range chunks {
		text.WriteString(c.Data)
	}
	return commandRunDetails{
		commandRun: newCommandRun(r), NodeID: r.NodeID, ProjectName: r.ProjectName,
		untrustedOutput: tail(text.String(), maxOutput), Truncated: r.Truncated,
	}
}

func addCommandRunTools(s *Server, runs services.CommandRunService) {
	addTool(s, roles.Viewer, readOnly("list_command_runs", "List command runs",
		"List the commands started from VPS Pilot in a project, newest first. Scheduled runs are in list_cron_runs."),
		func(_ context.Context, _ *mcp.CallToolRequest, in historyInput) (*mcp.CallToolResult, commandRunList, error) {
			rows, err := runs.ListByProject(in.ProjectID, historyLimit(in.Limit, defaultHistory, maxHistory), 0)
			if err != nil {
				return nil, commandRunList{}, projectError("list command runs", err)
			}
			out := commandRunList{Runs: make([]commandRun, len(rows))}
			for i, r := range rows {
				out.Runs[i] = newCommandRun(r)
			}
			return nil, out, nil
		})

	addTool(s, roles.Viewer, readOnly("get_command_run", "Get command run",
		"Get a command run's status and the last 64 KiB of its output, stdout and stderr together. Works while it is running."),
		func(_ context.Context, _ *mcp.CallToolRequest, in runInput) (*mcp.CallToolResult, commandRunDetails, error) {
			run, chunks, err := runs.Get(in.RunID)
			if errors.Is(err, services.ErrRunNotFound) {
				return nil, commandRunDetails{}, errors.New("run not found; list_command_runs returns the run IDs")
			}
			if err != nil {
				return nil, commandRunDetails{}, internalError("get command run", err)
			}
			return nil, newCommandRunDetails(run, chunks), nil
		})
}
