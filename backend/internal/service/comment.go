package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

var ErrCommentNotFound  = errors.New("comment not found")
var ErrNotCommentAuthor = errors.New("not the comment author")

type CommentService struct {
	queries *db.Queries
}

func NewCommentService(queries *db.Queries) *CommentService {
	return &CommentService{queries: queries}
}

func (s *CommentService) Create(ctx context.Context, issueID, authorID, body string) (*model.CommentResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, ErrForbidden
	}

	comment, err := s.queries.CreateComment(ctx, db.CreateCommentParams{
		IssueID:  issueUUID,
		AuthorID: uuid.NullUUID{UUID: authorUUID, Valid: true},
		Body:     body,
	})
	if err != nil {
		return nil, fmt.Errorf("creating comment: %w", err)
	}

	return toCommentResponse(comment), nil
}

func (s *CommentService) ListByIssue(ctx context.Context, issueID string) ([]model.CommentResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	comments, err := s.queries.ListCommentsByIssue(ctx, issueUUID)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}

	result := make([]model.CommentResponse, len(comments))
	for i, c := range comments {
		result[i] = *toCommentResponse(c)
	}
	return result, nil
}

func (s *CommentService) Update(ctx context.Context, commentID, authorID, body string) (*model.CommentResponse, error) {
	commentUUID, err := uuid.Parse(commentID)
	if err != nil {
		return nil, ErrCommentNotFound
	}

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, ErrForbidden
	}

	comment, err := s.queries.UpdateComment(ctx, db.UpdateCommentParams{
		ID:       commentUUID,
		Body:     body,
		AuthorID: uuid.NullUUID{UUID: authorUUID, Valid: true},
	})
	if err != nil {
		// If no rows updated, either comment doesn't exist or wrong author
		return nil, ErrNotCommentAuthor
	}

	return toCommentResponse(comment), nil
}

func (s *CommentService) Delete(ctx context.Context, commentID, authorID string) error {
	commentUUID, err := uuid.Parse(commentID)
	if err != nil {
		return ErrCommentNotFound
	}

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return ErrForbidden
	}

	return s.queries.DeleteComment(ctx, db.DeleteCommentParams{
		ID:       commentUUID,
		AuthorID: uuid.NullUUID{UUID: authorUUID, Valid: true},
	})
}

func toCommentResponse(c db.Comment) *model.CommentResponse {
	resp := &model.CommentResponse{
		ID:        c.ID.String(),
		IssueID:   c.IssueID.String(),
		Body:      c.Body,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	if c.AuthorID.Valid {
		s := c.AuthorID.UUID.String()
		resp.AuthorID = &s
	}
	return resp
}
