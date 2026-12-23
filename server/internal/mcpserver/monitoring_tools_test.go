package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

func newMonitoredHub(t *testing.T) (*testHub, func(tool string, args any, want string, wantFailed bool)) {
	t.Helper()
	h := newTestHub(t)
	ctx := context.Background()
	mustExec(t, h.repo.OperationalDB, `INSERT INTO nodes (id, name, ip) VALUES (1, 'web', '10.0.0.1')`)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO node_sys_info (node_id, os) VALUES (1, 'linux')`)
	nodes := services.NewNodeService(ctx, h.repo, services.AgentEnrollment{})
	addMetricsTool(h.Server, nodes)
	addAlertsTool(h.Server, nodes, services.NewAlertService(ctx, h.repo))
	addServicesTool(h.Server, services.NewServiceService(ctx, h.repo, tcpserver.NewRegistry()))
	s := h.connect(t, h.token(t, "viewer"))
	return h, func(tool string, args any, want string, wantFailed bool) {
		t.Helper()
		if got, failed := call(t, s, tool, args); got != want || failed != wantFailed {
			t.Errorf("%s(%+v) = %s, failed %v; want %s, %v", tool, args, got, failed, want, wantFailed)
		}
	}
}

func TestMetricsTool(t *testing.T) {
	h, expect := newMonitoredHub(t)
	expect("get_metrics", metricsInput{NodeID: 1}, `{"range":"1h","samples":0}`, false)

	mustExec(t, h.repo.TimeseriesDB, `INSERT INTO system_stats (timestamp, node_id, stat_type, cpu_id, value) VALUES
		(strftime('%s', 'now', '-2 hours'), 1, 'cpu', 1, 90), (strftime('%s', 'now', '-1 minute'), 1, 'cpu', 1, 10.456)`)
	s := h.connect(t, h.token(t, "operator"))
	for in, want := range map[metricsInput]string{
		{NodeID: 1}:              `{"cpu_percent":{"avg":10.46,"latest":10.46,"max":10.46,"min":10.46},"latest_at":"`,
		{NodeID: 1, Range: "1d"}: `{"cpu_percent":{"avg":50.23,"latest":10.46,"max":90,"min":10.46},"latest_at":"`,
	} {
		if got, failed := call(t, s, "get_metrics", in); failed || !strings.HasPrefix(got, want) {
			t.Errorf("get_metrics(%+v) = %s, want prefix %s", in, got, want)
		}
	}
	expect("get_metrics", metricsInput{NodeID: 1, Range: "1y"}, errBadRange.Error(), true)
	expect("get_metrics", metricsInput{NodeID: 9}, errNodeNotFound.Error(), true)
}

func TestAlertsTool(t *testing.T) {
	h, expect := newMonitoredHub(t)
	expect("list_alerts", nodeInput{1}, `{"alerts":[]}`, false)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO alerts (id, node_id, metric, duration, threshold, net_send_threshold, is_active, email, discord_webhook) VALUES
		(1, 1, 'cpu', 5, 90, 0, 1, 'ops@example.com', 'https://discord.com/api/webhooks/secret'), (2, 1, 'net', 10, 0, 1000000, 0, '', ''),
		(3, 1, 'service', 15, 0, 0, 1, '', '')`)
	// Without the email address and the webhook URL.
	expect("list_alerts", nodeInput{1}, `{"alerts":[{"active":true,"duration_minutes":15,"id":3,"metric":"service","threshold":0},`+
		`{"active":false,"duration_minutes":10,"id":2,"metric":"net","network_sent_bytes_per_second":1000000},`+
		`{"active":true,"duration_minutes":5,"id":1,"metric":"cpu","threshold":90}]}`, false)
	expect("list_alerts", nodeInput{9}, errNodeNotFound.Error(), true)
}

func TestServicesTool(t *testing.T) {
	h, expect := newMonitoredHub(t)
	mustExec(t, h.repo.OperationalDB, `INSERT INTO node_services (node_id, name, description, load_state, active_state, sub_state, since, restarts, memory, cpu_percent, starred, present) VALUES
		(1, 'cron.service', 'Scheduler', 'loaded', 'active', 'running', 1798020754, 0, 1024, 0.5, 0, 1),
		(1, 'gone.service', 'Old app', 'loaded', 'active', 'running', 1798020754, 0, 1024, 0.5, 1, 0),
		(1, 'nginx.service', 'Web server', 'loaded', 'failed', 'failed', 1798020754, 3, NULL, NULL, 1, 1)`)
	const (
		cron  = `{"cpu_percent":0.5,"description":"Scheduler","memory_bytes":1024,"name":"cron.service","since":"2026-12-23T10:12:34Z","state":"active","sub_state":"running"}`
		gone  = `{"description":"Old app","name":"gone.service","starred":true,"state":"missing"}`
		nginx = `{"description":"Web server","name":"nginx.service","restarts":3,"since":"2026-12-23T10:12:34Z","starred":true,"state":"failed","sub_state":"failed"}`
	)
	for _, c := range []struct {
		in   servicesInput
		want []string
	}{
		{servicesInput{NodeID: 1}, []string{cron, gone, nginx}},
		{servicesInput{NodeID: 1, State: "failed"}, []string{nginx}},
		{servicesInput{NodeID: 1, State: "active"}, []string{cron}},
		{servicesInput{NodeID: 1, Search: "WEB"}, []string{nginx}},
		{servicesInput{NodeID: 1, Starred: true}, []string{gone, nginx}},
	} {
		expect("list_services", c.in, `{"online":false,"services":[`+strings.Join(c.want, ",")+`],"total":3}`, false)
	}
	expect("list_services", servicesInput{NodeID: 9}, errNodeNotFound.Error(), true)
}
