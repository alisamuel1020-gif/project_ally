-- name: CreateActivityLog :one
INSERT INTO activity_logs (entity_type, entity_id, actor_id, action, metadata)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListActivityByEntity :many
SELECT * FROM activity_logs
WHERE entity_type = $1
  AND entity_id   = $2
ORDER BY created_at DESC
LIMIT  $3
OFFSET $4;

-- name: ListActivityByActor :many
SELECT * FROM activity_logs
WHERE actor_id = $1
ORDER BY created_at DESC
LIMIT  $2
OFFSET $3;
