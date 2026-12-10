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

