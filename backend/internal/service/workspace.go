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
	ErrWorkspaceNotFound     = errors.New("workspace not found")
	ErrSlugTaken             = errors.New("slug already in use")
	ErrAlreadyMember         = errors.New("user is already a member")
	ErrNotMember             = errors.New("user is not a member of this workspace")
	ErrForbidden             = errors.New("insufficient permissions")
	ErrCannotRemoveOwner     = errors.New("cannot remove the workspace owner")
	ErrCannotDeleteWorkspace = errors.New("only the workspace owner can delete the workspace")
	ErrInvalidMemberRole     = errors.New("invalid workspace member role")
)

// isValidWorkspaceRole checks whether a role is supported.
func isValidWorkspaceRole(role string) bool {
	switch role {
	case "admin", "member", "viewer":
		return true
	default:
		return false
	}
}

// WorkspaceService handles all workspace business logic.
type WorkspaceService struct {
	conn    *sql.DB
	queries *db.Queries
}

// NewWorkspaceService creates a new WorkspaceService.
func NewWorkspaceService(conn *sql.DB, queries *db.Queries) *WorkspaceService {
	return &WorkspaceService{
		conn:    conn,
		queries: queries,
	}
}

// Create creates a new workspace and adds the creator as admin.
func (s *WorkspaceService) Create(ctx context.Context, req model.CreateWorkspaceRequest, ownerID string) (*model.WorkspaceResponse, error) {
	ownerUUID, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, fmt.Errorf("invalid owner id: %w", err)
	}

	// Check whether the slug is already taken.
	_, err = s.queries.GetWorkspaceBySlug(ctx, req.Slug)
	if err == nil {
		return nil, ErrSlugTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("checking workspace slug: %w", err)
	}

	// Create the workspace and owner membership atomically.
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("starting workspace transaction: %w", err)
	}
	defer tx.Rollback()

	txQueries := s.queries.WithTx(tx)

	workspace, err := txQueries.CreateWorkspace(ctx, db.CreateWorkspaceParams{
		Name:    req.Name,
		Slug:    req.Slug,
		OwnerID: uuid.NullUUID{UUID: ownerUUID, Valid: true},
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrSlugTaken
		}
		return nil, fmt.Errorf("creating workspace: %w", err)
	}

	_, err = txQueries.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: workspace.ID,
		UserID:      ownerUUID,
		Role:        "admin",
	})
	if err != nil {
		return nil, fmt.Errorf("adding owner as member: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing workspace transaction: %w", err)
	}

	return toWorkspaceResponse(workspace), nil
}

// Rename updates a workspace name. Only admins can rename a workspace.
func (s *WorkspaceService) Rename(ctx context.Context, workspaceID, requesterID string, req model.UpdateWorkspaceRequest) (*model.WorkspaceResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	if _, err := s.queries.GetWorkspaceByID(ctx, wsUUID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, fmt.Errorf("checking workspace: %w", err)
	}

	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return nil, err
	}

	workspace, err := s.queries.UpdateWorkspace(ctx, db.UpdateWorkspaceParams{
		ID:   wsUUID,
		Name: req.Name,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, fmt.Errorf("updating workspace: %w", err)
	}

	return toWorkspaceResponse(workspace), nil
}

