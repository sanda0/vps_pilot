package mcpserver

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

const maxLogFiles = 100

// logError passes on errors that tell the user what to do.
func logError(doing string, err error) error {
	for _, known := range []error{services.ErrNoLogFolders, tcpserver.ErrNodeOffline, tcpserver.ErrNoLogs, tcpserver.ErrNodeLeft, tcpserver.ErrNoAnswer} {
		if errors.Is(err, known) {
			return known
		}
	}
	return projectError(doing, err)
}

type logFilesInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
	Search    string `json:"search,omitempty" jsonschema:"only files with this text in their path"`
}

type logFile struct {
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	Modified  string `json:"modified"`
}

type logFileList struct {
	Files []logFile `json:"files"`
	Total int       `json:"total" jsonschema:"how many files match; only the 100 most recently changed are listed"`
	Note  string    `json:"note,omitempty"`
}

func newLogFileList(list dto.LogFilesDto, search string) logFileList {
	files := slices.DeleteFunc(slices.Clone(list.Files), func(f tcpserver.LogFile) bool {
		return !strings.Contains(strings.ToLower(f.Path), strings.ToLower(search))
	})
	slices.SortStableFunc(files, func(a, b tcpserver.LogFile) int { return cmp.Compare(b.Modified, a.Modified) })
	out := logFileList{Files: []logFile{}, Total: len(files), Note: list.Error}
	for _, f := range files[:min(len(files), maxLogFiles)] {
		out.Files = append(out.Files, logFile{Path: f.Path, SizeBytes: f.Size, Modified: utcTime(f.Modified)})
	}
	return out
}

func addLogTools(s *Server, logs services.LogService) {
	addTool(s, roles.Viewer, readOnly("list_log_files", "List log files",
		"List the files in the log folders a project declares, most recently changed first."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in logFilesInput) (*mcp.CallToolResult, logFileList, error) {
			list, err := logs.List(ctx, in.ProjectID)
			if err != nil {
				return nil, logFileList{}, logError("list log files", err)
			}
			if len(list.Files) == 0 && list.Error != "" {
				return nil, logFileList{}, errors.New(list.Error)
			}
			return nil, newLogFileList(list, in.Search), nil
		})
}
