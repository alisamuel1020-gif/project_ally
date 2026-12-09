-- name: CreateSprint :one
INSERT INTO sprints (project_id, name, goal, start_date, end_date, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetSprintByID :one
SELECT * FROM sprints WHERE id = $1;

-- name: ListSprintsByProject :many
SELECT * FROM sprints
WHERE project_id = $1
ORDER BY created_at DESC;

-- name: UpdateSprint :one
UPDATE sprints
SET
    name       = CASE WHEN $2 = '' THEN name   ELSE $2 END,
    goal       = COALESCE($3, goal),
    start_date = COALESCE($4, start_date),
    end_date   = COALESCE($5, end_date),
    status     = CASE WHEN $6 = '' THEN status ELSE $6 END,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: AddIssueToSprint :exec
UPDATE issues SET sprint_id = $1, updated_at = NOW()
WHERE id = $2;

-- name: RemoveIssueFromSprint :execrows
UPDATE issues SET sprint_id = NULL, updated_at = NOW()
WHERE id = $1 AND sprint_id = $2;

-- name: GetActiveSprintByProject :one
SELECT * FROM sprints
WHERE project_id = $1 AND status = 'active'
LIMIT 1;
