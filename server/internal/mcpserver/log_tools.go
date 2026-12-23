package mcpserver

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

const (
	defaultLogBytes = 16 * 1024
	maxLogFiles     = 100
)

// logReadTimeout bounds how long tail_log waits for the node's agent.
var logReadTimeout = 15 * time.Second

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

type tailLogInput struct {
	ProjectID string `json:"project_id" jsonschema:"the project's ID, from list_projects"`
	File      string `json:"file" jsonschema:"the file's path, exactly as list_log_files returned it"`
	MaxBytes  int64  `json:"max_bytes,omitempty" jsonschema:"how much to read; default 16384, at most 65536"`
	Before    *int64 `json:"before,omitempty" jsonschema:"read what comes before this byte offset instead of the end of the file; pass the offset of an earlier answer to go further back"`
}

type logTail struct {
	Offset    int64 `json:"offset" jsonschema:"where the output starts in the file; 0 is its beginning"`
	SizeBytes int64 `json:"size_bytes" jsonschema:"size of the whole file"`
	untrustedOutput
}

// readLog collects one window of a log. The agent sends it in chunks, then
// one end.
func readLog(ctx context.Context, events <-chan tcpserver.LogEvent) (logTail, error) {
	ctx, cancel := context.WithTimeout(ctx, logReadTimeout)
	defer cancel()
	var out logTail
	var text strings.Builder
	for {
		select {
		case <-ctx.Done():
			return logTail{}, tcpserver.ErrNoAnswer
		case ev, ok := <-events:
			switch {
			case !ok:
				return logTail{}, tcpserver.ErrNodeLeft
			case ev.Data != nil:
				if text.Len() == 0 {
					out.Offset = ev.Data.Offset
				}
				out.SizeBytes = ev.Data.Size
				text.WriteString(ev.Data.Data)
			case ev.End != nil:
				if ev.End.Reason != "done" {
					return logTail{}, errors.New("can't read the file: " + cmp.Or(ev.End.Error, ev.End.Reason))
				}
				// Bytes that aren't UTF-8 grow when they are replaced.
				out.untrustedOutput = tail(text.String(), maxOutput)
				out.Cut = out.Cut || out.Offset > 0
				return out, nil
			}
		}
	}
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

	addTool(s, roles.Viewer, readOnly("tail_log", "Read the end of a log",
		"Read the end of one of a project's log files, in whole lines. Use before to read further back."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in tailLogInput) (*mcp.CallToolResult, logTail, error) {
			if in.Before != nil && *in.Before < 0 {
				return nil, logTail{}, errors.New("before must be a byte offset")
			}
			events, closeStream, err := logs.Open(in.ProjectID, dto.OpenLogRequest{
				File: in.File, Before: in.Before, MaxBytes: clampLimit(in.MaxBytes, defaultLogBytes, maxOutput),
			})
			if err != nil {
				return nil, logTail{}, logError("open log", err)
			}
			defer closeStream()
			out, err := readLog(ctx, events)
			return nil, out, err
		})
}
