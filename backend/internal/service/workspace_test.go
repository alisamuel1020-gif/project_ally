package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	repodb "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/internal/testutil"
)

func setupWorkspaceService(t *testing.T) (*service.WorkspaceService, *repodb.Queries) {
	t.Helper()

	conn := testutil.SetupTestDB(t)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})

	queries := repodb.New(conn)
	workspaceService := service.NewWorkspaceService(conn, queries)

	return workspaceService, queries
}

func createWorkspaceTestUserWithEmail(t *testing.T, queries *repodb.Queries, name string) (string, string) {
	t.Helper()

	email := testutil.UniqueEmail("workspace")
	user, err := queries.CreateUser(context.Background(), repodb.CreateUserParams{
		Name:         name,
		Email:        email,
		PasswordHash: "test-password-hash",
		AvatarUrl:    sql.NullString{},
	})
	require.NoError(t, err)

	return user.ID.String(), user.Email
}

func createWorkspaceTestUser(t *testing.T, queries *repodb.Queries, name string) string {
	id, _ := createWorkspaceTestUserWithEmail(t, queries, name)
	return id
}

func createTestWorkspace(t *testing.T, workspaceService *service.WorkspaceService, ownerID string) *model.WorkspaceResponse {
	t.Helper()

	workspace, err := workspaceService.Create(context.Background(), model.CreateWorkspaceRequest{
		Name: "Test Workspace",
		Slug: "workspace-" + uuid.NewString(),
	}, ownerID)

	require.NoError(t, err)
	return workspace
}

func TestWorkspaceCreate(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)
	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")

	t.Run("creates workspace and adds owner as admin", func(t *testing.T) {
		workspace := createTestWorkspace(t, workspaceService, ownerID)

		require.NotEmpty(t, workspace.ID)
		assert.Equal(t, "Test Workspace", workspace.Name)
		assert.Equal(t, ownerID, *workspace.OwnerID)

		workspaceUUID, err := uuid.Parse(workspace.ID)
		require.NoError(t, err)

		ownerUUID, err := uuid.Parse(ownerID)
		require.NoError(t, err)

		member, err := queries.GetWorkspaceMember(context.Background(), repodb.GetWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      ownerUUID,
		})
		require.NoError(t, err)
		assert.Equal(t, "admin", member.Role)
	})

	t.Run("rejects duplicate slug", func(t *testing.T) {
		slug := "duplicate-" + uuid.NewString()
		request := model.CreateWorkspaceRequest{
			Name: "First Workspace",
			Slug: slug,
		}

		_, err := workspaceService.Create(context.Background(), request, ownerID)
		require.NoError(t, err)

		_, err = workspaceService.Create(context.Background(), request, ownerID)
		assert.ErrorIs(t, err, service.ErrSlugTaken)
	})
}

