package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
)

type ProjectService struct {
	queries *db.Queries
}

func NewProjectService(queries *db.Queries) *ProjectService {
	return &ProjectService{queries: queries}
}

func (s *ProjectService) Create(ctx context.Context, workspaceID, createdBy string, req model.CreateProjectRequest) (*model.ProjectResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	creatorUUID, _ := uuid.Parse(createdBy)

	project, err := s.queries.CreateProject(ctx, db.CreateProjectParams{
		WorkspaceID: wsUUID,
		Name:        req.Name,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		CreatedBy:   uuid.NullUUID{UUID: creatorUUID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	return toProjectResponse(project), nil
}

func (s *ProjectService) ListByWorkspace(ctx context.Context, workspaceID string) ([]model.ProjectResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	projects, err := s.queries.ListProjectsByWorkspace(ctx, db.ListProjectsByWorkspaceParams{
		WorkspaceID: wsUUID,
		Status:      "",
	})
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}

	result := make([]model.ProjectResponse, len(projects))
	for i, p := range projects {
		result[i] = *toProjectResponse(p)
	}
	return result, nil
}

func toProjectResponse(p db.Project) *model.ProjectResponse {
	resp := &model.ProjectResponse{
		ID:          p.ID.String(),
		WorkspaceID: p.WorkspaceID.String(),
		Name:        p.Name,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	if p.Description.Valid {
		resp.Description = &p.Description.String
	}
	return resp
}

// Delete removes a project. Only workspace admins can delete projects.
func (s *ProjectService) Delete(ctx context.Context, projectID, requesterID string) error {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return ErrProjectNotFound
	}

	project, err := s.queries.GetProjectByID(ctx, projectUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("getting project: %w", err)
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: project.WorkspaceID,
		UserID:      requesterUUID,
	})
	if err != nil {
		return ErrForbidden
	}

	if member.Role != "admin" {
		return ErrForbidden
	}

	if err := s.queries.DeleteProject(ctx, projectUUID); err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}

	return nil
}
