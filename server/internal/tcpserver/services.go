package tcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/sanda0/vps_pilot/internal/db"
)

// MaxServices is the most units kept from one snapshot, as many as the
// agent sends.
const MaxServices = 1000

// maxServiceDescription is the longest description kept, in characters.
const maxServiceDescription = 256

// Services stores the systemd services agents report in node_services. The
// hub only reads them: it can't start, stop or restart a service. See
// "Services" in docs/PROTOCOL.md.
type Services struct {
	repo *db.Repo
	// notify sends an alert; tests replace it.
	notify func(db.GetActiveAlertsByNodeAndMetricRow, AlertMsg)
	now    func() time.Time

	mu       sync.Mutex
	restarts restartLog
	sent     map[sentKey]time.Time // last alert per rule, unit and kind
	down     map[sentKey]bool      // failure alerts awaiting a recovery, kind ""
}

type sentKey struct {
	alert int64
	unit  serviceKey
	kind  serviceEventKind
}

func NewServices(repo *db.Repo) *Services {
	return &Services{
		repo: repo,
		notify: func(rule db.GetActiveAlertsByNodeAndMetricRow, msg AlertMsg) {
			go sendAlertNotifications(rule, msg)
		},
		now:      time.Now,
		restarts: restartLog{},
		sent:     map[sentKey]time.Time{},
		down:     map[sentKey]bool{},
	}
}

// HandleSnapshot replaces the node's services with a services snapshot.
// Starred units missing from it are kept, marked not present.
func (s *Services) HandleSnapshot(ctx context.Context, c *ConnContext, msg Msg) {
	var list ServiceList
	if err := json.Unmarshal(msg.Data, &list); err != nil {
		fmt.Printf("HandleServices: bad services from node %d: %v\n", c.NodeID, err)
		return
	}
	if len(list.Units) > MaxServices {
		list.Units = list.Units[:MaxServices]
	}
	before, err := s.repo.Queries.ListNodeServices(ctx, c.NodeID)
	if err != nil {
		fmt.Printf("HandleServices: node %d: %v\n", c.NodeID, err)
		return
	}
	if err := s.store(ctx, c.NodeID, list.Units); err != nil {
		fmt.Printf("HandleServices: node %d: %v\n", c.NodeID, err)
		return
	}
	s.alert(ctx, c.NodeID, before, list.Units)
}

// alert sends the node's "service" alerts: a starred service failed, went
// away or recovered, or restarted too often within the rule's window.
func (s *Services) alert(ctx context.Context, nodeID int64, before []db.NodeService, after []ServiceInfo) {
	events := serviceEvents(before, after)
	restarts := map[string]int64{}
	for _, b := range before {
		if b.Starred != 0 && b.Present != 0 {
			restarts[b.Name] = b.Restarts
		}
	}
	var restarted []ServiceInfo
	for _, u := range after {
		if prev, ok := restarts[u.Name]; ok && u.Restarts > prev {
			restarted = append(restarted, u)
		}
	}
	if len(events) == 0 && len(restarted) == 0 {
		return
	}
	rules, err := s.repo.Queries.GetActiveAlertsByNodeAndMetric(ctx, db.GetActiveAlertsByNodeAndMetricParams{
		NodeID: nodeID, Metric: MetricService,
	})
	if err != nil {
		fmt.Printf("HandleServices: alerts for node %d: %v\n", nodeID, err)
		return
	}

	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range restarted {
		s.restarts.record(serviceKey{nodeID, u.Name}, u.Restarts-restarts[u.Name], now)
	}
	for _, rule := range rules {
		window := time.Duration(max(rule.Duration, 1)) * time.Minute
		send := func(u ServiceInfo, kind serviceEventKind, value, threshold string) {
			key := sentKey{rule.ID, serviceKey{nodeID, u.Name}, kind}
			if kind != serviceRecovered {
				if last, ok := s.sent[key]; ok && now.Sub(last) < window {
					return
				}
				s.sent[key] = now
			}
			s.notify(rule, AlertMsg{
				NodeName: rule.NodeName.String, NodeIp: rule.NodeIp, Metric: "Service " + u.Name,
				CurrentValue: value, Threshold: threshold, Timestamp: now, Resolved: kind == serviceRecovered,
			})
		}
		for _, e := range events {
			down := sentKey{rule.ID, serviceKey{nodeID, e.unit.Name}, ""}
			switch e.kind {
			case serviceFailed:
				s.down[down] = true
				send(e.unit, e.kind, fmt.Sprintf("failed (%s)", e.unit.SubState), "fails")
			case serviceMissing:
				s.down[down] = true
				send(e.unit, e.kind, "no longer loaded", "fails")
			case serviceRecovered:
				if s.down[down] {
					delete(s.down, down)
					send(e.unit, e.kind, fmt.Sprintf("active (%s)", e.unit.SubState), "fails")
				}
			}
		}
		if rule.Threshold.Float64 < 1 {
			continue
		}
		minutes := int(window / time.Minute)
		for _, u := range restarted {
			if n := s.restarts.count(serviceKey{nodeID, u.Name}, window, now); float64(n) >= rule.Threshold.Float64 {
				send(u, "restarts", fmt.Sprintf("%d restarts in %d min", n, minutes),
					fmt.Sprintf("%.0f restarts in %d min", rule.Threshold.Float64, minutes))
			}
		}
	}
}

func (s *Services) store(ctx context.Context, nodeID int64, units []ServiceInfo) error {
	tx, err := s.repo.OperationalDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := s.repo.Queries.WithTx(tx)
	if err := q.MarkNodeServicesMissing(ctx, nodeID); err != nil {
		return err
	}
	for _, u := range units {
		if u.Name == "" {
			continue
		}
		p := db.UpsertNodeServiceParams{
			NodeID: nodeID, Name: u.Name, Description: cutRunes(u.Description, maxServiceDescription),
			LoadState: u.LoadState, ActiveState: u.ActiveState, SubState: u.SubState,
			Since: nullInt(u.Since), Restarts: u.Restarts, Memory: nullInt(u.Memory),
		}
		if u.CPUPercent != nil {
			p.CpuPercent = sql.NullFloat64{Float64: *u.CPUPercent, Valid: true}
		}
		if err := q.UpsertNodeService(ctx, p); err != nil {
			return fmt.Errorf("store %s: %w", u.Name, err)
		}
	}
	if err := q.DeleteMissingNodeServices(ctx, nodeID); err != nil {
		return err
	}
	return tx.Commit()
}

func nullInt(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

// cutRunes keeps the first max characters of s.
func cutRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
