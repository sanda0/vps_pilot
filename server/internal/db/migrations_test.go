package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// The agent_enrollment migration rebuilds the nodes table. Child rows must
// survive it (DROP TABLE with foreign keys on would cascade-delete them).
func TestAgentEnrollmentMigrationKeepsChildRows(t *testing.T) {
	sqlDB, err := initSQLiteDB(filepath.Join(t.TempDir(), "operational.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	if err := createMigrationsTable(sqlDB); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(string(OperationalDB), &DefaultMigrationConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.Version >= "20261020000002" {
			break
		}
		if err := applyMigration(sqlDB, m); err != nil {
			t.Fatal(err)
		}
	}

	mustExec(t, sqlDB, `INSERT INTO nodes (id, name, ip) VALUES (1, 'web', '10.0.0.1')`)
	mustExec(t, sqlDB, `INSERT INTO node_sys_info (node_id, os) VALUES (1, 'linux')`)
	mustExec(t, sqlDB, `INSERT INTO projects (node_id, name, path) VALUES (1, 'app', '/srv/app')`)

	if err := RunMigrations(sqlDB, string(OperationalDB)); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"nodes", "node_sys_info", "projects"} {
		var n int
		if err := sqlDB.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%s: got %d rows after migration, want 1", table, n)
		}
	}

	// ip is no longer unique: two nodes behind the same NAT are fine.
	mustExec(t, sqlDB, `INSERT INTO nodes (name, ip, agent_id) VALUES ('web2', '10.0.0.1', 'a')`)

	// Foreign keys are still enforced on pooled connections afterwards.
	if _, err := sqlDB.Exec(`INSERT INTO node_sys_info (node_id, os) VALUES (999, 'linux')`); err == nil {
		t.Error("expected foreign key violation for unknown node")
	}
}

// disk_stat lives in the timeseries DB only, next to system_stats and net_stat.
func TestDiskStatMigrationGoesToTimeseries(t *testing.T) {
	for _, tc := range []struct {
		dbType DatabaseType
		want   bool
	}{
		{TimeseriesDB, true},
		{OperationalDB, false},
	} {
		sqlDB, err := initSQLiteDB(filepath.Join(t.TempDir(), string(tc.dbType)+".db"))
		if err != nil {
			t.Fatal(err)
		}
		if err := RunMigrations(sqlDB, string(tc.dbType)); err != nil {
			t.Fatal(err)
		}
		var n int
		err = sqlDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'disk_stat'`).Scan(&n)
		sqlDB.Close()
		if err != nil {
			t.Fatal(err)
		}
		if got := n == 1; got != tc.want {
			t.Errorf("%s: disk_stat exists = %v, want %v", tc.dbType, got, tc.want)
		}
	}
}

func mustExec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// Users that exist before the user_roles migration were created as the
// superuser and become admins; later rows default to viewer.
func TestUserRolesMigrationMakesExistingUsersAdmin(t *testing.T) {
	sqlDB, err := initSQLiteDB(filepath.Join(t.TempDir(), "operational.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	if err := createMigrationsTable(sqlDB); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(string(OperationalDB), &DefaultMigrationConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.Version >= "20261205000001" {
			break
		}
		if err := applyMigration(sqlDB, m); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(t, sqlDB, `INSERT INTO users (username, email, password_hash) VALUES ('admin', 'a@example.com', 'x')`)

	if err := RunMigrations(sqlDB, string(OperationalDB)); err != nil {
		t.Fatal(err)
	}

	var role string
	if err := sqlDB.QueryRow(`SELECT role FROM users WHERE email = 'a@example.com'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "admin" {
		t.Errorf("existing user role = %q, want admin", role)
	}

	mustExec(t, sqlDB, `INSERT INTO users (username, email, password_hash) VALUES ('new', 'n@example.com', 'x')`)
	if err := sqlDB.QueryRow(`SELECT role FROM users WHERE email = 'n@example.com'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != "viewer" {
		t.Errorf("new user default role = %q, want viewer", role)
	}

	if _, err := sqlDB.Exec(`INSERT INTO users (username, email, password_hash, role) VALUES ('r', 'r@example.com', 'x', 'root')`); err == nil {
		t.Error("expected the CHECK constraint to reject an unknown role")
	}
}

// Destinations already set on alerts become hub-wide destinations, once
// each. One that only disabled alerts used starts disabled.
func TestNotificationDestinationsMigrationCopiesAlertTargets(t *testing.T) {
	sqlDB, err := initSQLiteDB(filepath.Join(t.TempDir(), "operational.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	if err := createMigrationsTable(sqlDB); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations(string(OperationalDB), &DefaultMigrationConfig)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations {
		if m.Version >= "20261216000001" {
			break
		}
		if err := applyMigration(sqlDB, m); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(t, sqlDB, `INSERT INTO alerts (node_id, metric, duration, email, discord_webhook, slack_webhook, is_active) VALUES
		(1, 'cpu', 5, 'ops@example.com', 'https://discord.example/a', '', 1),
		(2, 'mem', 5, ' ops@example.com ', NULL, 'https://slack.example/s', 1),
		(3, 'disk', 5, 'old@example.com', 'https://discord.example/a', NULL, 0)`)

	if err := RunMigrations(sqlDB, string(OperationalDB)); err != nil {
		t.Fatal(err)
	}

	rows, err := sqlDB.Query(`SELECT kind, target, enabled FROM notification_destinations ORDER BY kind, target`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type dest struct {
		kind, target string
		enabled      bool
	}
	var got []dest
	for rows.Next() {
		var d dest
		if err := rows.Scan(&d.kind, &d.target, &d.enabled); err != nil {
			t.Fatal(err)
		}
		got = append(got, d)
	}
	want := []dest{
		{"discord", "https://discord.example/a", true},
		{"email", "old@example.com", false},
		{"email", "ops@example.com", true},
		{"slack", "https://slack.example/s", true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %v, want %v", i, got[i], want[i])
		}
	}

	if _, err := sqlDB.Exec(`INSERT INTO notification_destinations (kind, target) VALUES ('sms', '+1')`); err == nil {
		t.Error("expected the CHECK constraint to reject an unknown kind")
	}
}
