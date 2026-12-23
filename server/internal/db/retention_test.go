package db

import (
	"context"
	"testing"
)

func TestTrimMcpCalls(t *testing.T) {
	operationalDB, timeseriesDB, err := InitializeDatabases(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer operationalDB.Close()
	defer timeseriesDB.Close()
	mustExec(t, operationalDB, `INSERT INTO mcp_calls (username, token_name, tool, result, created_at) VALUES
		('ops', 'laptop', 'old', 'ok', strftime('%s', 'now', '-91 days')),
		('ops', 'laptop', 'kept', 'ok', strftime('%s', 'now', '-89 days')),
		('ops', 'laptop', 'new', 'ok', strftime('%s', 'now'))`)

	trimMcpCalls(context.Background(), New(operationalDB))

	var n, old int
	if err := operationalDB.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE tool = 'old') FROM mcp_calls`).Scan(&n, &old); err != nil {
		t.Fatal(err)
	}
	if n != 2 || old != 0 {
		t.Errorf("%d entries left, %d of them expired; want 2 and 0", n, old)
	}
}
