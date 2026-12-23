package mcpserver

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

// fakeRunner starts runs that stay running. onWatch, if set, is called for
// each watcher before its events end; without it they never do.
type fakeRunner struct {
	repo    *db.Repo
	err     error
	started []tcpserver.StartRun
	watched int
	onWatch func(n int)
}

func (f *fakeRunner) Start(ctx context.Context, req tcpserver.StartRun) (db.CommandRun, error) {
	if f.err != nil {
		return db.CommandRun{}, f.err
	}
	f.started = append(f.started, req)
	return f.repo.Queries.CreateCommandRun(ctx, db.CreateCommandRunParams{
		ID: "r1", NodeID: req.NodeID, ProjectPath: req.ProjectPath, ProjectName: req.ProjectName, Command: req.Command,
		CommandLine: req.CommandLine, Username: req.Username, UserID: sql.NullInt64{Int64: req.UserID, Valid: true},
	})
}

func (f *fakeRunner) Cancel(string) error { return nil }

func (f *fakeRunner) Watch(string) (<-chan tcpserver.RunEvent, func()) {
	events := make(chan tcpserver.RunEvent)
	f.watched++
	if f.onWatch != nil {
		f.onWatch(f.watched)
		close(events)
	}
	return events, func() {}
}

func TestRunCommand(t *testing.T) {
	runWait = 500 * time.Millisecond
	build := runCommandInput{ProjectID: "p1", Command: "build"}
	newHub := func(t *testing.T) (*testHub, *fakeRunner) {
		t.Helper()
		h, _ := newProjectHub(t)
		f := &fakeRunner{repo: h.repo}
		addRunCommandTool(h.Server, services.NewCommandRunService(context.Background(), h.repo, f))
		return h, f
	}

	t.Run("finishes", func(t *testing.T) {
		h, f := newHub(t)
		// The first watcher falls behind while the command still runs.
		f.onWatch = func(n int) {
			if n == 2 {
				mustExec(t, h.repo.OperationalDB, `INSERT INTO command_run_output (run_id, seq, stream, data) VALUES ('r1', 0, 'stdout', 'built')`)
				mustExec(t, h.repo.OperationalDB, `UPDATE command_runs SET status = 'exited', exit_code = 1 WHERE id = 'r1'`)
			}
		}
		got, failed := call(t, h.connect(t, h.token(t, "operator")), "run_command", build)
		if failed || f.watched != 2 || !strings.Contains(got, `"exit_code":1`) || !strings.Contains(got, `"status":"exited","untrusted_output":"built"`) {
			t.Errorf("answered %s, failed %v, after %d watches", got, failed, f.watched)
		}
		want := tcpserver.StartRun{NodeID: 1, ProjectPath: "/srv/shop", ProjectName: "shop", Command: "build", CommandLine: "make", UserID: 1, Username: "ops"}
		if len(f.started) != 1 || f.started[0] != want {
			t.Errorf("started %+v, want %+v", f.started, want)
		}
	})

	t.Run("still running", func(t *testing.T) {
		h, _ := newHub(t)
		got, failed := call(t, h.connect(t, h.token(t, "operator")), "run_command", build)
		if failed || !strings.Contains(got, `"id":"r1"`) || !strings.Contains(got, `"status":"running"`) {
			t.Errorf("answered %s, failed %v", got, failed)
		}
	})

	t.Run("not started", func(t *testing.T) {
		h, f := newHub(t)
		operator := h.connect(t, h.token(t, "operator"))
		mustExec(t, h.repo.OperationalDB, `DELETE FROM api_tokens WHERE name = 'viewer'`) // newProjectHub's
		viewer := h.connect(t, h.token(t, "viewer"))
		if got, failed := call(t, viewer, "run_command", build); !failed || !strings.Contains(got, "needs the operator role") {
			t.Errorf("as a viewer: %s, failed %v", got, failed)
		}
		expect := func(in runCommandInput, want string) {
			t.Helper()
			if got, failed := call(t, operator, "run_command", in); !failed || got != want {
				t.Errorf("run_command(%+v) = %s, failed %v; want %s", in, got, failed, want)
			}
		}
		expect(runCommandInput{ProjectID: "p1", Command: "make"}, services.ErrUnknownCommand.Error()) // the line, not the name
		expect(runCommandInput{ProjectID: "nope", Command: "build"}, noProject)
		f.err = tcpserver.ErrNodeOffline
		expect(build, "node is offline")
		if len(f.started) != 0 {
			t.Errorf("started %+v", f.started)
		}
	})
}

