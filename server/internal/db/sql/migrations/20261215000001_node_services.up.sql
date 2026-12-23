-- The systemd services each agent reports in its latest `services`
-- snapshot. Only the current state is kept, no history.
CREATE TABLE node_services (
  node_id INTEGER NOT NULL,
  name TEXT NOT NULL,                        -- unit name, e.g. nginx.service
  description TEXT NOT NULL DEFAULT '',
  load_state TEXT NOT NULL DEFAULT '',
  active_state TEXT NOT NULL DEFAULT '',     -- active, inactive, failed, activating, deactivating, …
  sub_state TEXT NOT NULL DEFAULT '',
  since INTEGER,                             -- when active_state last changed, Unix seconds
  restarts INTEGER NOT NULL DEFAULT 0,       -- systemd's NRestarts
  memory INTEGER,                            -- bytes
  cpu_percent REAL,                          -- of one core
  starred INTEGER NOT NULL DEFAULT 0,
  present INTEGER NOT NULL DEFAULT 1,        -- 0: starred, but missing from the latest snapshot
  updated_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
  PRIMARY KEY (node_id, name),
  FOREIGN KEY (node_id) REFERENCES nodes (id) ON DELETE CASCADE
);