func TestWorkspaceRename(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	memberID := createWorkspaceTestUser(t, queries, "Workspace Member")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	workspaceUUID, err := uuid.Parse(workspace.ID)
	require.NoError(t, err)

	memberUUID, err := uuid.Parse(memberID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      memberUUID,
		Role:        "member",
	})
	require.NoError(t, err)

	t.Run("allows admin to rename workspace", func(t *testing.T) {
		updated, err := workspaceService.Rename(
			context.Background(),
			workspace.ID,
			ownerID,
			model.UpdateWorkspaceRequest{Name: "Updated Workspace"},
		)

		require.NoError(t, err)
		assert.Equal(t, "Updated Workspace", updated.Name)
	})

	t.Run("rejects non-admin rename", func(t *testing.T) {
		_, err := workspaceService.Rename(
			context.Background(),
			workspace.ID,
			memberID,
			model.UpdateWorkspaceRequest{Name: "Unauthorized Rename"},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}

func TestWorkspaceRemoveMember(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	memberID := createWorkspaceTestUser(t, queries, "Workspace Member")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	workspaceUUID, err := uuid.Parse(workspace.ID)
	require.NoError(t, err)

	memberUUID, err := uuid.Parse(memberID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      memberUUID,
		Role:        "member",
	})
	require.NoError(t, err)

	t.Run("removes an existing member", func(t *testing.T) {
		err := workspaceService.RemoveMember(
			context.Background(),
			workspace.ID,
			ownerID,
			memberID,
		)

		require.NoError(t, err)

		_, err = queries.GetWorkspaceMember(context.Background(), repodb.GetWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      memberUUID,
		})
		assert.True(t, errors.Is(err, sql.ErrNoRows))
	})

	t.Run("returns not-member error for a missing membership", func(t *testing.T) {
		err := workspaceService.RemoveMember(
			context.Background(),
			workspace.ID,
			ownerID,
			memberID,
		)

		assert.ErrorIs(t, err, service.ErrNotMember)
	})

	t.Run("prevents removal of workspace owner", func(t *testing.T) {
		err := workspaceService.RemoveMember(
			context.Background(),
			workspace.ID,
			ownerID,
			ownerID,
		)

		assert.ErrorIs(t, err, service.ErrCannotRemoveOwner)
	})

	adminID := createWorkspaceTestUser(t, queries, "Workspace Admin")
	anotherAdminID := createWorkspaceTestUser(t, queries, "Another Workspace Admin")
	viewerID := createWorkspaceTestUser(t, queries, "Workspace Viewer")

	adminUUID, err := uuid.Parse(adminID)
	require.NoError(t, err)

	anotherAdminUUID, err := uuid.Parse(anotherAdminID)
	require.NoError(t, err)

	viewerUUID, err := uuid.Parse(viewerID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      adminUUID,
		Role:        "admin",
	})
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      anotherAdminUUID,
		Role:        "admin",
	})
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      viewerUUID,
		Role:        "viewer",
	})
	require.NoError(t, err)

	t.Run("prevents admin from removing another admin", func(t *testing.T) {
		err := workspaceService.RemoveMember(
			context.Background(),
			workspace.ID,
			adminID,
			anotherAdminID,
		)

		assert.ErrorIs(t, err, service.ErrForbidden)

		_, err = queries.GetWorkspaceMember(context.Background(), repodb.GetWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      anotherAdminUUID,
		})
		require.NoError(t, err)
	})

	t.Run("allows admin to remove a viewer", func(t *testing.T) {
		err := workspaceService.RemoveMember(
			context.Background(),
			workspace.ID,
			adminID,
			viewerID,
		)

		require.NoError(t, err)

		_, err = queries.GetWorkspaceMember(context.Background(), repodb.GetWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      viewerUUID,
		})
		assert.True(t, errors.Is(err, sql.ErrNoRows))
	})

}

func TestWorkspaceDelete(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	otherUserID := createWorkspaceTestUser(t, queries, "Another User")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	t.Run("prevents non-owner from deleting workspace", func(t *testing.T) {
		err := workspaceService.Delete(
			context.Background(),
			workspace.ID,
			otherUserID,
		)

		assert.ErrorIs(t, err, service.ErrCannotDeleteWorkspace)
	})

	t.Run("allows owner to delete workspace", func(t *testing.T) {
		err := workspaceService.Delete(
			context.Background(),
			workspace.ID,
			ownerID,
		)

		require.NoError(t, err)

		workspaceUUID, err := uuid.Parse(workspace.ID)
		require.NoError(t, err)

		_, err = queries.GetWorkspaceByID(context.Background(), workspaceUUID)
		assert.True(t, errors.Is(err, sql.ErrNoRows))
	})
}

