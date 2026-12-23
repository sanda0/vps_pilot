package db

import (
	"context"
	"fmt"
	"time"
)

type GetCPUStatsParams struct {
	NodeID    int32 `json:"node_id"`
	TimeRange int64 `json:"time_range"` // in seconds
	CpuCount  int32 `json:"cpu_count"`
}

func (q *Queries) GetCPUStats(ctx context.Context, arg GetCPUStatsParams) ([]map[string]interface{}, error) {
	// Calculate cutoff timestamp
	cutoffTime := time.Now().Unix() - arg.TimeRange

	// Query to get all CPU stats within time range
	// We'll need to pivot the data in Go since SQLite doesn't have crosstab
	query := `
		SELECT timestamp, cpu_id, value
		FROM system_stats
		WHERE node_id = ?
		  AND stat_type = 'cpu'
		  AND timestamp >= ?
		ORDER BY timestamp, cpu_id
	`

	rows, err := q.db.QueryContext(ctx, query, arg.NodeID, cutoffTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Map to group by timestamp; order keeps the timestamps sorted, since
	// iterating a Go map is random and the chart needs points in time order
	timeMap := make(map[int64]map[string]interface{})
	var order []int64

	for rows.Next() {
		var timestamp int64
		var cpuID int32
		var value float64

		if err := rows.Scan(&timestamp, &cpuID, &value); err != nil {
			return nil, err
		}

		// Initialize map for this timestamp if it doesn't exist
		if _, exists := timeMap[timestamp]; !exists {
			timeMap[timestamp] = make(map[string]interface{})
			timeMap[timestamp]["timestamp"] = timestamp
			timeMap[timestamp]["time"] = time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
			order = append(order, timestamp)
		}

		// Add CPU value
		timeMap[timestamp][fmt.Sprintf("cpu_%d", cpuID)] = value
	}

	// Convert map to slice
	result := make([]map[string]interface{}, 0, len(order))
	for _, ts := range order {
		result = append(result, timeMap[ts])
	}

	return result, nil
}

// Helper function to parse time range string to int
func mustParseInt(s string) int {
	var val int
	fmt.Sscanf(s, "%d", &val)
	return val
}

// StatSummary sums up a metric's samples. Count is 0 if there are none.
type StatSummary struct {
	Count                 int64
	Min, Avg, Max, Latest float64
	LatestAt              int64 // Unix time
}

// summarize runs over the (timestamp, value) rows points selects.
func (q *Queries) summarize(ctx context.Context, points string, args ...any) (StatSummary, error) {
	var s StatSummary
	err := q.db.QueryRowContext(ctx, `
		WITH points AS MATERIALIZED (`+points+`)
		SELECT COUNT(*), COALESCE(MIN(value), 0), COALESCE(AVG(value), 0), COALESCE(MAX(value), 0),
			COALESCE((SELECT value FROM points ORDER BY timestamp DESC LIMIT 1), 0), COALESCE(MAX(timestamp), 0)
		FROM points`, args...).Scan(&s.Count, &s.Min, &s.Avg, &s.Max, &s.Latest, &s.LatestAt)
	return s, err
}

// NodeStatSummary sums up a node's metrics since a Unix time. CPU is the
// average of all cores in each sample, as alerts use it.
type NodeStatSummary struct {
	CPU, Memory, Disk, NetSent, NetRecv StatSummary
}

func (q *Queries) SummarizeNodeStats(ctx context.Context, nodeID, since int64) (NodeStatSummary, error) {
	var out NodeStatSummary
	for _, m := range []struct {
		into   *StatSummary
		points string
	}{
		{&out.CPU, `SELECT timestamp, AVG(value) AS value FROM system_stats
			WHERE node_id = ? AND timestamp >= ? AND stat_type = 'cpu' GROUP BY timestamp`},
		{&out.Memory, `SELECT timestamp, value FROM system_stats WHERE node_id = ? AND timestamp >= ? AND stat_type = 'mem'`},
		{&out.Disk, `SELECT timestamp, value FROM disk_stat WHERE node_id = ? AND timestamp >= ?`},
		{&out.NetSent, `SELECT timestamp, sent AS value FROM net_stat WHERE node_id = ? AND timestamp >= ?`},
		{&out.NetRecv, `SELECT timestamp, recv AS value FROM net_stat WHERE node_id = ? AND timestamp >= ?`},
	} {
		var err error
		if *m.into, err = q.summarize(ctx, m.points, nodeID, since); err != nil {
			return out, err
		}
	}
	return out, nil
}
