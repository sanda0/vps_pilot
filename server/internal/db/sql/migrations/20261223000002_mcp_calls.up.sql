-- Audit log of MCP tool calls made with a valid API token (docs/MCP.md),
-- including refused and failed ones. Tool output is never stored.
CREATE TABLE mcp_calls (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER,
  username TEXT NOT NULL,                    -- kept if the user is deleted
  token_name TEXT NOT NULL,                  -- kept if the token is revoked
  tool TEXT NOT NULL,
  arguments TEXT NOT NULL DEFAULT '',        -- JSON, shortened if long
  result TEXT NOT NULL CHECK (result IN ('ok', 'refused', 'error')),
  error TEXT NOT NULL DEFAULT '',
  duration_ms INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
  FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_mcp_calls_created ON mcp_calls (created_at);