func TestWorkspaceAccess(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	outsiderID := createWorkspaceTestUser(t, queries, "Workspace Outsider")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	t.Run("allows a member to access workspace", func(t *testing.T) {
		result, err := workspaceService.GetByID(
			context.Background(),
			workspace.ID,
			ownerID,
		)

		require.NoError(t, err)
		assert.Equal(t, workspace.ID, result.ID)
	})

	t.Run("denies access to a non-member", func(t *testing.T) {
		_, err := workspaceService.GetByID(
			context.Background(),
			workspace.ID,
			outsiderID,
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}

func TestWorkspaceLeave(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	memberID := createWorkspaceTestUser(t, queries, "Workspace Member")
	outsiderID := createWorkspaceTestUser(t, queries, "Workspace Outsider")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	workspaceUUID, err := uuid.Parse(workspace.ID)
	require.NoError(t, err)

	memberUUID, err := uuid.Parse(memberID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      memberUUID,
		Role:        "member",
	})
	require.NoError(t, err)

	t.Run("allows a member to leave", func(t *testing.T) {
		err := workspaceService.Leave(context.Background(), workspace.ID, memberID)
		require.NoError(t, err)

		_, err = queries.GetWorkspaceMember(context.Background(), repodb.GetWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      memberUUID,
		})
		assert.ErrorIs(t, err, sql.ErrNoRows)
	})

	t.Run("prevents the owner from leaving", func(t *testing.T) {
		err := workspaceService.Leave(context.Background(), workspace.ID, ownerID)
		assert.ErrorIs(t, err, service.ErrCannotLeaveWorkspace)
	})

	t.Run("rejects a user who is not a member", func(t *testing.T) {
		err := workspaceService.Leave(context.Background(), workspace.ID, outsiderID)
		assert.ErrorIs(t, err, service.ErrNotMember)
	})
}

func TestWorkspaceUpdateMemberRole(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Workspace Owner")
	adminID := createWorkspaceTestUser(t, queries, "Workspace Admin")
	memberID := createWorkspaceTestUser(t, queries, "Workspace Member")
	viewerTargetID := createWorkspaceTestUser(t, queries, "Viewer Target")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	workspaceUUID, err := uuid.Parse(workspace.ID)
	require.NoError(t, err)

	adminUUID, err := uuid.Parse(adminID)
	require.NoError(t, err)

	memberUUID, err := uuid.Parse(memberID)
	require.NoError(t, err)

	viewerTargetUUID, err := uuid.Parse(viewerTargetID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      adminUUID,
		Role:        "admin",
	})
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      memberUUID,
		Role:        "member",
	})
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      viewerTargetUUID,
		Role:        "member",
	})
	require.NoError(t, err)

	t.Run("allows owner to promote a member to admin", func(t *testing.T) {
		updated, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			ownerID,
			memberID,
			model.UpdateMemberRoleRequest{Role: "admin"},
		)

		require.NoError(t, err)
		assert.Equal(t, "admin", updated.Role)

		memberUser, err := queries.GetUserByID(context.Background(), memberUUID)
		require.NoError(t, err)
		assert.Equal(t, memberUser.Name, updated.Name)
		assert.Equal(t, memberUser.Email, updated.Email)
	})

	t.Run("prevents admin from promoting a member to admin", func(t *testing.T) {
		_, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			adminID,
			memberID,
			model.UpdateMemberRoleRequest{Role: "admin"},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("prevents admin from changing the owner's role", func(t *testing.T) {
		_, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			adminID,
			ownerID,
			model.UpdateMemberRoleRequest{Role: "member"},
		)

		assert.ErrorIs(t, err, service.ErrCannotChangeOwnerRole)
	})

	t.Run("allows admin to assign viewer role", func(t *testing.T) {
		updated, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			adminID,
			viewerTargetID,
			model.UpdateMemberRoleRequest{Role: "viewer"},
		)

		require.NoError(t, err)
		assert.Equal(t, "viewer", updated.Role)
	})

	t.Run("allows owner to demote an admin", func(t *testing.T) {
		updated, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			ownerID,
			adminID,
			model.UpdateMemberRoleRequest{Role: "member"},
		)

		require.NoError(t, err)
		assert.Equal(t, "member", updated.Role)
	})

	t.Run("returns not-member for an unknown workspace member", func(t *testing.T) {
		outsiderID := createWorkspaceTestUser(t, queries, "Workspace Outsider")

		_, err := workspaceService.UpdateMemberRole(
			context.Background(),
			workspace.ID,
			ownerID,
			outsiderID,
			model.UpdateMemberRoleRequest{Role: "viewer"},
		)

		assert.ErrorIs(t, err, service.ErrNotMember)
	})
}

