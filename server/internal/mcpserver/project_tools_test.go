package mcpserver

import (
	"context"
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
