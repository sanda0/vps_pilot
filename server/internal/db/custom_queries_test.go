package db

import (
	"context"
	"testing"
)

func TestSummarizeNodeStats(t *testing.T) {
	operationalDB, timeseriesDB, err := InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer operationalDB.Close()
	defer timeseriesDB.Close()
	// Before 100 is out of the window; node 2 is another node.
	mustExec(t, timeseriesDB, `INSERT INTO system_stats (timestamp, node_id, stat_type, cpu_id, value) VALUES
		(99, 1, 'cpu', 1, 100), (100, 1, 'cpu', 1, 10), (100, 1, 'cpu', 2, 30), (105, 1, 'cpu', 1, 50), (105, 1, 'cpu', 2, 70),
		(110, 1, 'cpu', 1, 0), (110, 1, 'cpu', 2, 20), (105, 2, 'cpu', 1, 99), (100, 1, 'mem', 0, 40), (110, 1, 'mem', 0, 42)`)
	mustExec(t, timeseriesDB, `INSERT INTO net_stat (timestamp, node_id, sent, recv) VALUES (100, 1, 1000, 5), (105, 1, 3000, 5)`)

	got, err := New(timeseriesDB).SummarizeNodeStats(context.Background(), 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	want := NodeStatSummary{
		CPU:     StatSummary{Count: 3, Min: 10, Avg: 30, Max: 60, Latest: 10, LatestAt: 110},
		Memory:  StatSummary{Count: 2, Min: 40, Avg: 41, Max: 42, Latest: 42, LatestAt: 110},
		NetSent: StatSummary{Count: 2, Min: 1000, Avg: 2000, Max: 3000, Latest: 3000, LatestAt: 105},
		NetRecv: StatSummary{Count: 2, Min: 5, Avg: 5, Max: 5, Latest: 5, LatestAt: 105},
	}
	if got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
