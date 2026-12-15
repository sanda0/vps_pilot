package tcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
}

func NewServices(repo *db.Repo) *Services {
	return &Services{repo: repo}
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
	if err := s.store(ctx, c.NodeID, list.Units); err != nil {
		fmt.Printf("HandleServices: node %d: %v\n", c.NodeID, err)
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
