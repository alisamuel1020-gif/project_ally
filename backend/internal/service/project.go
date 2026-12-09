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
	ErrInvalidProjectRequest = errors.New("invalid project update request")
	ErrInvalidProjectStatus  = errors.New("invalid project status")
)

type ProjectService struct {
	queries *db.Queries
}

func NewProjectService(queries *db.Queries) *ProjectService {
	return &ProjectService{queries: queries}
}

func (s *ProjectService) Create(
	ctx context.Context,
	workspaceID, requesterID string,
	req model.CreateProjectRequest,
) (*model.ProjectResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return nil, ErrForbidden
	}

	_, err = s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting workspace: %w", err)
	}

	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      requesterUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("checking workspace membership: %w", err)
	}

	project, err := s.queries.CreateProject(ctx, db.CreateProjectParams{
		WorkspaceID: wsUUID,
		Name:        req.Name,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		CreatedBy:   uuid.NullUUID{UUID: requesterUUID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	return toProjectResponse(project), nil
}

func (s *ProjectService) ListByWorkspace(
	ctx context.Context,
	workspaceID, requesterID string,
) ([]model.ProjectResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return nil, ErrForbidden
	}

	_, err = s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting workspace: %w", err)
	}

	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      requesterUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("checking workspace membership: %w", err)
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

// Update modifies project details or changes its active/archived status.
// Only workspace admins can update projects.
func (s *ProjectService) Update(
	ctx context.Context,
	projectID, requesterID string,
	req model.UpdateProjectRequest,
) (*model.ProjectResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	current, err := s.queries.GetProjectByID(ctx, projectUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting project: %w", err)
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return nil, ErrForbidden
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: current.WorkspaceID,
		UserID:      requesterUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("checking workspace membership: %w", err)
	}

	if member.Role != "admin" {
		return nil, ErrForbidden
	}

	if req.Name == nil && req.Description == nil && req.Status == nil {
		return nil, ErrInvalidProjectRequest
	}

	name := current.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if len(name) < 2 || len(name) > 100 {
			return nil, ErrInvalidProjectRequest
		}
	}

	status := current.Status
	if req.Status != nil {
		if *req.Status != "active" && *req.Status != "archived" {
			return nil, ErrInvalidProjectStatus
		}
		status = *req.Status
	}

	description := current.Description
	if req.Description != nil {
		description = sql.NullString{
			String: *req.Description,
			Valid:  true,
		}
	}

	updated, err := s.queries.UpdateProject(ctx, db.UpdateProjectParams{
		ID:          projectUUID,
		Name:        name,
		Description: description,
		Status:      status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating project: %w", err)
	}

	return toProjectResponse(updated), nil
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
