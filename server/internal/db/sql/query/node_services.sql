-- name: MarkNodeServicesMissing :exec
-- Before a snapshot is stored: units it doesn't list stay missing.
UPDATE node_services SET present = 0 WHERE node_id = ?;

-- name: UpsertNodeService :exec
-- From a services snapshot. Keeps the star.
INSERT INTO node_services (
  node_id, name, description, load_state, active_state, sub_state, since,
  restarts, memory, cpu_percent, present, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, strftime('%s', 'now'))
ON CONFLICT (node_id, name) DO UPDATE SET
  description = excluded.description,
  load_state = excluded.load_state,
  active_state = excluded.active_state,
  sub_state = excluded.sub_state,
  since = excluded.since,
  restarts = excluded.restarts,
  memory = excluded.memory,
  cpu_percent = excluded.cpu_percent,
  present = 1,
  updated_at = excluded.updated_at;

-- name: DeleteMissingNodeServices :exec
-- After a snapshot is stored: unstarred units it didn't list are gone.
-- Starred ones stay, so the dashboard can show them as not found.
DELETE FROM node_services WHERE node_id = ? AND present = 0 AND starred = 0;

-- name: ListNodeServices :many
SELECT * FROM node_services WHERE node_id = ? ORDER BY name;

-- name: SetNodeServiceStarred :execrows
UPDATE node_services SET starred = ? WHERE node_id = ? AND name = ?;
