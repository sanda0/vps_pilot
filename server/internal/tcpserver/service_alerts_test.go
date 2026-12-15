package tcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sanda0/vps_pilot/internal/db"
)

func TestServiceEvents(t *testing.T) {
	row := func(name, state string, starred, present int64) db.NodeService {
		return db.NodeService{Name: name, ActiveState: state, Starred: starred, Present: present}
	}
	unit := func(name, state string) ServiceInfo { return ServiceInfo{Name: name, ActiveState: state} }
	before := []db.NodeService{
		row("fails.service", "active", 1, 1),
		row("still-failed.service", "failed", 1, 1),
		row("recovers.service", "failed", 1, 1),
		row("back.service", "active", 1, 0),
		row("gone.service", "active", 1, 1),
		row("gone-before.service", "active", 1, 0),
		row("unstarred.service", "active", 0, 1),
		row("stopped.service", "active", 1, 1),
	}
	after := []ServiceInfo{
		unit("fails.service", "failed"),
		unit("still-failed.service", "failed"),
		unit("recovers.service", "active"),
		unit("back.service", "active"),
		unit("unstarred.service", "failed"),
		unit("stopped.service", "inactive"),
		unit("new.service", "failed"),
	}
	got := map[string]serviceEventKind{}
	for _, e := range serviceEvents(before, after) {
		got[e.unit.Name] = e.kind
	}
	want := map[string]serviceEventKind{
		"fails.service":    serviceFailed,
		"recovers.service": serviceRecovered,
		"back.service":     serviceRecovered,
		"gone.service":     serviceMissing,
	}
	if len(got) != len(want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	for name, kind := range want {
		if got[name] != kind {
			t.Errorf("%s: %q, want %q", name, got[name], kind)
		}
	}
}

func TestRestartLog(t *testing.T) {
	l := restartLog{}
	k := serviceKey{1, "worker.service"}
	t0 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	l.record(k, 2, t0)
	l.record(k, 1, t0.Add(4*time.Minute))
	if n := l.count(k, 5*time.Minute, t0.Add(5*time.Minute)); n != 3 {
		t.Fatalf("count in 5m = %d, want 3", n)
	}
	if n := l.count(k, 5*time.Minute, t0.Add(6*time.Minute)); n != 1 {
		t.Fatalf("count in 5m a minute later = %d, want 1", n)
	}
	if n := l.count(serviceKey{2, "worker.service"}, time.Hour, t0); n != 0 {
		t.Fatalf("other node = %d", n)
	}
	// Older than a day, or past the cap, is dropped.
	l.record(k, restartsKept+5, t0.Add(25*time.Hour))
	if len(l[k]) != restartsKept {
		t.Fatalf("kept %d, want %d", len(l[k]), restartsKept)
	}
}

func TestStarredServicesAlert(t *testing.T) {
	h := newTestHub(t)
	ctx := context.Background()
	if _, err := h.repo.OperationalDB.Exec(`INSERT INTO nodes (id, name, ip, agent_id) VALUES (1, 'web', '10.0.0.1', 'a')`); err != nil {
		t.Fatal(err)
	}
	// 3 restarts within 10 minutes.
	if _, err := h.repo.Queries.CreateAlert(ctx, db.CreateAlertParams{
		NodeID: 1, Metric: MetricService, Duration: 10,
		Threshold: sql.NullFloat64{Float64: 3, Valid: true}, IsActive: sql.NullInt64{Int64: 1, Valid: true},
	}); err != nil {
		t.Fatal(err)
	}
	s := NewServices(h.repo)
	clock := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	var sent []string
	s.notify = func(_ db.GetActiveAlertsByNodeAndMetricRow, m AlertMsg) {
		if m.NodeName != "web" || m.NodeIp != "10.0.0.1" {
			t.Errorf("node %q %q", m.NodeName, m.NodeIp)
		}
		line := m.Metric + ": " + m.CurrentValue + " / " + m.Threshold
		if m.Resolved {
			line = "RECOVERED " + line
		}
		sent = append(sent, line)
	}
	c := &ConnContext{NodeID: 1}
	snapshot := func(minutes int, units ...ServiceInfo) []string {
		t.Helper()
		clock = clock.Add(time.Duration(minutes) * time.Minute)
		sent = nil
		data, _ := json.Marshal(ServiceList{Units: units})
		s.HandleSnapshot(ctx, c, Msg{Msg: MsgServices, Data: data})
		return sent
	}
	unit := func(name, state, sub string, restarts int64) ServiceInfo {
		return ServiceInfo{Name: name, ActiveState: state, SubState: sub, Restarts: restarts}
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("sent %q, want %q", got, want)
		}
	}

	expect(snapshot(0, unit("api.service", "active", "running", 0), unit("other.service", "active", "running", 0)))
	h.repo.OperationalDB.Exec(`UPDATE node_services SET starred = 1 WHERE name = 'api.service'`)

	// Unstarred services never alert.
	expect(snapshot(1, unit("api.service", "active", "running", 0), unit("other.service", "failed", "failed", 9)))
	expect(snapshot(1, unit("api.service", "failed", "failed", 0)),
		"Service api.service: failed (failed) / fails")
	expect(snapshot(1, unit("api.service", "active", "running", 0)),
		"RECOVERED Service api.service: active (running) / fails")
	// A second failure within the window isn't repeated; its recovery is.
	expect(snapshot(1, unit("api.service", "failed", "failed", 0)))
	expect(snapshot(1, unit("api.service", "active", "running", 0)),
		"RECOVERED Service api.service: active (running) / fails")

	// Restart loop: 3 restarts within 10 minutes, once per window.
	expect(snapshot(1, unit("api.service", "active", "running", 2)))
	expect(snapshot(1, unit("api.service", "active", "running", 3)),
		"Service api.service: 3 restarts in 10 min / 3 restarts in 10 min")
	expect(snapshot(1, unit("api.service", "active", "running", 4)))
	// A drop is a reset (systemctl reset-failed), not restarts.
	expect(snapshot(1, unit("api.service", "active", "running", 0)))

	// Gone from the snapshot, later back.
	expect(snapshot(20), "Service api.service: no longer loaded / fails")
	expect(snapshot(1, unit("api.service", "active", "running", 0)),
		"RECOVERED Service api.service: active (running) / fails")
}
