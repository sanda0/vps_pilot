-- name: InsertMcpCall :exec
INSERT INTO mcp_calls (user_id, username, token_name, tool, arguments, result, error, duration_ms)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteMcpCallsBefore :execrows
DELETE FROM mcp_calls WHERE created_at < ?;
