package mcpserver

import (
	"context"
	"errors"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

// runWait is how long run_command waits for the command to finish.
var runWait = 20 * time.Second

var errNoCaller = errors.New("no API token")

// action describes a tool that changes something, so clients can ask before
// calling it. Destructive ones may change or delete what exists.
func action(name, title, description string, destructive bool) *mcp.Tool {
	return &mcp.Tool{
		Name: name, Title: title, Description: description,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive},
	}
}

type runCommandInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
	Command   string `json:"command" jsonschema:"the name of one of the project's commands, from get_project; not a shell command"`
}

// waitForRun returns when the run is over, after runWait, or when the client
// goes away. The run goes on in the last two cases.
func waitForRun(ctx context.Context, runs services.CommandRunService, runID string) error {
	ctx, cancel := context.WithTimeout(ctx, runWait)
	defer cancel()
	for ctx.Err() == nil {
		events, stop := runs.Watch(runID)
		drain(ctx, events)
		stop()
		run, err := runs.GetRun(runID)
		if err != nil || run.Status != "running" {
			return err
		}
		// This watcher fell behind, or the exit couldn't be stored.
		select {
		case <-ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil
}

func drain(ctx context.Context, events <-chan tcpserver.RunEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-events:
			if !ok {
				return
			}
		}
	}
}

func addRunCommandTool(s *Server, runs services.CommandRunService) {
	addTool(s, roles.Operator, action("run_command", "Run command",
		"Run one of the commands a project declares, by name. Waits up to 20 seconds and returns the status and output so far; if it is still running, get_command_run returns the rest. Commands can change the server: only run one the user asked for.", true),
		func(ctx context.Context, req *mcp.CallToolRequest, in runCommandInput) (*mcp.CallToolResult, commandRunDetails, error) {
			who, ok := caller(req)
			if !ok {
				return nil, commandRunDetails{}, errNoCaller
			}
			run, err := runs.Start(in.ProjectID, in.Command, who.UserID)
			if err != nil {
				return nil, commandRunDetails{}, passOn("start command", err,
					services.ErrUnknownCommand, tcpserver.ErrNodeOffline, tcpserver.ErrNoCommands)
			}
			if err := waitForRun(ctx, runs, run.ID); err != nil {
				return nil, commandRunDetails{}, internalError("wait for command run "+run.ID, err)
			}
			run, chunks, err := runs.Get(run.ID)
			if err != nil {
				return nil, commandRunDetails{}, internalError("get command run "+run.ID, err)
			}
			return nil, newCommandRunDetails(run, chunks), nil
		})
}

func addStartBackupTool(s *Server, backups services.BackupService) {
	addTool(s, roles.Operator, action("start_backup", "Start backup",
		"Back up a project now, as its config declares. Returns at once; list_backups shows when it is done and whether it succeeded.", false),
		func(_ context.Context, req *mcp.CallToolRequest, in projectInput) (*mcp.CallToolResult, backupRun, error) {
			who, ok := caller(req)
			if !ok {
				return nil, backupRun{}, errNoCaller
			}
			run, err := backups.Start(in.ProjectID, who.UserID)
			if err != nil {
				return nil, backupRun{}, passOn("start backup", err,
					services.ErrNoBackupConfig, tcpserver.ErrNodeOffline, tcpserver.ErrNoBackups)
			}
			return nil, newBackupRun(run), nil
		})
}

type rescanResult struct {
	Requested bool `json:"requested"`
}

func addRescanTool(s *Server, scans services.ProjectScanService) {
	addTool(s, roles.Operator, action("rescan_projects", "Rescan projects",
		"Ask a node to search for projects again, for example after a config.vpspilot.json was added or changed. list_projects shows the result a few seconds later.", false),
		func(_ context.Context, _ *mcp.CallToolRequest, in nodeInput) (*mcp.CallToolResult, rescanResult, error) {
			sent, err := scans.Rescan(int64(in.NodeID))
			if errors.Is(err, services.ErrNodeNotFound) {
				return nil, rescanResult{}, errNodeNotFound
			}
			if err != nil {
				return nil, rescanResult{}, internalError("rescan projects", err)
			}
			if !sent {
				return nil, rescanResult{}, errors.New("node is offline; it searches for projects when it reconnects")
			}
			return nil, rescanResult{Requested: true}, nil
		})
}
