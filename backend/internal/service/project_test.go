package service_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	repodb "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/service"
	"github.com/ali-samuel/ally/internal/testutil"
)

func setupProjectService(t *testing.T) (*service.ProjectService, *service.WorkspaceService, *repodb.Queries) {
	t.Helper()

	conn := testutil.SetupTestDB(t)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})

	queries := repodb.New(conn)

	return service.NewProjectService(queries), service.NewWorkspaceService(conn, queries), queries
}

func createProjectTestUser(t *testing.T, queries *repodb.Queries, name string) string {
	t.Helper()

	user, err := queries.CreateUser(context.Background(), repodb.CreateUserParams{
		Name:         name,
		Email:        testutil.UniqueEmail("project"),
		PasswordHash: "test-password-hash",
		AvatarUrl:    sql.NullString{},
	})
	require.NoError(t, err)

	return user.ID.String()
}

func createProjectTestWorkspace(
	t *testing.T,
	workspaceService *service.WorkspaceService,
	ownerID string,
) *model.WorkspaceResponse {
	t.Helper()

	workspace, err := workspaceService.Create(context.Background(), model.CreateWorkspaceRequest{
		Name: "Project Test Workspace",
		Slug: "project-workspace-" + uuid.NewString(),
	}, ownerID)

	require.NoError(t, err)
	return workspace
}

func addProjectTestMember(t *testing.T, queries *repodb.Queries, workspaceID, userID string) {
	t.Helper()

	workspaceUUID, err := uuid.Parse(workspaceID)
	require.NoError(t, err)

	userUUID, err := uuid.Parse(userID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), repodb.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      userUUID,
		Role:        "member",
	})
	require.NoError(t, err)
}

func TestProjectCreateAuthorization(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ownerID := createProjectTestUser(t, queries, "Project Workspace Owner")
	memberID := createProjectTestUser(t, queries, "Project Workspace Member")
	outsiderID := createProjectTestUser(t, queries, "Project Workspace Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, ownerID)
	addProjectTestMember(t, queries, workspace.ID, memberID)

	request := model.CreateProjectRequest{
		Name:        "Authorization Test Project",
		Description: "Testing project creation permissions",
	}

	t.Run("allows workspace member to create project", func(t *testing.T) {
		project, err := projectService.Create(context.Background(), workspace.ID, memberID, request)

		require.NoError(t, err)
		require.NotNil(t, project)
		assert.Equal(t, request.Name, project.Name)
		assert.Equal(t, workspace.ID, project.WorkspaceID)
	})

	t.Run("rejects non-member from creating project", func(t *testing.T) {
		_, err := projectService.Create(context.Background(), workspace.ID, outsiderID, request)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("rejects invalid workspace ID", func(t *testing.T) {
		_, err := projectService.Create(context.Background(), "not-a-uuid", memberID, request)

		assert.ErrorIs(t, err, service.ErrWorkspaceNotFound)
	})

	t.Run("rejects nonexistent workspace", func(t *testing.T) {
		_, err := projectService.Create(context.Background(), uuid.NewString(), memberID, request)

		assert.ErrorIs(t, err, service.ErrWorkspaceNotFound)
	})

	t.Run("rejects invalid requester ID", func(t *testing.T) {
		_, err := projectService.Create(context.Background(), workspace.ID, "not-a-uuid", request)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}

func TestProjectListAuthorization(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ownerID := createProjectTestUser(t, queries, "Project List Owner")
	memberID := createProjectTestUser(t, queries, "Project List Member")
	outsiderID := createProjectTestUser(t, queries, "Project List Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, ownerID)
	addProjectTestMember(t, queries, workspace.ID, memberID)

	_, err := projectService.Create(
		context.Background(),
		workspace.ID,
		memberID,
		model.CreateProjectRequest{
			Name:        "Visible Project",
			Description: "A project available to workspace members",
		},
	)
	require.NoError(t, err)

	t.Run("allows workspace member to list projects", func(t *testing.T) {
		projects, err := projectService.ListByWorkspace(context.Background(), workspace.ID, memberID)

		require.NoError(t, err)
		require.Len(t, projects, 1)
		assert.Equal(t, "Visible Project", projects[0].Name)
	})

	t.Run("rejects non-member from listing projects", func(t *testing.T) {
		_, err := projectService.ListByWorkspace(context.Background(), workspace.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("rejects invalid workspace ID", func(t *testing.T) {
		_, err := projectService.ListByWorkspace(context.Background(), "not-a-uuid", memberID)

		assert.ErrorIs(t, err, service.ErrWorkspaceNotFound)
	})

	t.Run("rejects nonexistent workspace", func(t *testing.T) {
		_, err := projectService.ListByWorkspace(context.Background(), uuid.NewString(), memberID)

		assert.ErrorIs(t, err, service.ErrWorkspaceNotFound)
	})

	t.Run("rejects invalid requester ID", func(t *testing.T) {
		_, err := projectService.ListByWorkspace(context.Background(), workspace.ID, "not-a-uuid")

		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}
