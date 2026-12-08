package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

var (
	ErrWorkspaceNotFound   = errors.New("workspace not found")
	ErrSlugTaken           = errors.New("slug already in use")
	ErrAlreadyMember       = errors.New("user is already a member")
	ErrNotMember           = errors.New("user is not a member of this workspace")
	ErrForbidden           = errors.New("insufficient permissions")
	ErrCannotRemoveOwner   = errors.New("cannot remove the workspace owner")
)

// WorkspaceService handles all workspace business logic.
type WorkspaceService struct {
	queries *db.Queries
}

// NewWorkspaceService creates a new WorkspaceService.
func NewWorkspaceService(queries *db.Queries) *WorkspaceService {
	return &WorkspaceService{queries: queries}
}

// Create creates a new workspace and adds the creator as admin.
func (s *WorkspaceService) Create(ctx context.Context, req model.CreateWorkspaceRequest, ownerID string) (*model.WorkspaceResponse, error) {
	// 1. Check slug is available
	_, err := s.queries.GetWorkspaceBySlug(ctx, req.Slug)
	if err == nil {
		return nil, ErrSlugTaken
	}

	// 2. Parse ownerID string → uuid.UUID
	ownerUUID, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, fmt.Errorf("invalid owner id: %w", err)
	}

	// 3. Create the workspace
	workspace, err := s.queries.CreateWorkspace(ctx, db.CreateWorkspaceParams{
		Name:    req.Name,
		Slug:    req.Slug,
		OwnerID: uuid.NullUUID{UUID: ownerUUID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating workspace: %w", err)
	}

	// 4. Add the creator as admin automatically
	_, err = s.queries.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: workspace.ID,
		UserID:      ownerUUID,
		Role:        "admin",
	})
	if err != nil {
		return nil, fmt.Errorf("adding owner as member: %w", err)
	}

	return toWorkspaceResponse(workspace), nil
}

// GetByID returns a workspace by ID, checking the requester is a member.
func (s *WorkspaceService) GetByID(ctx context.Context, workspaceID, requesterID string) (*model.WorkspaceResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	// Verify requester is a member
	if err := s.requireMember(ctx, wsUUID, requesterID); err != nil {
		return nil, err
	}

	return toWorkspaceResponse(workspace), nil
}

// ListMembers returns all members of a workspace.
func (s *WorkspaceService) ListMembers(ctx context.Context, workspaceID, requesterID string) ([]model.MemberResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	if err := s.requireMember(ctx, wsUUID, requesterID); err != nil {
		return nil, err
	}

	members, err := s.queries.ListWorkspaceMembers(ctx, wsUUID)
	if err != nil {
		return nil, fmt.Errorf("listing members: %w", err)
	}

	result := make([]model.MemberResponse, len(members))
	for i, m := range members {
		result[i] = model.MemberResponse{
			ID:          m.ID.String(),
			WorkspaceID: m.WorkspaceID.String(),
			UserID:      m.UserID.String(),
			Name:        m.Name,
			Email:       m.Email,
			Role:        m.Role,
			JoinedAt:    m.JoinedAt,
		}
	}
	return result, nil
}

// InviteMember adds a user to a workspace. Only admins can do this.
func (s *WorkspaceService) InviteMember(ctx context.Context, workspaceID, requesterID string, req model.InviteMemberRequest) (*model.MemberResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	// Only admins can invite
	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return nil, err
	}

	targetUUID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	// Check not already a member
	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
	})
	if err == nil {
		return nil, ErrAlreadyMember
	}

	member, err := s.queries.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
		Role:        req.Role,
	})
	if err != nil {
		return nil, fmt.Errorf("adding member: %w", err)
	}

	return &model.MemberResponse{
		ID:          member.ID.String(),
		WorkspaceID: member.WorkspaceID.String(),
		UserID:      member.UserID.String(),
		Role:        member.Role,
		JoinedAt:    member.JoinedAt,
	}, nil
}

// RemoveMember removes a user from a workspace. Only admins can do this.
func (s *WorkspaceService) RemoveMember(ctx context.Context, workspaceID, requesterID, targetUserID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return ErrWorkspaceNotFound
	}

	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if err != nil {
		return ErrWorkspaceNotFound
	}

	// Cannot remove the workspace owner
	targetUUID, err := uuid.Parse(targetUserID)
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}

	if workspace.OwnerID.Valid && workspace.OwnerID.UUID == targetUUID {
		return ErrCannotRemoveOwner
	}

	// Only admins can remove members
	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return err
	}

	return s.queries.RemoveWorkspaceMember(ctx, db.RemoveWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
	})
}

// ListUserWorkspaces returns all workspaces the user belongs to.
func (s *WorkspaceService) ListUserWorkspaces(ctx context.Context, userID string) ([]model.WorkspaceResponse, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	workspaces, err := s.queries.ListUserWorkspaces(ctx, userUUID)
	if err != nil {
		return nil, fmt.Errorf("listing workspaces: %w", err)
	}

	result := make([]model.WorkspaceResponse, len(workspaces))
	for i, w := range workspaces {
		result[i] = *toWorkspaceResponse(w)
	}
	return result, nil
}

// requireMember checks the requester is a member of the workspace.
func (s *WorkspaceService) requireMember(ctx context.Context, wsUUID uuid.UUID, requesterID string) error {
	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      requesterUUID,
	})
	if err != nil {
		return ErrForbidden
	}
	return nil
}

// requireRole checks the requester has at least the given role.
func (s *WorkspaceService) requireRole(ctx context.Context, wsUUID uuid.UUID, requesterID, role string) error {
	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      requesterUUID,
	})
	if err != nil {
		return ErrForbidden
	}

	// Role hierarchy: admin > member > viewer
	hierarchy := map[string]int{"viewer": 1, "member": 2, "admin": 3}
	if hierarchy[member.Role] < hierarchy[role] {
		return ErrForbidden
	}
	return nil
}

// toWorkspaceResponse maps db.Workspace → model.WorkspaceResponse
func toWorkspaceResponse(w db.Workspace) *model.WorkspaceResponse {
	resp := &model.WorkspaceResponse{
		ID:        w.ID.String(),
		Name:      w.Name,
		Slug:      w.Slug,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
	if w.OwnerID.Valid {
		s := w.OwnerID.UUID.String()
		resp.OwnerID = &s
	}
	return resp
}
