package mcpserver

import (
	"context"
	"testing"

	"github.com/sanda0/vps_pilot/internal/services"
)

type fakeAgents map[int64]bool

func (f fakeAgents) Kick(nodeID int64) bool   { return f[nodeID] }
func (f fakeAgents) Online(nodeID int64) bool { return f[nodeID] }

func TestNodeTools(t *testing.T) {
	h := newTestHub(t)
	addNodeTools(h.Server, services.NewNodeService(context.Background(), h.repo, services.AgentEnrollment{Agents: fakeAgents{1: true}}))
	s := h.connect(t, h.token(t, "viewer"))

	expect := func(tool string, args any, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call(t, s, tool, args); got != want || failed != wantFailed {
			t.Errorf("%s(%v) = %s, failed %v; want %s, %v", tool, args, got, failed, want, wantFailed)
		}
	}
	expect("list_nodes", nil, `{"nodes":[]}`, false)

	mustExec(t, h.repo.OperationalDB, `INSERT INTO nodes (id, name, ip, key_hash) VALUES (1, 'web', '10.0.0.1', 'secret'), (2, 'db', '10.0.0.2', 'secret')`)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO node_sys_info (node_id, os, platform, platform_version, kernel_version, cpus, total_memory)
		VALUES (1, 'linux', 'debian', '13', '6.12', 2, 2147483648), (2, 'linux', 'debian', '13', '6.12', 4, 0)`)
	mustExec(t, h.repo.TimeseriesDB, `INSERT INTO net_stat (timestamp, node_id, sent, recv) VALUES (1798020754, 1, 0, 0)`)

	// The SDK sorts the keys.
	expect("list_nodes", nil, `{"nodes":[{"id":1,"ip":"10.0.0.1","last_seen":"2026-12-23T10:12:34Z","name":"web","online":true},`+
		`{"id":2,"ip":"10.0.0.2","name":"db","online":false}]}`, false)
	expect("get_node", nodeInput{1}, `{"cpus":2,"id":1,"ip":"10.0.0.1","kernel_version":"6.12","last_seen":"2026-12-23T10:12:34Z","name":"web",`+
		`"online":true,"os":"linux","platform":"debian","platform_version":"13","total_memory_gb":2}`, false)
	expect("get_node", nodeInput{9}, "node not found; list_nodes returns the node IDs", true)
}
