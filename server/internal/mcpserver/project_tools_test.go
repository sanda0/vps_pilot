package mcpserver

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/services"
)

const noProject = "project not found; list_projects returns the project IDs"

// newProjectHub has the project p1 (shop) on node 1 and none on node 2.
func newProjectHub(t *testing.T) (*testHub, func(tool string, args any, want string, wantFailed bool)) {
	t.Helper()
	h := newTestHub(t)
	ctx, db := context.Background(), h.repo.OperationalDB
	mustExec(t, db, `INSERT INTO nodes (id, name) VALUES (1, 'web'), (2, 'db')`)
	mustExec(t, db, `INSERT INTO node_sys_info (node_id) VALUES (1), (2)`)
	mustExec(t, db, `INSERT INTO projects (id, node_id, name, path, tech, commands, logs, backups, cron) VALUES ('p1', 1, 'shop', '/srv/shop', '["go"]',
		'[{"name":"build","command":"make"}]', '["logs"]',
		'{"schedule":"daily","at":"03:00","database":{"connection":"mysql","password":"DB_PASSWORD"},"s3":{"bucket":"b","secret_key":"S3_SECRET"}}',
		'[{"command":"build","schedule":"@daily"}]')`)
	nodes, cron := services.NewNodeService(ctx, h.repo, services.AgentEnrollment{}), services.NewCronService(ctx, h.repo)
	addProjectTools(h.Server, nodes, services.NewProjectService(h.repo, ctx), cron)
	addCommandRunTools(h.Server, services.NewCommandRunService(ctx, h.repo, nil))
	addBackupsTool(h.Server, services.NewBackupService(ctx, h.repo, nil))
	addCronRunsTool(h.Server, cron)
	s := h.connect(t, h.token(t, "viewer"))
	return h, func(tool string, args any, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call(t, s, tool, args); got != want || failed != wantFailed {
			t.Errorf("%s(%+v) = %.2000s, failed %v; want %.2000s, %v", tool, args, got, failed, want, wantFailed)
		}
	}
}

func TestProjectTools(t *testing.T) {
	h, expect := newProjectHub(t)
	const shop = `{"projects":[{"id":"p1","name":"shop","node_id":1,"node_name":"web","path":"/srv/shop","tech":["go"]}]}`
	node := func(id int32) projectsInput { return projectsInput{NodeID: &id} }
	expect("list_projects", projectsInput{}, shop, false)
	expect("list_projects", node(1), shop, false)
	expect("list_projects", node(2), `{"projects":[]}`, false)
	expect("list_projects", node(9), errNodeNotFound.Error(), true)

	mustExec(t, h.repo.OperationalDB, `INSERT INTO cron_runs (id, node_id, project_path, command, scheduled_at, status, exit_code)
		VALUES ('c1', 1, '/srv/shop', 'build', 1798020754, 'exited', 2)`)
	expect("get_project", projectInput{"p1"}, `{"backups":{"at":"03:00","database":"mysql","s3_bucket":"b","schedule":"daily"},`+
		`"commands":[{"command":"make","name":"build"}],`+
		`"cron":[{"command":"build","last_exit_code":2,"last_run_at":"2026-12-23T10:12:34Z","last_status":"exited","schedule":"@daily"}],`+
		`"id":"p1","log_folders":["logs"],"name":"shop","node_id":1,"node_name":"web","path":"/srv/shop","tech":["go"]}`, false)
	expect("get_project", projectInput{"nope"}, noProject, true)
}

