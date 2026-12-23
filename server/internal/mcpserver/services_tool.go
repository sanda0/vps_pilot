package mcpserver

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
)

type servicesInput struct {
	NodeID  int32  `json:"node_id" jsonschema:"the node's ID, from list_nodes"`
	State   string `json:"state,omitempty" jsonschema:"only services in this state: active, inactive, failed, activating or deactivating"`
	Search  string `json:"search,omitempty" jsonschema:"only services with this text in their name or description"`
	Starred bool   `json:"starred,omitempty" jsonschema:"only starred services, the ones that can alert"`
}

type serviceStatus struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	State       string   `json:"state" jsonschema:"active, inactive, failed, …; missing if a starred service is no longer loaded"`
	SubState    string   `json:"sub_state,omitempty"`
	Since       string   `json:"since,omitempty" jsonschema:"when the state last changed"`
	Restarts    int64    `json:"restarts,omitempty" jsonschema:"automatic restarts by systemd"`
	MemoryBytes *int64   `json:"memory_bytes,omitempty"`
	CPUPercent  *float64 `json:"cpu_percent,omitempty" jsonschema:"of one core"`
	Starred     bool     `json:"starred,omitempty"`
}

type serviceList struct {
	Online bool   `json:"online" jsonschema:"false: the node is offline and this is its last report"`
	Note   string `json:"note,omitempty"`
	Total  int    `json:"total" jsonschema:"services on the node, before filtering"`
	// Matching services.
	Services []serviceStatus `json:"services"`
}

func (in servicesInput) matches(s serviceStatus) bool {
	search := strings.ToLower(in.Search)
	return (in.State == "" || strings.EqualFold(in.State, s.State)) && (!in.Starred || s.Starred) &&
		(strings.Contains(strings.ToLower(s.Name), search) || strings.Contains(strings.ToLower(s.Description), search))
}

func newServiceStatus(s dto.ServiceDto) serviceStatus {
	out := serviceStatus{
		Name: s.Name, Description: s.Description, State: s.ActiveState, SubState: s.SubState,
		Restarts: s.Restarts, MemoryBytes: s.Memory, CPUPercent: s.CPUPercent, Starred: s.Starred,
	}
	if s.Since != nil {
		out.Since = utcTime(*s.Since)
	}
	if !s.Present {
		// The rest is from before it went away.
		return serviceStatus{Name: s.Name, Description: s.Description, State: "missing", Starred: s.Starred}
	}
	return out
}

func addServicesTool(s *Server, svc services.ServiceService) {
	addTool(s, roles.Viewer, readOnly("list_services", "List services",
		"List a node's systemd services with their state, restarts, memory and CPU. A node can have hundreds: filter by state, search or starred when you can."),
		func(_ context.Context, _ *mcp.CallToolRequest, in servicesInput) (*mcp.CallToolResult, serviceList, error) {
			list, err := svc.List(int64(in.NodeID))
			if errors.Is(err, services.ErrNodeNotFound) {
				return nil, serviceList{}, errNodeNotFound
			}
			if err != nil {
				return nil, serviceList{}, internalError("list services", err)
			}
			out := serviceList{Online: list.Online, Total: len(list.Services), Services: []serviceStatus{}}
			if list.Supported != nil && !*list.Supported {
				out.Note = "this node's agent doesn't report services: it is older than v0.8 or can't reach systemd"
			}
			for _, row := range list.Services {
				if st := newServiceStatus(row); in.matches(st) {
					out.Services = append(out.Services, st)
				}
			}
			return nil, out, nil
		})
}
