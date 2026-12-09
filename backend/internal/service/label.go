package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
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

func (s *LabelService) authorizeWorkspace(
	ctx context.Context,
	workspaceID uuid.UUID,
	requesterID string,
	requireMember bool,
) error {
	userUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	_, err = s.queries.GetWorkspaceByID(ctx, workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWorkspaceNotFound
	}
	if err != nil {
		return fmt.Errorf("getting workspace: %w", err)
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking workspace membership: %w", err)
	}

	if requireMember {
		roleLevel := map[string]int{
			"viewer": 1,
			"member": 2,
			"admin":  3,
		}
		if roleLevel[member.Role] < roleLevel["member"] {
			return ErrForbidden
		}
	}

	return nil
}

func (s *LabelService) authorizeIssue(
	ctx context.Context,
	issueID string,
	requesterID string,
	requireMember bool,
) (uuid.UUID, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return uuid.Nil, ErrIssueNotFound
	}

	issue, err := s.queries.GetIssueByID(ctx, issueUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrIssueNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("getting issue: %w", err)
	}

	project, err := s.queries.GetProjectByID(ctx, issue.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrProjectNotFound
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("getting issue project: %w", err)
	}

	if err := s.authorizeWorkspace(ctx, project.WorkspaceID, requesterID, requireMember); err != nil {
		return uuid.Nil, err
	}

	return project.WorkspaceID, nil
}

func (s *LabelService) Create(
	ctx context.Context,
	workspaceID string,
	requesterID string,
	req model.CreateLabelRequest,
) (*model.LabelResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	if err := s.authorizeWorkspace(ctx, wsUUID, requesterID, true); err != nil {
		return nil, err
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
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrLabelNameTaken
		}
		return nil, fmt.Errorf("creating label: %w", err)
	}

	return toLabelResponse(label), nil
}

func (s *LabelService) ListByWorkspace(
	ctx context.Context,
	workspaceID string,
	requesterID string,
) ([]model.LabelResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	if err := s.authorizeWorkspace(ctx, wsUUID, requesterID, false); err != nil {
		return nil, err
	}

	labels, err := s.queries.ListLabelsByWorkspace(ctx, wsUUID)
	if err != nil {
		return nil, fmt.Errorf("listing labels: %w", err)
	}

	result := make([]model.LabelResponse, len(labels))
	for i, label := range labels {
		result[i] = *toLabelResponse(label)
	}

	return result, nil
}

func (s *LabelService) AddToIssue(
	ctx context.Context,
	issueID string,
	labelID string,
	requesterID string,
) error {
	workspaceID, err := s.authorizeIssue(ctx, issueID, requesterID, true)
	if err != nil {
		return err
	}

	labelUUID, err := uuid.Parse(labelID)
	if err != nil {
		return ErrLabelNotFound
	}

	label, err := s.queries.GetLabelByID(ctx, labelUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrLabelNotFound
	}
	if err != nil {
		return fmt.Errorf("getting label: %w", err)
	}

	if label.WorkspaceID != workspaceID {
		return ErrLabelNotFound
	}

	issueUUID, _ := uuid.Parse(issueID)
	if err := s.queries.AddLabelToIssue(ctx, db.AddLabelToIssueParams{
		IssueID: issueUUID,
		LabelID: labelUUID,
	}); err != nil {
		return fmt.Errorf("adding label to issue: %w", err)
	}

	return nil
}

func (s *LabelService) RemoveFromIssue(
	ctx context.Context,
	issueID string,
	labelID string,
	requesterID string,
) error {
	workspaceID, err := s.authorizeIssue(ctx, issueID, requesterID, true)
	if err != nil {
		return err
	}

	labelUUID, err := uuid.Parse(labelID)
	if err != nil {
		return ErrLabelNotFound
	}

	label, err := s.queries.GetLabelByID(ctx, labelUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrLabelNotFound
	}
	if err != nil {
		return fmt.Errorf("getting label: %w", err)
	}

	if label.WorkspaceID != workspaceID {
		return ErrLabelNotFound
	}

	issueUUID, _ := uuid.Parse(issueID)
	if err := s.queries.RemoveLabelFromIssue(ctx, db.RemoveLabelFromIssueParams{
		IssueID: issueUUID,
		LabelID: labelUUID,
	}); err != nil {
		return fmt.Errorf("removing label from issue: %w", err)
	}

	return nil
}

func (s *LabelService) ListForIssue(
	ctx context.Context,
	issueID string,
	requesterID string,
) ([]model.LabelResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	if _, err := s.authorizeIssue(ctx, issueID, requesterID, false); err != nil {
		return nil, err
	}

	labels, err := s.queries.ListIssueLabels(ctx, issueUUID)
	if err != nil {
		return nil, fmt.Errorf("listing issue labels: %w", err)
	}

	result := make([]model.LabelResponse, len(labels))
	for i, label := range labels {
		result[i] = *toLabelResponse(label)
	}

	return result, nil
}

func toLabelResponse(label db.Label) *model.LabelResponse {
	return &model.LabelResponse{
		ID:          label.ID.String(),
		WorkspaceID: label.WorkspaceID.String(),
		Name:        label.Name,
		Color:       label.Color,
	}
}
