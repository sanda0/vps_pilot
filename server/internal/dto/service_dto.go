package dto

import "github.com/sanda0/vps_pilot/internal/db"

// ServiceDto is one systemd service on a node, from its agent's latest
// services snapshot.
type ServiceDto struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	LoadState   string   `json:"load_state"`
	ActiveState string   `json:"active_state"` // active, inactive, failed, activating, deactivating, …
	SubState    string   `json:"sub_state"`
	Since       *int64   `json:"since"`       // Unix seconds when active_state last changed
	Restarts    int64    `json:"restarts"`    // automatic restarts by systemd
	Memory      *int64   `json:"memory"`      // bytes
	CPUPercent  *float64 `json:"cpu_percent"` // of one core
	Starred     bool     `json:"starred"`
	// Present is false for a starred service missing from the latest
	// snapshot: removed, renamed or no longer loaded.
	Present   bool  `json:"present"`
	UpdatedAt int64 `json:"updated_at"`
}

func NewServiceDto(s db.NodeService) ServiceDto {
	out := ServiceDto{
		Name: s.Name, Description: s.Description, LoadState: s.LoadState, ActiveState: s.ActiveState,
		SubState: s.SubState, Restarts: s.Restarts, Starred: s.Starred != 0, Present: s.Present != 0,
		UpdatedAt: s.UpdatedAt,
	}
	if s.Since.Valid {
		out.Since = &s.Since.Int64
	}
	if s.Memory.Valid {
		out.Memory = &s.Memory.Int64
	}
	if s.CpuPercent.Valid {
		out.CPUPercent = &s.CpuPercent.Float64
	}
	return out
}

// NodeServicesDto is a node's services and whether its agent reports them.
type NodeServicesDto struct {
	Services []ServiceDto `json:"data"`
	Online   bool         `json:"online"`
	// Supported says whether the connected agent reports services: false
	// for an agent without systemd or older than v0.8, null while offline.
	Supported *bool `json:"supported"`
}

// StarServiceRequest stars or unstars a service.
type StarServiceRequest struct {
	Starred *bool `json:"starred" binding:"required"`
}
