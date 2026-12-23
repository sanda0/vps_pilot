-- name: CreateApiToken :one
INSERT INTO api_tokens (user_id, name, token_hash, role, expires_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListApiTokensByUser :many
SELECT * FROM api_tokens WHERE user_id = ? ORDER BY id;

-- name: GetValidApiToken :one
-- An unexpired token and its user as they are now. No row = unknown,
-- revoked or expired.
SELECT t.id, t.name, t.role, t.last_used_at, t.user_id, u.username, u.role AS user_role
FROM api_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = ?
  AND (t.expires_at IS NULL OR t.expires_at > CAST(strftime('%s', 'now') AS INTEGER));

-- name: TouchApiToken :exec
UPDATE api_tokens SET last_used_at = strftime('%s', 'now') WHERE id = ?;

-- name: DeleteApiToken :execrows
DELETE FROM api_tokens WHERE id = ? AND user_id = ?;

-- name: DeleteApiTokensByUser :execrows
DELETE FROM api_tokens WHERE user_id = ?;