func TestCommandRunTools(t *testing.T) {
	h, expect := newProjectHub(t)
	expect("list_command_runs", historyInput{ProjectID: "p1"}, `{"runs":[]}`, false)
	expect("list_command_runs", historyInput{ProjectID: "nope"}, noProject, true)

	mustExec(t, h.repo.OperationalDB, `INSERT INTO command_runs (id, node_id, project_path, project_name, command, command_line, username, status, exit_code, duration_ms, started_at, finished_at) VALUES
		('r1', 1, '/srv/shop', 'shop', 'build', 'make', 'ops', 'exited', 0, 1000, 1798020754, 1798020755), ('r2', 1, '/srv/shop', 'shop', 'build', 'make', 'ops', 'running', NULL, 0, 1798020760, NULL)`)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO command_run_output (run_id, seq, stream, data) VALUES ('r1', 1, 'stderr', 'two'), ('r1', 0, 'stdout', 'one ')`)
	const (
		r1 = `"command":"build","command_line":"make","duration_ms":1000,"exit_code":0,"finished_at":"2026-12-23T10:12:35Z","id":"r1",`
		r2 = `{"command":"build","command_line":"make","id":"r2","started_at":"2026-12-23T10:12:40Z","started_by":"ops","status":"running"}`
	)
	expect("list_command_runs", historyInput{ProjectID: "p1"},
		`{"runs":[`+r2+`,{`+r1+`"started_at":"2026-12-23T10:12:34Z","started_by":"ops","status":"exited"}]}`, false)
	expect("list_command_runs", historyInput{ProjectID: "p1", Limit: 1}, `{"runs":[`+r2+`]}`, false)
	expect("get_command_run", runInput{"r1"}, `{`+r1+`"node_id":1,"project_name":"shop",`+
		`"started_at":"2026-12-23T10:12:34Z","started_by":"ops","status":"exited","untrusted_output":"one two"}`, false)
	expect("get_command_run", runInput{"nope"}, "run not found; list_command_runs returns the run IDs", true)
}

func TestBackupsTool(t *testing.T) {
	h, expect := newProjectHub(t)
	expect("list_backups", historyInput{ProjectID: "nope"}, noProject, true)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO backup_runs (id, node_id, project_path, trigger_kind, status, size, upload_status, upload_error, started_at, finished_at)
		VALUES ('b1', 1, '/srv/shop', 'schedule', 'ok', 2048, 'failed', 'no route', 1798020754, 1798020755)`)
	expect("list_backups", historyInput{ProjectID: "p1"}, `{"backups":[{"finished_at":"2026-12-23T10:12:35Z","id":"b1","size_bytes":2048,`+
		`"started_at":"2026-12-23T10:12:34Z","status":"ok","trigger":"schedule","upload_error":"no route","upload_status":"failed"}]}`, false)
}

func TestCronRunsTool(t *testing.T) {
	h, expect := newProjectHub(t)
	expect("list_cron_runs", cronRunsInput{ProjectID: "nope", Command: "build"}, noProject, true)
	expect("list_cron_runs", cronRunsInput{ProjectID: "p1"}, services.ErrCronCommandRequired.Error(), true)
	expect("list_cron_runs", cronRunsInput{ProjectID: "p1", Command: "build"}, `{"runs":[]}`, false)

	// Two runs with the most output the hub stores share the answer's room.
	long := strings.Repeat("x", maxOutput-3) + "end"
	mustExec(t, h.repo.OperationalDB, `INSERT INTO cron_runs (id, node_id, project_path, command, scheduled_at, status, exit_code, output) VALUES
		('c1', 1, '/srv/shop', 'build', 1798020754, 'exited', 0, '`+long+`'), ('c2', 1, '/srv/shop', 'build', 1798020814, 'exited', 1, '`+long+`')`)
	s := h.connect(t, h.token(t, "operator"))
	for limit, want := range map[int64]int{0: maxOutput / 2, 1: maxOutput} {
		text, _ := call(t, s, "list_cron_runs", cronRunsInput{ProjectID: "p1", Command: "build", Limit: limit})
		var got cronRunList
		if err := json.Unmarshal([]byte(text), &got); err != nil || len(got.Runs) == 0 {
			t.Fatalf("limit %d: %.200s, %v", limit, text, err)
		}
		r := got.Runs[0]
		if *r.ExitCode != 1 || len(r.Output) != want || !strings.HasSuffix(r.Output, "end") || r.Cut != (want < maxOutput) {
			t.Errorf("limit %d: newest run has exit code %d, %d bytes of output, cut %v; want 1, %d", limit, *r.ExitCode, len(r.Output), r.Cut, want)
		}
	}
}
