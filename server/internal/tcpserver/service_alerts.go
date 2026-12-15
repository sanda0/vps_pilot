package tcpserver

import (
	"time"

	"github.com/sanda0/vps_pilot/internal/db"
)

// MetricService is the alert metric for starred services: it fires when one
// fails, stops being loaded, or restarts `threshold` times within
// `duration` minutes (0 turns the restart check off).
const MetricService = "service"

type serviceEventKind string

const (
	serviceFailed    serviceEventKind = "failed"
	serviceMissing   serviceEventKind = "missing"
	serviceRecovered serviceEventKind = "recovered"
)

type serviceEvent struct {
	kind serviceEventKind
	unit ServiceInfo // the unit as reported now; only the name for missing
}

// serviceEvents compares a node's starred services before a snapshot with
// the snapshot.
func serviceEvents(before []db.NodeService, after []ServiceInfo) []serviceEvent {
	now := make(map[string]ServiceInfo, len(after))
	for _, u := range after {
		now[u.Name] = u
	}
	var events []serviceEvent
	for _, b := range before {
		if b.Starred == 0 {
			continue
		}
		a, ok := now[b.Name]
		wasDown := b.ActiveState == "failed" || b.Present == 0
		switch {
		case !ok && b.Present != 0:
			events = append(events, serviceEvent{serviceMissing, ServiceInfo{Name: b.Name}})
		case ok && a.ActiveState == "failed" && b.ActiveState != "failed":
			events = append(events, serviceEvent{serviceFailed, a})
		case ok && a.ActiveState == "active" && wasDown:
			events = append(events, serviceEvent{serviceRecovered, a})
		}
	}
	return events
}

// restartsKept bounds the restarts remembered per unit.
const restartsKept = 100

// restartLog remembers when starred services restarted, to spot restart
// loops. It lives in memory: a hub restart forgets it.
type restartLog map[serviceKey][]time.Time

type serviceKey struct {
	node int64
	unit string
}

// record notes n restarts at `at`, keeping the last day.
func (l restartLog) record(k serviceKey, n int64, at time.Time) {
	times := l[k]
	for ; n > 0; n-- {
		times = append(times, at)
	}
	cut := 0
	for cut < len(times) && (at.Sub(times[cut]) > 24*time.Hour || len(times)-cut > restartsKept) {
		cut++
	}
	l[k] = times[cut:]
}

// count is how many restarts happened within window before now.
func (l restartLog) count(k serviceKey, window time.Duration, now time.Time) int {
	n := 0
	for _, t := range l[k] {
		if now.Sub(t) <= window {
			n++
		}
	}
	return n
}
