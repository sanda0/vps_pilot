-- Per-user API tokens for the MCP server (docs/MCP.md). Only the SHA-256 of
-- a token is stored. Revoking a token deletes its row.
CREATE TABLE api_tokens (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL,
  name TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  role TEXT NOT NULL CHECK (role IN ('admin', 'operator', 'viewer')),
  expires_at INTEGER,                        -- NULL: never
  last_used_at INTEGER,                      -- to the minute
  created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
  UNIQUE (user_id, name),
  FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
