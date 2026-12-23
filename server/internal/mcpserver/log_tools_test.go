package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

// fakeLogs answers as node 1's agent does.
type fakeLogs struct {
	files  tcpserver.LogFiles
	err    error
	events []tcpserver.LogEvent // what Open streams; the stream then stays open
	opened tcpserver.OpenLog
	closed int
}

func (f *fakeLogs) List(context.Context, int64, string) (tcpserver.LogFiles, error) {
	return f.files, f.err
}

func (f *fakeLogs) Open(req tcpserver.OpenLog) (<-chan tcpserver.LogEvent, func(), error) {
	if f.err != nil {
		return nil, nil, f.err
	}
	f.opened = req
	ch := make(chan tcpserver.LogEvent, len(f.events))
	for _, ev := range f.events {
		ch <- ev
	}
	return ch, func() { f.closed++ }, nil
}

func newLogHub(t *testing.T) (*fakeLogs, func(tool string, args any) (string, bool)) {
	t.Helper()
	h, _ := newProjectHub(t)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO projects (id, node_id, name, path) VALUES ('p2', 1, 'blog', '/srv/blog')`)
	logs := &fakeLogs{}
	addLogTools(h.Server, services.NewLogService(context.Background(), h.repo, logs))
	s := h.connect(t, h.token(t, "operator"))
	return logs, func(tool string, args any) (string, bool) {
		t.Helper()
		return call(t, s, tool, args)
	}
}

func TestListLogFiles(t *testing.T) {
	logs, call := newLogHub(t)
	expect := func(in logFilesInput, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call("list_log_files", in); got != want || failed != wantFailed {
			t.Errorf("list_log_files(%+v) = %.500s, failed %v; want %s, %v", in, got, failed, want, wantFailed)
		}
	}
	expect(logFilesInput{ProjectID: "nope"}, noProject, true)
	expect(logFilesInput{ProjectID: "p2"}, services.ErrNoLogFolders.Error(), true)
	expect(logFilesInput{ProjectID: "p1"}, `{"files":[],"total":0}`, false)

	logs.files.Files = []tcpserver.LogFile{{Path: "logs/a.log", Size: 1, Modified: 1798020754}, {Path: "logs/b.log", Size: 2, Modified: 1798020755}}
	const a = `{"modified":"2026-12-23T10:12:34Z","path":"logs/a.log","size_bytes":1}`
	expect(logFilesInput{ProjectID: "p1"}, `{"files":[{"modified":"2026-12-23T10:12:35Z","path":"logs/b.log","size_bytes":2},`+a+`],"total":2}`, false)
	expect(logFilesInput{ProjectID: "p1", Search: "A.log"}, `{"files":[`+a+`],"total":1}`, false)

	logs.files.Files = nil
	for i := range 1000 {
		logs.files.Files = append(logs.files.Files, tcpserver.LogFile{Path: fmt.Sprintf("logs/%d.log", i), Modified: int64(i + 1)})
	}
	logs.files.Error = "only the first 1000 files are listed"
	var got logFileList
	text, _ := call("list_log_files", logFilesInput{ProjectID: "p1"})
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != maxLogFiles || got.Files[0].Path != "logs/999.log" || got.Total != 1000 || got.Note != logs.files.Error {
		t.Errorf("long list: %d files from %s, total %d, note %q", len(got.Files), got.Files[0].Path, got.Total, got.Note)
	}

	logs.files.Files = nil
	expect(logFilesInput{ProjectID: "p1"}, logs.files.Error, true)
	logs.err = tcpserver.ErrNodeOffline
	expect(logFilesInput{ProjectID: "p1"}, "node is offline", true)
}
