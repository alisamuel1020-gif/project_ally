-- name: CreateProject :one
INSERT INTO projects (workspace_id, name, description, created_by)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetProjectByID :one
SELECT * FROM projects
WHERE id = $1;

-- name: ListProjectsByWorkspace :many
SELECT * FROM projects
WHERE workspace_id = $1
  AND (
      sqlc.arg(status)::text = ''
      OR status = sqlc.arg(status)::text
  )
ORDER BY created_at DESC;

-- name: UpdateProject :one
UPDATE projects
SET
    name        = COALESCE($2, name),
    description = COALESCE($3, description),
    status      = COALESCE($4, status),
    updated_at  = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id = $1;
