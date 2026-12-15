-- Where alerts are sent. Every alert goes to every enabled destination;
-- the per-alert email, discord_webhook and slack_webhook columns are no
-- longer read.
CREATE TABLE notification_destinations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL CHECK (kind IN ('email', 'discord', 'slack')),
  target TEXT NOT NULL,                      -- email address or webhook URL
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now')),
  UNIQUE (kind, target)
);

-- Keep sending where alerts were sent before. A destination that only
-- disabled alerts used starts disabled.
INSERT INTO notification_destinations (kind, target, enabled)
SELECT kind, target, MAX(active) FROM (
  SELECT 'email' AS kind, TRIM(email) AS target, COALESCE(is_active, 1) AS active FROM alerts
  UNION ALL
  SELECT 'discord', TRIM(discord_webhook), COALESCE(is_active, 1) FROM alerts
  UNION ALL
  SELECT 'slack', TRIM(slack_webhook), COALESCE(is_active, 1) FROM alerts
)
WHERE target IS NOT NULL AND target != ''
GROUP BY kind, target
ORDER BY kind, target;
