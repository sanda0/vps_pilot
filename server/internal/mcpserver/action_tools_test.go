package mcpserver

import (
	"context"
	"database/sql"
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
