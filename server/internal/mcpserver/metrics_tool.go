package mcpserver

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

// metricRanges are the time ranges get_metrics takes. Metrics are kept for 7
// days.
var metricRanges = map[string]time.Duration{
	"5m": 5 * time.Minute, "15m": 15 * time.Minute, "1h": time.Hour, "6h": 6 * time.Hour,
	"1d": 24 * time.Hour, "2d": 48 * time.Hour, "7d": 7 * 24 * time.Hour,
}

const defaultMetricRange = "1h"

var errBadRange = errors.New("range must be 5m, 15m, 1h, 6h, 1d, 2d or 7d")

type metricsInput struct {
	NodeID int32  `json:"node_id" jsonschema:"the node's ID, from list_nodes"`
	Range  string `json:"range,omitempty" jsonschema:"how far back to look: 5m, 15m, 1h, 6h, 1d, 2d or 7d; default 1h"`
}

type metricSummary struct {
	Min    float64 `json:"min"`
	Avg    float64 `json:"avg"`
	Max    float64 `json:"max"`
	Latest float64 `json:"latest"`
}

type metricsOutput struct {
	Range    string `json:"range"`
	Samples  int64  `json:"samples" jsonschema:"0 if the node sent no metrics in the range"`
	LatestAt string `json:"latest_at,omitempty"`
	// A metric without samples is left out.
	CPU     *metricSummary `json:"cpu_percent,omitempty" jsonschema:"average of all cores"`
	Memory  *metricSummary `json:"memory_percent,omitempty"`
	Disk    *metricSummary `json:"disk_percent,omitempty" jsonschema:"used space of the root filesystem"`
	NetSent *metricSummary `json:"network_sent_bytes_per_second,omitempty"`
	NetRecv *metricSummary `json:"network_received_bytes_per_second,omitempty"`
}

func newMetricSummary(s db.StatSummary) *metricSummary {
	if s.Count == 0 {
		return nil
	}
	round := func(v float64) float64 { return math.Round(v*100) / 100 }
	return &metricSummary{Min: round(s.Min), Avg: round(s.Avg), Max: round(s.Max), Latest: round(s.Latest)}
}

func addMetricsTool(s *Server, nodes services.NodeService) {
	addTool(s, roles.Viewer, readOnly("get_metrics", "Get metrics",
		"Get the minimum, average, maximum and latest CPU, memory, disk and network usage of a node over a time range."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in metricsInput) (*mcp.CallToolResult, metricsOutput, error) {
			if in.Range == "" {
				in.Range = defaultMetricRange
			}
			window, ok := metricRanges[in.Range]
			if !ok {
				return nil, metricsOutput{}, errBadRange
			}
			if _, err := findNode(nodes, in.NodeID); err != nil {
				return nil, metricsOutput{}, err
			}
			sum, err := nodes.StatSummary(ctx, int64(in.NodeID), window)
			if err != nil {
				return nil, metricsOutput{}, internalError("summarize metrics", err)
			}
			return nil, metricsOutput{
				Range: in.Range, Samples: sum.CPU.Count, LatestAt: utcTime(sum.CPU.LatestAt),
				CPU: newMetricSummary(sum.CPU), Memory: newMetricSummary(sum.Memory), Disk: newMetricSummary(sum.Disk),
				NetSent: newMetricSummary(sum.NetSent), NetRecv: newMetricSummary(sum.NetRecv),
			}, nil
		})
}
