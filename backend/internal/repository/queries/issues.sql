-- name: CreateIssue :one
INSERT INTO issues (
    project_id, title, description, status,
    priority, assignee_id, reporter_id, estimate, due_date
) VALUES (
    $1, $2, $3, $4,
    $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetIssueByID :one
SELECT * FROM issues WHERE id = $1;

-- name: ListIssuesByProject :many
SELECT * FROM issues
WHERE project_id = $1
  AND (NULLIF($2, '') IS NULL OR status = NULLIF($2, ''))
  AND (NULLIF($3, '') IS NULL OR priority = NULLIF($3, ''))
  AND (sqlc.narg(assignee_id)::uuid IS NULL OR assignee_id = sqlc.narg(assignee_id)::uuid)
ORDER BY
    CASE priority
        WHEN 'urgent' THEN 1
        WHEN 'high'   THEN 2
        WHEN 'medium' THEN 3
        WHEN 'low'    THEN 4
        ELSE               5
    END,
    created_at DESC
LIMIT $4
OFFSET $5;

-- name: UpdateIssue :one
UPDATE issues
SET
    title = CASE
        WHEN sqlc.arg(title)::text = '' THEN title
        ELSE sqlc.arg(title)::text
    END,
    description = COALESCE(sqlc.narg(description)::text, description),
    status = CASE
        WHEN sqlc.arg(status)::text = '' THEN status
        ELSE sqlc.arg(status)::text
    END,
    priority = CASE
        WHEN sqlc.arg(priority)::text = '' THEN priority
        ELSE sqlc.arg(priority)::text
    END,
    assignee_id = CASE
        WHEN sqlc.arg(assignee_id_set)::boolean
        THEN sqlc.narg(assignee_id)::uuid
        ELSE assignee_id
    END,
    estimate = COALESCE(sqlc.narg(estimate)::integer, estimate),
    due_date = CASE
        WHEN sqlc.arg(due_date_set)::boolean
        THEN sqlc.narg(due_date)::date
        ELSE due_date
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
RETURNING *;

-- name: DeleteIssue :exec
DELETE FROM issues WHERE id = $1;

-- name: CountIssuesByProject :one
SELECT COUNT(*) FROM issues
WHERE project_id = $1
  AND (NULLIF($2, '') IS NULL OR status = NULLIF($2, ''))
  AND (NULLIF($3, '') IS NULL OR priority = NULLIF($3, ''))
  AND (sqlc.narg(assignee_id)::uuid IS NULL OR assignee_id = sqlc.narg(assignee_id)::uuid);
