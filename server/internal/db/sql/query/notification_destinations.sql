-- name: ListNotificationDestinations :many
SELECT * FROM notification_destinations ORDER BY kind, id;

-- name: ListEnabledNotificationDestinations :many
SELECT * FROM notification_destinations WHERE enabled = 1 ORDER BY kind, id;

-- name: GetNotificationDestination :one
SELECT * FROM notification_destinations WHERE id = ?;

-- name: CreateNotificationDestination :one
INSERT INTO notification_destinations (kind, target, enabled)
VALUES (?, ?, ?)
RETURNING *;

-- name: UpdateNotificationDestination :one
UPDATE notification_destinations SET target = ?, enabled = ?
WHERE id = ?
RETURNING *;

-- name: DeleteNotificationDestination :execrows
DELETE FROM notification_destinations WHERE id = ?;
