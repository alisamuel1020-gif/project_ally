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

var (
	ErrCannotLeaveWorkspace  = errors.New("workspace owner cannot leave the workspace")
	ErrCannotChangeOwnerRole = errors.New("cannot change the workspace owner's role")
)

// Leave removes the requester from a workspace.
// The workspace owner cannot leave until ownership is transferred.
func (s *WorkspaceService) Leave(ctx context.Context, workspaceID, requesterID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return ErrWorkspaceNotFound
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWorkspaceNotFound
	}
	if err != nil {
		return fmt.Errorf("checking workspace before leaving: %w", err)
	}

	if workspace.OwnerID.Valid && workspace.OwnerID.UUID == requesterUUID {
		return ErrCannotLeaveWorkspace
	}

	rowsAffected, err := s.queries.RemoveWorkspaceMember(ctx, db.RemoveWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      requesterUUID,
	})
	if err != nil {
		return fmt.Errorf("leaving workspace: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotMember
	}

	return nil
}

// UpdateMemberRole changes a workspace member's role.
// Only the workspace owner can grant or revoke admin privileges.
func (s *WorkspaceService) UpdateMemberRole(
	ctx context.Context,
	workspaceID, requesterID, targetUserID string,
	req model.UpdateMemberRoleRequest,
) (*model.MemberResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	if !isValidWorkspaceRole(req.Role) {
		return nil, ErrInvalidMemberRole
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return nil, ErrForbidden
	}

	targetUUID, err := uuid.Parse(targetUserID)
	if err != nil {
		return nil, ErrNotMember
	}

	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("checking workspace before updating member role: %w", err)
	}

	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return nil, err
	}

	// The workspace owner's membership role cannot be changed.
	if workspace.OwnerID.Valid && workspace.OwnerID.UUID == targetUUID {
		return nil, ErrCannotChangeOwnerRole
	}

	targetMember, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotMember
	}
	if err != nil {
		return nil, fmt.Errorf("checking target member: %w", err)
	}

	// Only the actual workspace owner can grant or revoke admin privileges.
	if targetMember.Role == "admin" || req.Role == "admin" {
		if !workspace.OwnerID.Valid || workspace.OwnerID.UUID != requesterUUID {
			return nil, ErrForbidden
		}
	}

	updatedMember, err := s.queries.UpdateMemberRole(ctx, db.UpdateMemberRoleParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
		Role:        req.Role,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotMember
	}
	if err != nil {
		return nil, fmt.Errorf("updating workspace member role: %w", err)
	}

	user, err := s.queries.GetUserByID(ctx, targetUUID)
	if err != nil {
		return nil, fmt.Errorf("getting updated member user: %w", err)
	}

	return &model.MemberResponse{
		ID:          updatedMember.ID.String(),
		WorkspaceID: updatedMember.WorkspaceID.String(),
		UserID:      updatedMember.UserID.String(),
		Name:        user.Name,
		Email:       user.Email,
		Role:        updatedMember.Role,
		JoinedAt:    updatedMember.JoinedAt,
	}, nil
}
