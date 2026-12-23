package mcpserver

import (
	"context"
	"errors"
	"math"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

// projectError is what a tool answers when a project's service fails.
func projectError(doing string, err error) error {
	if errors.Is(err, services.ErrProjectNotFound) {
		return errors.New("project not found; list_projects returns the project IDs")
	}
	return internalError(doing, err)
}

// passOn shows the client the known errors, which say what to do, and
// treats the rest as projectError does.
func passOn(doing string, err error, known ...error) error {
	for _, k := range known {
		if errors.Is(err, k) {
			return k
		}
	}
	return projectError(doing, err)
}

type projectInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
}

type projectsInput struct {
	NodeID *int32 `json:"node_id,omitempty" jsonschema:"only this node's projects"`
}

type projectSummary struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	NodeID   int64    `json:"node_id"`
	NodeName string   `json:"node_name"`
	Path     string   `json:"path"`
	Tech     []string `json:"tech"`
}

type projectList struct {
	Projects []projectSummary `json:"projects"`
}

type projectDetails struct {
	projectSummary
	Commands   []dto.ProjectCommand `json:"commands"`
	LogFolders []string             `json:"log_folders"`
	Backups    *projectBackups      `json:"backups,omitempty"`
	Cron       []cronJob            `json:"cron"`
}

type projectBackups struct {
	Schedule string   `json:"schedule,omitempty" jsonschema:"daily or weekly; absent if only started by hand"`
	At       string   `json:"at,omitempty" jsonschema:"HH:MM in the server's local time"`
	Folders  []string `json:"folders,omitempty"`
	Database string   `json:"database,omitempty" jsonschema:"kind of database that is dumped"`
	LocalDir string   `json:"local_dir,omitempty"`
	S3Bucket string   `json:"s3_bucket,omitempty"`
}

type cronJob struct {
	Command  string `json:"command" jsonschema:"name of one of the project's commands"`
	Schedule string `json:"schedule" jsonschema:"in the server's local time"`
	// Of the latest run.
	LastStatus   string `json:"last_status,omitempty"`
	LastExitCode *int64 `json:"last_exit_code,omitempty"`
	LastRunAt    string `json:"last_run_at,omitempty"`
}

func newProjectSummary(p *dto.ProjectResponse) projectSummary {
	return projectSummary{ID: p.ID, Name: p.Name, NodeID: p.NodeID, NodeName: p.NodeName, Path: p.Path, Tech: p.Tech}
}

func newProjectDetails(p *dto.ProjectResponse, jobs []dto.CronJobDto) projectDetails {
	out := projectDetails{projectSummary: newProjectSummary(p), Commands: p.Commands, LogFolders: p.Logs, Cron: make([]cronJob, len(jobs))}
	if b := p.Backups; b != nil {
		out.Backups = &projectBackups{Schedule: b.Schedule, At: b.At, Folders: b.Dirs, LocalDir: b.LocalDir}
		if b.Database != nil {
			out.Backups.Database = b.Database.Connection
		}
		if b.S3 != nil {
			out.Backups.S3Bucket = b.S3.Bucket
		}
	}
	for i, j := range jobs {
		out.Cron[i] = cronJob{Command: j.Command, Schedule: j.Schedule}
		if r := j.LastRun; r != nil {
			out.Cron[i].LastStatus, out.Cron[i].LastExitCode, out.Cron[i].LastRunAt = r.Status, r.ExitCode, utcTime(r.ScheduledAt)
		}
	}
	return out
}

func addProjectTools(s *Server, nodes services.NodeService, projects services.ProjectService, cron services.CronService) {
	addTool(s, roles.Viewer, readOnly("list_projects", "List projects",
		"List the projects on all nodes, or on one. A project is a folder with a config.vpspilot.json file."),
		func(_ context.Context, _ *mcp.CallToolRequest, in projectsInput) (*mcp.CallToolResult, projectList, error) {
			if in.NodeID != nil {
				if _, err := findNode(nodes, *in.NodeID); err != nil {
					return nil, projectList{}, err
				}
			}
			rows, err := projects.ListProjects(math.MaxInt32, 0)
			if err != nil {
				return nil, projectList{}, internalError("list projects", err)
			}
			out := projectList{Projects: []projectSummary{}}
			for _, p := range rows {
				if in.NodeID == nil || p.NodeID == int64(*in.NodeID) {
					out.Projects = append(out.Projects, newProjectSummary(p))
				}
			}
			return nil, out, nil
		})

	addTool(s, roles.Viewer, readOnly("get_project", "Get project",
		"Get what a project declares: its commands, log folders, backups and cron jobs with their latest result."),
		func(_ context.Context, _ *mcp.CallToolRequest, in projectInput) (*mcp.CallToolResult, projectDetails, error) {
			p, err := projects.GetProject(in.ProjectID)
			if err != nil {
				return nil, projectDetails{}, projectError("get project", err)
			}
			jobs, err := cron.ListJobs(in.ProjectID)
			if err != nil {
				return nil, projectDetails{}, projectError("list cron jobs", err)
			}
			return nil, newProjectDetails(p, jobs), nil
		})
}