type fakeBackupper struct {
	repo *db.Repo
	err  error
}

func (f *fakeBackupper) Start(ctx context.Context, req tcpserver.StartBackup) (db.BackupRun, error) {
	if f.err != nil {
		return db.BackupRun{}, f.err
	}
	return db.BackupRun{ID: "b1", NodeID: req.NodeID, ProjectPath: req.ProjectPath, TriggerKind: "manual", Username: req.Username, Status: "running", StartedAt: 1798020754}, nil
}

func TestStartBackup(t *testing.T) {
	h, _ := newProjectHub(t)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO projects (id, node_id, name, path) VALUES ('p2', 1, 'blog', '/srv/blog')`)
	f := &fakeBackupper{repo: h.repo}
	addStartBackupTool(h.Server, services.NewBackupService(context.Background(), h.repo, f))
	s := h.connect(t, h.token(t, "operator"))
	expect := func(project, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call(t, s, "start_backup", projectInput{project}); got != want || failed != wantFailed {
			t.Errorf("start_backup(%s) = %s, failed %v; want %s, %v", project, got, failed, want, wantFailed)
		}
	}
	expect("p1", `{"id":"b1","started_at":"2026-12-23T10:12:34Z","started_by":"ops","status":"running","trigger":"manual"}`, false)
	expect("p2", services.ErrNoBackupConfig.Error(), true)
	expect("nope", noProject, true)
	f.err = tcpserver.ErrNoBackups
	expect("p1", tcpserver.ErrNoBackups.Error(), true)
}

type fakeScanner struct{ online, asked bool }

func (f *fakeScanner) PushProjectSettings(context.Context, int64) {}
func (f *fakeScanner) Online(int64) bool                          { return f.online }
func (f *fakeScanner) RequestProjectRescan(int64) (bool, error) {
	f.asked = f.online
	return f.online, nil
}

func TestRescanProjects(t *testing.T) {
	h, _ := newProjectHub(t)
	f := &fakeScanner{online: true}
	addRescanTool(h.Server, services.NewProjectScanService(context.Background(), h.repo, f))
	s := h.connect(t, h.token(t, "operator"))
	expect := func(node int32, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call(t, s, "rescan_projects", nodeInput{node}); got != want || failed != wantFailed {
			t.Errorf("rescan_projects(%d) = %s, failed %v; want %s, %v", node, got, failed, want, wantFailed)
		}
	}
	expect(1, `{"requested":true}`, false)
	if !f.asked {
		t.Error("the node wasn't asked")
	}
	expect(9, errNodeNotFound.Error(), true)
	f.online = false
	expect(1, "node is offline; it searches for projects when it reconnects", true)
}

// Only the tools listed here may change anything.
func TestToolAnnotations(t *testing.T) {
	h := newTestHub(t)
	h.Server = New("test", h.tokens, h.audit, Services{})
	srv := httptest.NewServer(h.Handler())
	t.Cleanup(srv.Close)
	h.url = srv.URL
	destructive := map[string]bool{"run_command": true, "start_backup": false, "rescan_projects": false}
	res, err := h.connect(t, h.token(t, "viewer")).ListTools(context.Background(), nil)
	if err != nil || len(res.Tools) != 16 {
		t.Fatalf("%d tools, %v; want 16", len(res.Tools), err)
	}
	for _, tool := range res.Tools {
		d, acts := destructive[tool.Name]
		a, min := tool.Annotations, h.minRole[tool.Name]
		if a.ReadOnlyHint == acts || (acts && *a.DestructiveHint != d) || (min == "operator") != acts || (min == "viewer") == acts {
			t.Errorf("%s: %+v for %s", tool.Name, a, min)
		}
	}
}
