package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
)

var ErrServiceNotFound = errors.New("service not found")

// ServiceAgents reaches live agents (implemented by tcpserver.Registry).
type ServiceAgents interface {
	Get(nodeID int64) (*tcpserver.ConnContext, bool)
}

// ServiceService lists a node's systemd services and stars them. It only
// reads what agents report: nothing here starts or stops a service.
type ServiceService interface {
	List(nodeID int64) (dto.NodeServicesDto, error)
	SetStarred(nodeID int64, name string, starred bool) error
}

type serviceService struct {
	ctx    context.Context
	repo   *db.Repo
	agents ServiceAgents
}

func NewServiceService(ctx context.Context, repo *db.Repo, agents ServiceAgents) ServiceService {
	return &serviceService{ctx: ctx, repo: repo, agents: agents}
}

func (s *serviceService) node(nodeID int64) error {
	_, err := s.repo.Queries.GetNode(s.ctx, nodeID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNodeNotFound
	}
	return err
}

// List returns the node's services by name. They stay listed, as last
// reported, while the node is offline.
func (s *serviceService) List(nodeID int64) (dto.NodeServicesDto, error) {
	if err := s.node(nodeID); err != nil {
		return dto.NodeServicesDto{}, err
	}
	rows, err := s.repo.Queries.ListNodeServices(s.ctx, nodeID)
	if err != nil {
		return dto.NodeServicesDto{}, err
	}
	out := dto.NodeServicesDto{Services: make([]dto.ServiceDto, len(rows))}
	for i, r := range rows {
		out.Services[i] = dto.NewServiceDto(r)
	}
	if c, ok := s.agents.Get(nodeID); ok {
		supported := c.Supports(tcpserver.FeatureServices)
		out.Online, out.Supported = true, &supported
	}
	return out, nil
}

// SetStarred stars or unstars one of the node's services. Starred services
// raise alerts when they fail or keep restarting.
func (s *serviceService) SetStarred(nodeID int64, name string, starred bool) error {
	if err := s.node(nodeID); err != nil {
		return err
	}
	var v int64
	if starred {
		v = 1
	}
	n, err := s.repo.Queries.SetNodeServiceStarred(s.ctx, db.SetNodeServiceStarredParams{
		Starred: v, NodeID: nodeID, Name: name,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrServiceNotFound
	}
	return nil
}
