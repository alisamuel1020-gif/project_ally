package model

import "time"

type CreateCommentRequest struct {
	Body string `json:"body" validate:"required,min=1"`
}

type UpdateCommentRequest struct {
	Body string `json:"body" validate:"required,min=1"`
}

type CommentResponse struct {
	ID        string    `json:"id"`
	IssueID   string    `json:"issue_id"`
	AuthorID  *string   `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
