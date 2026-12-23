package tcpserver

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/db"
)

func TestServicesSnapshotsAreStored(t *testing.T) {
	h := newTestHub(t)
	agent, nodeID := h.agentWith(FeatureServices)
	other, otherID := h.agentWith(FeatureServices)
	ctx := context.Background()
	stored := func(node int64) map[string]db.NodeService {
		rows, err := h.repo.Queries.ListNodeServices(ctx, node)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]db.NodeService{}
		for _, r := range rows {
			m[r.Name] = r
		}
		return m
	}
	since, mem, cpu := int64(1792915200), int64(12582912), 0.4
	nginx := ServiceInfo{
		Name: "nginx.service", Description: "web", LoadState: "loaded", ActiveState: "active",
		SubState: "running", Since: &since, Restarts: 1, Memory: &mem, CPUPercent: &cpu,
	}
	worker := ServiceInfo{
		Name: "worker.service", Description: strings.Repeat("é", 300), LoadState: "loaded",
		ActiveState: "failed", SubState: "failed", Restarts: 5,
	}
	cron := ServiceInfo{Name: "cron.service", LoadState: "loaded", ActiveState: "active", SubState: "running"}

	agent.send(MsgServices, "", ServiceList{Units: []ServiceInfo{nginx, worker, cron}})
	// The node comes from the connection, not the message.
	other.send(MsgServices, "", ServiceList{Units: []ServiceInfo{cron}})
	h.synced(agent)
	h.synced(other)
	got := stored(nodeID)
	n := got["nginx.service"]
	if len(got) != 3 || n.ActiveState != "active" || n.SubState != "running" || n.Since.Int64 != since ||
		n.Restarts != 1 || n.Memory.Int64 != mem || n.CpuPercent.Float64 != cpu || n.Present != 1 {
		t.Fatalf("services %+v", got)
	}
	w := got["worker.service"]
	if w.Memory.Valid || w.CpuPercent.Valid || w.Since.Valid || len([]rune(w.Description)) != maxServiceDescription {
		t.Fatalf("worker %+v", w)
	}
	if o := stored(otherID); len(o) != 1 || o["cron.service"].NodeID != otherID {
		t.Fatalf("other node's services %+v", o)
	}

	// A starred unit missing from the next snapshot is kept, not present;
	// an unstarred one is dropped. The star survives updates.
	if _, err := h.repo.OperationalDB.Exec(
		`UPDATE node_services SET starred = 1 WHERE node_id = ? AND name IN ('worker.service', 'nginx.service')`, nodeID,
	); err != nil {
		t.Fatal(err)
	}
	nginx.Restarts = 2
	agent.send(MsgServices, "", ServiceList{Units: []ServiceInfo{nginx}})
	h.synced(agent)
	got = stored(nodeID)
	if len(got) != 2 || got["nginx.service"].Starred != 1 || got["nginx.service"].Restarts != 2 ||
		got["nginx.service"].Present != 1 {
		t.Fatalf("after second snapshot %+v", got)
	}
	if w := got["worker.service"]; w.Present != 0 || w.Starred != 1 || w.ActiveState != "failed" {
		t.Fatalf("missing starred unit %+v", w)
	}

	// It's present again once reported.
	agent.send(MsgServices, "", ServiceList{Units: []ServiceInfo{nginx, worker}})
	h.synced(agent)
	if w := stored(nodeID)["worker.service"]; w.Present != 1 || w.Starred != 1 {
		t.Fatalf("returned unit %+v", w)
	}

	// Bad data changes nothing.
	agent.send(MsgServices, "", json.RawMessage(`{"units": "nope"}`))
	h.synced(agent)
	if len(stored(nodeID)) != 2 {
		t.Fatal("bad snapshot changed the services")
	}
}
