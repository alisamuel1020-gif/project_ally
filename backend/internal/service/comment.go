package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
)

var (
	ErrCommentNotFound    = errors.New("comment not found")
	ErrNotCommentAuthor   = errors.New("not the comment author")
	ErrInvalidCommentBody = errors.New("comment body must not be empty")
)

type CommentService struct {
	queries *db.Queries
}

func NewCommentService(queries *db.Queries) *CommentService {
	return &CommentService{queries: queries}
}

// authorizeIssue verifies that the requester belongs to the workspace
// containing the issue. Mutations require at least the member role;
// reads only require workspace membership.
func (s *CommentService) authorizeIssue(
	ctx context.Context,
	issueID uuid.UUID,
	requesterID string,
	requireMember bool,
) error {
	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	issue, err := s.queries.GetIssueByID(ctx, issueID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrIssueNotFound
	}
	if err != nil {
		return fmt.Errorf("getting issue for comment authorization: %w", err)
	}

	project, err := s.queries.GetProjectByID(ctx, issue.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrProjectNotFound
	}
	if err != nil {
		return fmt.Errorf("getting project for comment authorization: %w", err)
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: project.WorkspaceID,
		UserID:      requesterUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking workspace membership for comment: %w", err)
	}

	if requireMember {
		roles := map[string]int{
			"viewer": 1,
			"member": 2,
			"admin":  3,
		}
		if roles[member.Role] < roles["member"] {
			return ErrForbidden
		}
	}

	return nil
}

func (s *CommentService) getComment(
	ctx context.Context,
	commentID string,
) (db.Comment, error) {
	commentUUID, err := uuid.Parse(commentID)
	if err != nil {
		return db.Comment{}, ErrCommentNotFound
	}

	comment, err := s.queries.GetCommentByID(ctx, commentUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Comment{}, ErrCommentNotFound
	}
	if err != nil {
		return db.Comment{}, fmt.Errorf("getting comment: %w", err)
	}

	return comment, nil
}

func (s *CommentService) Create(
	ctx context.Context,
	issueID, authorID, body string,
) (*model.CommentResponse, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, ErrInvalidCommentBody
	}

	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, ErrForbidden
	}

	if err := s.authorizeIssue(ctx, issueUUID, authorID, true); err != nil {
		return nil, err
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

func (s *CommentService) ListByIssue(
	ctx context.Context,
	issueID, requesterID string,
) ([]model.CommentResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	if err := s.authorizeIssue(ctx, issueUUID, requesterID, false); err != nil {
		return nil, err
	}

	comments, err := s.queries.ListCommentsByIssue(ctx, issueUUID)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}

	result := make([]model.CommentResponse, len(comments))
	for i, comment := range comments {
		result[i] = *toCommentResponse(comment)
	}

	return result, nil
}

func (s *CommentService) Update(
	ctx context.Context,
	commentID, authorID, body string,
) (*model.CommentResponse, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, ErrInvalidCommentBody
	}

	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, ErrForbidden
	}

	existing, err := s.getComment(ctx, commentID)
	if err != nil {
		return nil, err
	}

	if err := s.authorizeIssue(ctx, existing.IssueID, authorID, true); err != nil {
		return nil, err
	}

	if !existing.AuthorID.Valid || existing.AuthorID.UUID != authorUUID {
		return nil, ErrNotCommentAuthor
	}

	comment, err := s.queries.UpdateComment(ctx, db.UpdateCommentParams{
		ID:       existing.ID,
		Body:     body,
		AuthorID: uuid.NullUUID{UUID: authorUUID, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCommentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("updating comment: %w", err)
	}

	return toCommentResponse(comment), nil
}

func (s *CommentService) Delete(
	ctx context.Context,
	commentID, authorID string,
) error {
	authorUUID, err := uuid.Parse(authorID)
	if err != nil {
		return ErrForbidden
	}

	existing, err := s.getComment(ctx, commentID)
	if err != nil {
		return err
	}

	if err := s.authorizeIssue(ctx, existing.IssueID, authorID, true); err != nil {
		return err
	}

	if !existing.AuthorID.Valid || existing.AuthorID.UUID != authorUUID {
		return ErrNotCommentAuthor
	}

	err = s.queries.DeleteComment(ctx, db.DeleteCommentParams{
		ID:       existing.ID,
		AuthorID: uuid.NullUUID{UUID: authorUUID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("deleting comment: %w", err)
	}

	return nil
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
		authorID := c.AuthorID.UUID.String()
		resp.AuthorID = &authorID
	}

	return resp
}
