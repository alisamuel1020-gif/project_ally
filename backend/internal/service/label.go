package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

var (
	ErrLabelNotFound  = errors.New("label not found")
	ErrLabelNameTaken = errors.New("label name already exists in this workspace")
)

type LabelService struct {
	queries *db.Queries
}

func NewLabelService(queries *db.Queries) *LabelService {
	return &LabelService{queries: queries}
}

func (s *LabelService) Create(ctx context.Context, workspaceID string, req model.CreateLabelRequest) (*model.LabelResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	color := "#6366f1"
	if req.Color != "" {
		color = req.Color
	}

	label, err := s.queries.CreateLabel(ctx, db.CreateLabelParams{
		WorkspaceID: wsUUID,
		Name:        req.Name,
		Color:       color,
	})
	if err != nil {
		// Use proper pgconn error type assertion — no string matching
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrLabelNameTaken
		}
		return nil, fmt.Errorf("creating label: %w", err)
	}

	return toLabelResponse(label), nil
}

func (s *LabelService) ListByWorkspace(ctx context.Context, workspaceID string) ([]model.LabelResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	labels, err := s.queries.ListLabelsByWorkspace(ctx, wsUUID)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}

	result := make([]model.LabelResponse, len(labels))
	for i, l := range labels {
		result[i] = *toLabelResponse(l)
	}
	return result, nil
}

func (s *LabelService) AddToIssue(ctx context.Context, issueID, labelID string) error {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}
	labelUUID, err := uuid.Parse(labelID)
	if err != nil {
		return ErrLabelNotFound
	}
	return s.queries.AddLabelToIssue(ctx, db.AddLabelToIssueParams{
		IssueID: issueUUID,
		LabelID: labelUUID,
	})
}

func (s *LabelService) RemoveFromIssue(ctx context.Context, issueID, labelID string) error {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}
	labelUUID, err := uuid.Parse(labelID)
	if err != nil {
		return ErrLabelNotFound
	}
	return s.queries.RemoveLabelFromIssue(ctx, db.RemoveLabelFromIssueParams{
		IssueID: issueUUID,
		LabelID: labelUUID,
	})
}

func (s *LabelService) ListForIssue(ctx context.Context, issueID string) ([]model.LabelResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}
	labels, err := s.queries.ListIssueLabels(ctx, issueUUID)
	if err != nil {
		return nil, fmt.Errorf("listing issue labels: %w", err)
	}
	result := make([]model.LabelResponse, len(labels))
	for i, l := range labels {
		result[i] = *toLabelResponse(l)
	}
	return result, nil
}

func toLabelResponse(l db.Label) *model.LabelResponse {
	return &model.LabelResponse{
		ID:          l.ID.String(),
		WorkspaceID: l.WorkspaceID.String(),
		Name:        l.Name,
		Color:       l.Color,
	}
}
