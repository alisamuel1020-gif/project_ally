-- name: CreateLabel :one
INSERT INTO labels (workspace_id, name, color)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLabelByID :one
SELECT * FROM labels WHERE id = $1;

-- name: ListLabelsByWorkspace :many
SELECT * FROM labels
WHERE workspace_id = $1
ORDER BY name ASC;

-- name: UpdateLabel :one
UPDATE labels
SET
    name  = CASE WHEN $2 = '' THEN name  ELSE $2 END,
    color = CASE WHEN $3 = '' THEN color ELSE $3 END
WHERE id = $1
RETURNING *;

-- name: DeleteLabel :exec
DELETE FROM labels WHERE id = $1;

-- name: AddLabelToIssue :exec
INSERT INTO issue_labels (issue_id, label_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveLabelFromIssue :exec
DELETE FROM issue_labels
WHERE issue_id = $1 AND label_id = $2;

-- name: ListIssueLabels :many
SELECT l.* FROM labels l
JOIN issue_labels il ON il.label_id = l.id
WHERE il.issue_id = $1
ORDER BY l.name ASC;