func TestWorkspaceInviteMemberRolePermissions(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Invitation Workspace Owner")
	adminID := createWorkspaceTestUser(t, queries, "Invitation Workspace Admin")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	workspaceUUID, err := uuid.Parse(workspace.ID)
	require.NoError(t, err)

	adminUUID, err := uuid.Parse(adminID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      adminUUID,
		Role:        "admin",
	})
	require.NoError(t, err)

	t.Run("allows owner to add a user as admin by email", func(t *testing.T) {
		targetID, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "New Admin")

		member, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			ownerID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "admin",
			},
		)

		require.NoError(t, err)
		assert.Equal(t, "admin", member.Role)
		assert.Equal(t, targetID, member.UserID)
		assert.Equal(t, "New Admin", member.Name)
		assert.Equal(t, targetEmail, member.Email)
	})

	t.Run("prevents admin from adding another admin", func(t *testing.T) {
		_, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "Admin Invitation Target")

		_, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			adminID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "admin",
			},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("allows admin to add a regular member", func(t *testing.T) {
		_, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "New Regular Member")

		member, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			adminID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "member",
			},
		)

		require.NoError(t, err)
		assert.Equal(t, "member", member.Role)
	})

	t.Run("allows admin to add a viewer", func(t *testing.T) {
		_, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "New Viewer")

		member, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			adminID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "viewer",
			},
		)

		require.NoError(t, err)
		assert.Equal(t, "viewer", member.Role)
	})

	t.Run("rejects an unsupported member role", func(t *testing.T) {
		_, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "Invalid Role Target")

		_, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			ownerID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "superadmin",
			},
		)

		assert.ErrorIs(t, err, service.ErrInvalidMemberRole)
	})

	t.Run("rejects an email without an existing account", func(t *testing.T) {
		_, err := workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			ownerID,
			model.InviteMemberRequest{
				Email: "unknown-account@example.com",
				Role:  "member",
			},
		)

		assert.ErrorIs(t, err, service.ErrUserNotFound)
	})

	t.Run("rejects a user who is already a workspace member", func(t *testing.T) {
		targetID, targetEmail := createWorkspaceTestUserWithEmail(t, queries, "Existing Workspace Member")

		_, err := queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
			WorkspaceID: workspaceUUID,
			UserID:      uuid.MustParse(targetID),
			Role:        "member",
		})
		require.NoError(t, err)

		_, err = workspaceService.InviteMember(
			context.Background(),
			workspace.ID,
			ownerID,
			model.InviteMemberRequest{
				Email: targetEmail,
				Role:  "member",
			},
		)

		assert.ErrorIs(t, err, service.ErrAlreadyMember)
	})
}

func TestWorkspaceUpdateMemberRoleRejectsInvalidRole(t *testing.T) {
	workspaceService, queries := setupWorkspaceService(t)

	ownerID := createWorkspaceTestUser(t, queries, "Role Validation Owner")
	targetID := createWorkspaceTestUser(t, queries, "Role Validation Target")
	workspace := createTestWorkspace(t, workspaceService, ownerID)

	_, err := queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: uuid.MustParse(workspace.ID),
		UserID:      uuid.MustParse(targetID),
		Role:        "member",
	})
	require.NoError(t, err)

	_, err = workspaceService.UpdateMemberRole(
		context.Background(),
		workspace.ID,
		ownerID,
		targetID,
		model.UpdateMemberRoleRequest{Role: "superadmin"},
	)

	assert.ErrorIs(t, err, service.ErrInvalidMemberRole)
}
