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
  AND (NULLIF($2, '') IS NULL OR status   = NULLIF($2, ''))
  AND (NULLIF($3, '') IS NULL OR priority = NULLIF($3, ''))
ORDER BY
    CASE priority
        WHEN 'urgent' THEN 1
        WHEN 'high'   THEN 2
        WHEN 'medium' THEN 3
        WHEN 'low'    THEN 4
        ELSE               5
    END,
    created_at DESC
LIMIT  $4
OFFSET $5;

-- name: UpdateIssue :one
UPDATE issues
SET
    title       = CASE WHEN $2 = '' THEN title       ELSE $2 END,
    description = COALESCE($3, description),
    status      = CASE WHEN $4 = '' THEN status      ELSE $4 END,
    priority    = CASE WHEN $5 = '' THEN priority    ELSE $5 END,
    assignee_id = COALESCE($6, assignee_id),
    estimate    = COALESCE($7, estimate),
    due_date    = COALESCE($8, due_date),
    updated_at  = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteIssue :exec
DELETE FROM issues WHERE id = $1;

-- name: CountIssuesByProject :one
SELECT COUNT(*) FROM issues
WHERE project_id = $1
  AND (NULLIF($2, '') IS NULL OR status   = NULLIF($2, ''))
  AND (NULLIF($3, '') IS NULL OR priority = NULLIF($3, ''));
