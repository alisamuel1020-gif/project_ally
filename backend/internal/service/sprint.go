package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

var (
	ErrSprintNotFound      = errors.New("sprint not found")
	ErrActiveSprintExists  = errors.New("project already has an active sprint")
)

type SprintService struct {
	queries *db.Queries
}

func NewSprintService(queries *db.Queries) *SprintService {
	return &SprintService{queries: queries}
}

func (s *SprintService) Create(ctx context.Context, projectID string, req model.CreateSprintRequest) (*model.SprintResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	params := db.CreateSprintParams{
		ProjectID: projectUUID,
		Name:      req.Name,
		Goal:      sql.NullString{String: req.Goal, Valid: req.Goal != ""},
		Status:    "planned",
	}

	if req.StartDate != nil {
		if t, err := time.Parse("2006-01-02", *req.StartDate); err == nil {
			params.StartDate = sql.NullTime{Time: t, Valid: true}
		}
	}
	if req.EndDate != nil {
		if t, err := time.Parse("2006-01-02", *req.EndDate); err == nil {
			params.EndDate = sql.NullTime{Time: t, Valid: true}
		}
	}

	sprint, err := s.queries.CreateSprint(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating sprint: %w", err)
	}

	return toSprintResponse(sprint), nil
}

func (s *SprintService) GetByID(ctx context.Context, sprintID string) (*model.SprintResponse, error) {
	sprintUUID, err := uuid.Parse(sprintID)
	if err != nil {
		return nil, ErrSprintNotFound
	}

	sprint, err := s.queries.GetSprintByID(ctx, sprintUUID)
	if err != nil {
		return nil, ErrSprintNotFound
	}

	return toSprintResponse(sprint), nil
}

func (s *SprintService) ListByProject(ctx context.Context, projectID string) ([]model.SprintResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	sprints, err := s.queries.ListSprintsByProject(ctx, projectUUID)
	if err != nil {
		return nil, fmt.Errorf("listing sprints: %w", err)
	}

	result := make([]model.SprintResponse, len(sprints))
	for i, sp := range sprints {
		result[i] = *toSprintResponse(sp)
	}
	return result, nil
}

func (s *SprintService) Update(ctx context.Context, sprintID string, req model.UpdateSprintRequest) (*model.SprintResponse, error) {
	sprintUUID, err := uuid.Parse(sprintID)
	if err != nil {
		return nil, ErrSprintNotFound
	}

	_, err = s.queries.GetSprintByID(ctx, sprintUUID)
	if err != nil {
		return nil, ErrSprintNotFound
	}

	// Check: only one active sprint per project
	if req.Status != nil && *req.Status == "active" {
		sprint, _ := s.queries.GetSprintByID(ctx, sprintUUID)
		_, err := s.queries.GetActiveSprintByProject(ctx, sprint.ProjectID)
		if err == nil {
			return nil, ErrActiveSprintExists
		}
	}

	name   := ""
	status := ""
	if req.Name   != nil { name   = *req.Name }
	if req.Status != nil { status = *req.Status }

	params := db.UpdateSprintParams{
		ID:      sprintUUID,
		Column2: name,
		Column6: status,
	}

	if req.Goal != nil {
		params.Goal = sql.NullString{String: *req.Goal, Valid: true}
	}
	if req.StartDate != nil {
		if t, err := time.Parse("2006-01-02", *req.StartDate); err == nil {
			params.StartDate = sql.NullTime{Time: t, Valid: true}
		}
	}
	if req.EndDate != nil {
		if t, err := time.Parse("2006-01-02", *req.EndDate); err == nil {
			params.EndDate = sql.NullTime{Time: t, Valid: true}
		}
	}

	sprint, err := s.queries.UpdateSprint(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating sprint: %w", err)
	}

	return toSprintResponse(sprint), nil
}

func (s *SprintService) AddIssue(ctx context.Context, sprintID, issueID string) error {
	sprintUUID, err := uuid.Parse(sprintID)
	if err != nil {
		return ErrSprintNotFound
	}

	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}

	// Verify both exist
	if _, err := s.queries.GetSprintByID(ctx, sprintUUID); err != nil {
		return ErrSprintNotFound
	}
	if _, err := s.queries.GetIssueByID(ctx, issueUUID); err != nil {
		return ErrIssueNotFound
	}

	return s.queries.AddIssueToSprint(ctx, db.AddIssueToSprintParams{
		SprintID: uuid.NullUUID{UUID: sprintUUID, Valid: true},
		ID:       issueUUID,
	})
}

func (s *SprintService) RemoveIssue(ctx context.Context, sprintID, issueID string) error {
	sprintUUID, err := uuid.Parse(sprintID)
	if err != nil {
		return ErrSprintNotFound
	}

	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}

	return s.queries.RemoveIssueFromSprint(ctx, db.RemoveIssueFromSprintParams{
		ID:       issueUUID,
		SprintID: uuid.NullUUID{UUID: sprintUUID, Valid: true},
	})
}

func toSprintResponse(sp db.Sprint) *model.SprintResponse {
	resp := &model.SprintResponse{
		ID:        sp.ID.String(),
		ProjectID: sp.ProjectID.String(),
		Name:      sp.Name,
		Status:    sp.Status,
		CreatedAt: sp.CreatedAt,
		UpdatedAt: sp.UpdatedAt,
	}
	if sp.Goal.Valid {
		resp.Goal = &sp.Goal.String
	}
	if sp.StartDate.Valid {
		resp.StartDate = &sp.StartDate.Time
	}
	if sp.EndDate.Valid {
		resp.EndDate = &sp.EndDate.Time
	}
	return resp
}