// Delete permanently deletes a workspace. Only the workspace owner can delete it.
func (s *WorkspaceService) Delete(ctx context.Context, workspaceID, requesterID string) error {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return ErrWorkspaceNotFound
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	// Confirm that the workspace exists.
	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkspaceNotFound
		}
		return fmt.Errorf("checking workspace before deletion: %w", err)
	}

	// Only the actual owner can permanently delete the workspace.
	if !workspace.OwnerID.Valid || workspace.OwnerID.UUID != requesterUUID {
		return ErrCannotDeleteWorkspace
	}

	// The SQL query also verifies ownership during deletion.
	rowsAffected, err := s.queries.DeleteWorkspace(ctx, db.DeleteWorkspaceParams{
		ID:      wsUUID,
		OwnerID: uuid.NullUUID{UUID: requesterUUID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("deleting workspace: %w", err)
	}

	if rowsAffected == 0 {
		return ErrWorkspaceNotFound
	}

	return nil
}

// GetByID returns a workspace by ID, checking the requester is a member.
func (s *WorkspaceService) GetByID(ctx context.Context, workspaceID, requesterID string) (*model.WorkspaceResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting workspace: %w", err)
	}

	// Verify requester is a member.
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

	_, err = s.queries.GetWorkspaceByID(ctx, wsUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("checking workspace before listing members: %w", err)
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

// InviteMember adds an existing user to a workspace.
// Admins can add members and viewers. Only the owner can grant admin.
func (s *WorkspaceService) InviteMember(ctx context.Context, workspaceID, requesterID string, req model.InviteMemberRequest) (*model.MemberResponse, error) {
	wsUUID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, ErrWorkspaceNotFound
	}

	// Only admins can add users.
	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return nil, err
	}

	if !isValidWorkspaceRole(req.Role) {
		return nil, ErrInvalidMemberRole
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return nil, ErrForbidden
	}

	// Only the actual workspace owner can grant admin privileges.
	if req.Role == "admin" {
		workspace, err := s.queries.GetWorkspaceByID(ctx, wsUUID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("checking workspace owner before adding admin: %w", err)
		}

		if !workspace.OwnerID.Valid || workspace.OwnerID.UUID != requesterUUID {
			return nil, ErrForbidden
		}
	}

	// Find the existing account by its registered email.
	user, err := s.queries.GetUserByEmail(ctx, req.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("looking up user by email: %w", err)
	}

	// Prevent duplicate workspace membership.
	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      user.ID,
	})
	if err == nil {
		return nil, ErrAlreadyMember
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("checking workspace membership: %w", err)
	}

	member, err := s.queries.AddWorkspaceMember(ctx, db.AddWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      user.ID,
		Role:        req.Role,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "workspace_members_workspace_id_user_id_key" {
			return nil, ErrAlreadyMember
		}
		return nil, fmt.Errorf("adding member: %w", err)
	}

	return &model.MemberResponse{
		ID:          member.ID.String(),
		WorkspaceID: member.WorkspaceID.String(),
		UserID:      member.UserID.String(),
		Name:        user.Name,
		Email:       user.Email,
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
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWorkspaceNotFound
	}
	if err != nil {
		return fmt.Errorf("checking workspace before removing member: %w", err)
	}

	targetUUID, err := uuid.Parse(targetUserID)
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}

	// Only admins can remove members.
	if err := s.requireRole(ctx, wsUUID, requesterID, "admin"); err != nil {
		return err
	}

	// Cannot remove the workspace owner.
	if workspace.OwnerID.Valid && workspace.OwnerID.UUID == targetUUID {
		return ErrCannotRemoveOwner
	}

	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	targetMember, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotMember
	}
	if err != nil {
		return fmt.Errorf("checking target member before removal: %w", err)
	}

	// Only the workspace owner can remove another admin.
	if targetMember.Role == "admin" &&
		(!workspace.OwnerID.Valid || workspace.OwnerID.UUID != requesterUUID) {
		return ErrForbidden
	}

	rowsAffected, err := s.queries.RemoveWorkspaceMember(ctx, db.RemoveWorkspaceMemberParams{
		WorkspaceID: wsUUID,
		UserID:      targetUUID,
	})
	if err != nil {
		return fmt.Errorf("removing workspace member: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotMember
	}

	return nil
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
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking workspace membership: %w", err)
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
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking workspace role: %w", err)
	}

	// Role hierarchy: admin > member > viewer.
	hierarchy := map[string]int{"viewer": 1, "member": 2, "admin": 3}
	if hierarchy[member.Role] < hierarchy[role] {
		return ErrForbidden
	}

	return nil
}

// toWorkspaceResponse maps db.Workspace to model.WorkspaceResponse.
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
