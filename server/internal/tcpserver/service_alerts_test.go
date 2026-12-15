package tcpserver

import (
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
