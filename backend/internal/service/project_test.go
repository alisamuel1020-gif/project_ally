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

func TestProjectUpdateAuthorizationAndValidation(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ownerID := createProjectTestUser(t, queries, "Project Update Owner")
	memberID := createProjectTestUser(t, queries, "Project Update Member")
	outsiderID := createProjectTestUser(t, queries, "Project Update Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, ownerID)
	addProjectTestMember(t, queries, workspace.ID, memberID)

	createProject := func(t *testing.T) *model.ProjectResponse {
		t.Helper()

		project, err := projectService.Create(
			context.Background(),
			workspace.ID,
			ownerID,
			model.CreateProjectRequest{
				Name:        "Original Project",
				Description: "Original description",
			},
		)
		require.NoError(t, err)
		require.NotNil(t, project)

		return project
	}

	t.Run("admin can update project details", func(t *testing.T) {
		project := createProject(t)

		newName := "Updated Project"
		newDescription := "Updated project description"

		updated, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{
				Name:        &newName,
				Description: &newDescription,
			},
		)

		require.NoError(t, err)
		assert.Equal(t, newName, updated.Name)
		require.NotNil(t, updated.Description)
		assert.Equal(t, newDescription, *updated.Description)
		assert.Equal(t, "active", updated.Status)
	})

	t.Run("admin can archive and restore project", func(t *testing.T) {
		project := createProject(t)

		archivedStatus := "archived"
		archived, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{Status: &archivedStatus},
		)

		require.NoError(t, err)
		assert.Equal(t, "archived", archived.Status)

		activeStatus := "active"
		restored, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{Status: &activeStatus},
		)

		require.NoError(t, err)
		assert.Equal(t, "active", restored.Status)
		assert.Equal(t, project.Name, restored.Name)
	})

	t.Run("partial update preserves unchanged fields", func(t *testing.T) {
		project := createProject(t)

		newName := "Renamed Project"
		updated, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{Name: &newName},
		)

		require.NoError(t, err)
		assert.Equal(t, newName, updated.Name)
		require.NotNil(t, updated.Description)
		assert.Equal(t, "Original description", *updated.Description)
		assert.Equal(t, "active", updated.Status)
	})

	t.Run("rejects ordinary workspace member", func(t *testing.T) {
		project := createProject(t)

		newName := "Unauthorized Update"
		_, err := projectService.Update(
			context.Background(),
			project.ID,
			memberID,
			model.UpdateProjectRequest{Name: &newName},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("rejects non-member", func(t *testing.T) {
		project := createProject(t)

		newName := "Unauthorized Update"
		_, err := projectService.Update(
			context.Background(),
			project.ID,
			outsiderID,
			model.UpdateProjectRequest{Name: &newName},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("rejects invalid project ID", func(t *testing.T) {
		newName := "Updated Project"
		_, err := projectService.Update(
			context.Background(),
			"not-a-uuid",
			ownerID,
			model.UpdateProjectRequest{Name: &newName},
		)

		assert.ErrorIs(t, err, service.ErrProjectNotFound)
	})

	t.Run("rejects nonexistent project", func(t *testing.T) {
		newName := "Updated Project"
		_, err := projectService.Update(
			context.Background(),
			uuid.NewString(),
			ownerID,
			model.UpdateProjectRequest{Name: &newName},
		)

		assert.ErrorIs(t, err, service.ErrProjectNotFound)
	})

	t.Run("rejects invalid requester ID", func(t *testing.T) {
		project := createProject(t)

		newName := "Updated Project"
		_, err := projectService.Update(
			context.Background(),
			project.ID,
			"not-a-uuid",
			model.UpdateProjectRequest{Name: &newName},
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("rejects empty update request", func(t *testing.T) {
		project := createProject(t)

		_, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{},
		)

		assert.ErrorIs(t, err, service.ErrInvalidProjectRequest)
	})

	t.Run("rejects invalid project status", func(t *testing.T) {
		project := createProject(t)

		invalidStatus := "pending"
		_, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{Status: &invalidStatus},
		)

		assert.ErrorIs(t, err, service.ErrInvalidProjectStatus)
	})

	t.Run("rejects project name that is too short", func(t *testing.T) {
		project := createProject(t)

		invalidName := "A"
		_, err := projectService.Update(
			context.Background(),
			project.ID,
			ownerID,
			model.UpdateProjectRequest{Name: &invalidName},
		)

		assert.ErrorIs(t, err, service.ErrInvalidProjectRequest)
	})
}
