package mcpserver

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/utils"
)

var errNodeNotFound = errors.New("node not found; list_nodes returns the node IDs")

// utcTime formats a Unix time, or returns "" for 0 (never).
func utcTime(unix int64) string {
	if unix == 0 {
		return ""
	}
	return time.Unix(unix, 0).UTC().Format(time.RFC3339)
}

type noInput struct{}

type nodeInput struct {
	NodeID int32 `json:"node_id" jsonschema:"the node's ID, from list_nodes"`
}

type nodeSummary struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	IP       string `json:"ip"`
	Online   bool   `json:"online" jsonschema:"whether the node's agent is connected now"`
	LastSeen string `json:"last_seen,omitempty" jsonschema:"when the node last sent metrics; absent if never"`
}

type nodeList struct {
	Nodes []nodeSummary `json:"nodes"`
}

type nodeDetails struct {
	nodeSummary
	OS              string  `json:"os"`
	Platform        string  `json:"platform"`
	PlatformVersion string  `json:"platform_version"`
	KernelVersion   string  `json:"kernel_version"`
	CPUs            int64   `json:"cpus"`
	TotalMemoryGB   float64 `json:"total_memory_gb"`
}

// findNode returns errNodeNotFound for an ID that isn't a node's.
func findNode(nodes services.NodeService, id int32) (db.GetNodeWithSysInfoRow, error) {
	n, err := nodes.GetNode(id)
	if errors.Is(err, sql.ErrNoRows) {
		return n, errNodeNotFound
	}
	if err != nil {
		return n, internalError("get node", err)
	}
	return n, nil
}

func addNodeTools(s *Server, nodes services.NodeService) {
	summary := func(id int64, name, ip string) nodeSummary {
		status := nodes.Status(id)
		return nodeSummary{ID: id, Name: name, IP: ip, Online: status.Online, LastSeen: utcTime(status.LastSeen)}
	}

	addTool(s, roles.Viewer, readOnly("list_nodes", "List nodes", "List the monitored servers (nodes) and whether each is online."),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (*mcp.CallToolResult, nodeList, error) {
			rows, err := nodes.GetNodesWithSysInfo("", -1, 1) // -1: no limit
			if err != nil {
				return nil, nodeList{}, internalError("list nodes", err)
			}
			out := nodeList{Nodes: make([]nodeSummary, 0, len(rows))}
			for _, n := range rows {
				out.Nodes = append(out.Nodes, summary(n.ID, n.Name.String, n.Ip))
			}
			return nil, out, nil
		})

	addTool(s, roles.Viewer, readOnly("get_node", "Get node", "Get one node's status, operating system, CPU count and memory."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in nodeInput) (*mcp.CallToolResult, nodeDetails, error) {
			n, err := findNode(nodes, in.NodeID)
			if err != nil {
				return nil, nodeDetails{}, err
			}
			return nil, nodeDetails{
				nodeSummary: summary(n.ID, n.Name.String, n.Ip),
				OS:          n.Os.String, Platform: n.Platform.String, PlatformVersion: n.PlatformVersion.String,
				KernelVersion: n.KernelVersion.String, CPUs: n.Cpus.Int64,
				TotalMemoryGB: utils.BytesToGB(n.TotalMemory.Float64),
			}, nil
		})
}
