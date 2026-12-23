package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

// alertRule is an alert without its email and webhook columns: alerts don't
// use them any more, but old rows still hold webhook URLs, which are secrets.
type alertRule struct {
	ID        int64    `json:"id"`
	Metric    string   `json:"metric" jsonschema:"cpu, mem, disk, net or service (the node's starred services)"`
	Active    bool     `json:"active"`
	Threshold *float64 `json:"threshold,omitempty" jsonschema:"percent for cpu, mem and disk; number of restarts for service, where 0 means only failures alert"`
	// For net; one that is off is left out.
	NetSent *float64 `json:"network_sent_bytes_per_second,omitempty"`
	NetRecv *float64 `json:"network_received_bytes_per_second,omitempty"`
	Minutes int64    `json:"duration_minutes" jsonschema:"how long to wait before notifying again; for service, also the window restarts are counted in"`
}

type alertList struct {
	Alerts []alertRule `json:"alerts"`
}

func newAlertRule(a db.Alert) alertRule {
	out := alertRule{ID: a.ID, Metric: a.Metric, Active: a.IsActive.Int64 != 0, Minutes: a.Duration}
	if a.Metric != "net" {
		out.Threshold = &a.Threshold.Float64
		return out
	}
	if a.NetSendThreshold.Float64 > 0 {
		out.NetSent = &a.NetSendThreshold.Float64
	}
	if a.NetReceThreshold.Float64 > 0 {
		out.NetRecv = &a.NetReceThreshold.Float64
	}
	return out
}

func addAlertsTool(s *Server, nodes services.NodeService, alerts services.AlertService) {
	addTool(s, roles.Viewer, readOnly("list_alerts", "List alert rules",
		"List a node's alert rules. These are the rules, not a history of alerts that were sent."),
		func(_ context.Context, _ *mcp.CallToolRequest, in nodeInput) (*mcp.CallToolResult, alertList, error) {
			if _, err := findNode(nodes, in.NodeID); err != nil {
				return nil, alertList{}, err
			}
			rows, err := alerts.GetAlerts(in.NodeID, -1, 0) // -1: no limit
			if err != nil {
				return nil, alertList{}, internalError("list alerts", err)
			}
			out := alertList{Alerts: make([]alertRule, 0, len(rows))}
			for _, a := range rows {
				out.Alerts = append(out.Alerts, newAlertRule(a))
			}
			return nil, out, nil
		})
}
