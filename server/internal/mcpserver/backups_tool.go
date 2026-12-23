package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

type backupRun struct {
	ID           string `json:"id"`
	Status       string `json:"status" jsonschema:"running, ok, failed, rejected or lost"`
	Error        string `json:"error,omitempty"`
	Trigger      string `json:"trigger" jsonschema:"manual or schedule"`
	StartedBy    string `json:"started_by,omitempty"`
	StartedAt    string `json:"started_at"`
	FinishedAt   string `json:"finished_at,omitempty"`
	LocalPath    string `json:"local_path,omitempty"`
	SizeBytes    int64  `json:"size_bytes,omitempty"`
	Database     string `json:"database,omitempty" jsonschema:"kind of database that was dumped"`
	UploadStatus string `json:"upload_status,omitempty" jsonschema:"ok, failed or skipped"`
	UploadKey    string `json:"upload_key,omitempty"`
	UploadError  string `json:"upload_error,omitempty"`
}

type backupList struct {
	Backups []backupRun `json:"backups"`
}

func newBackupRun(r dto.BackupRunDto) backupRun {
	out := backupRun{
		ID: r.ID, Status: r.Status, Error: r.Error, Trigger: r.Trigger, StartedBy: r.Username, StartedAt: utcTime(r.StartedAt),
		LocalPath: r.LocalPath, SizeBytes: r.Size, Database: r.Database,
		UploadStatus: r.UploadStatus, UploadKey: r.UploadKey, UploadError: r.UploadError,
	}
	if r.FinishedAt != nil {
		out.FinishedAt = utcTime(*r.FinishedAt)
	}
	return out
}

func addBackupsTool(s *Server, backups services.BackupService) {
	addTool(s, roles.Viewer, readOnly("list_backups", "List backups",
		"List a project's backups, newest first: scheduled ones and those started by hand. A backup can succeed while its upload failed; check both."),
		func(_ context.Context, _ *mcp.CallToolRequest, in historyInput) (*mcp.CallToolResult, backupList, error) {
			rows, err := backups.ListByProject(in.ProjectID, historyLimit(in.Limit, defaultHistory, maxHistory), 0)
			if err != nil {
				return nil, backupList{}, projectError("list backups", err)
			}
			out := backupList{Backups: make([]backupRun, len(rows))}
			for i, r := range rows {
				out.Backups[i] = newBackupRun(r)
			}
			return nil, out, nil
		})
}
