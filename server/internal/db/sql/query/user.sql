-- name: CreateUser :one
INSERT INTO users (username, email, password_hash, role)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: FindUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: FindUserById :one
SELECT * FROM users WHERE id = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY id;

-- Each guarded write below changes nothing (0 rows) when it would leave the
-- hub without an admin. The check sits inside the statement, so two admins
-- demoting each other at once can't both succeed.

-- name: UpdateUserRole :execrows
UPDATE users SET role = sqlc.arg(role), updated_at = strftime('%s', 'now')
WHERE users.id = sqlc.arg(id)
  AND (sqlc.arg(role) = 'admin' OR users.role != 'admin'
       OR (SELECT COUNT(*) FROM users AS admins WHERE admins.role = 'admin') > 1);

-- name: DeleteUser :execrows
DELETE FROM users
WHERE users.id = ?
  AND (users.role != 'admin' OR (SELECT COUNT(*) FROM users AS admins WHERE admins.role = 'admin') > 1);

-- name: UpdateUserPassword :execrows
UPDATE users
SET password_hash = ?, session_version = session_version + 1, updated_at = strftime('%s', 'now')
WHERE id = ?;
