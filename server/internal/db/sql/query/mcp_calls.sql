-- name: InsertMcpCall :exec
INSERT INTO mcp_calls (user_id, username, token_name, tool, arguments, result, error, duration_ms)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteMcpCallsBefore :execrows
DELETE FROM mcp_calls WHERE created_at < ?;

-- name: ListMcpCalls :many
-- Newest first. Pages by id, so calls made meanwhile don't shift the pages.
-- An empty filter matches everything.
SELECT * FROM mcp_calls
WHERE id < sqlc.arg(before)
  AND (CAST(sqlc.arg(username) AS TEXT) = '' OR username = sqlc.arg(username))
  AND (CAST(sqlc.arg(tool) AS TEXT) = '' OR tool = sqlc.arg(tool))
  AND (CAST(sqlc.arg(result) AS TEXT) = '' OR result = sqlc.arg(result))
ORDER BY id DESC
LIMIT sqlc.arg(limit);
