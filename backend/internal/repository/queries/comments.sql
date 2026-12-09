-- name: CreateComment :one
INSERT INTO comments (issue_id, author_id, body)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListCommentsByIssue :many
SELECT * FROM comments
WHERE issue_id = $1
ORDER BY created_at ASC;

-- name: UpdateComment :one
UPDATE comments
SET body = $2, updated_at = NOW()
WHERE id = $1 AND author_id = $3
RETURNING *;

-- name: DeleteComment :exec
DELETE FROM comments
WHERE id = $1 AND author_id = $2;

-- name: GetCommentByID :one
SELECT * FROM comments
WHERE id = $1;
