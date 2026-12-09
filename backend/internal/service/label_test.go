package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
)

func TestLabelAuthorization(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()

	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)
	labelService := service.NewLabelService(queries)

	adminID := createProjectTestUser(t, queries, "Label Test Admin")
	memberID := createProjectTestUser(t, queries, "Label Test Member")
	viewerID := createProjectTestUser(t, queries, "Label Test Viewer")
	outsiderID := createProjectTestUser(t, queries, "Label Test Outsider")
	otherAdminID := createProjectTestUser(t, queries, "Other Workspace Admin")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)
	otherWorkspace := createProjectTestWorkspace(t, workspaceService, otherAdminID)

	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")
	addIssueTestMemberWithRole(t, queries, workspace.ID, viewerID, "viewer")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name:        "Label Authorization Project",
		Description: "Testing label permissions",
	})
	require.NoError(t, err)

	otherProject, err := projectService.Create(ctx, otherWorkspace.ID, otherAdminID, model.CreateProjectRequest{
		Name:        "Other Workspace Project",
		Description: "Testing workspace isolation",
	})
	require.NoError(t, err)

	issue, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Label Authorization Issue",
	})
	require.NoError(t, err)

	otherIssue, err := issueService.Create(ctx, otherProject.ID, otherAdminID, model.CreateIssueRequest{
		Title: "Other Workspace Issue",
	})
	require.NoError(t, err)

	var adminLabel *model.LabelResponse
	var memberLabel *model.LabelResponse
	var otherWorkspaceLabel *model.LabelResponse

	t.Run("admin can create label", func(t *testing.T) {
		created, err := labelService.Create(ctx, workspace.ID, adminID, model.CreateLabelRequest{
			Name:  "Admin Label",
			Color: "#ff0000",
		})

		require.NoError(t, err)
		require.NotNil(t, created)

		adminLabel = created
		assert.Equal(t, workspace.ID, created.WorkspaceID)
		assert.Equal(t, "Admin Label", created.Name)
	})

	t.Run("member can create label", func(t *testing.T) {
		created, err := labelService.Create(ctx, workspace.ID, memberID, model.CreateLabelRequest{
			Name: "Member Label",
		})

		require.NoError(t, err)
		require.NotNil(t, created)

		memberLabel = created
		assert.Equal(t, workspace.ID, created.WorkspaceID)
	})

	t.Run("viewer cannot create label", func(t *testing.T) {
		_, err := labelService.Create(ctx, workspace.ID, viewerID, model.CreateLabelRequest{
			Name: "Viewer Label",
		})

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot create label", func(t *testing.T) {
		_, err := labelService.Create(ctx, workspace.ID, outsiderID, model.CreateLabelRequest{
			Name: "Outsider Label",
		})

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("admin can list workspace labels", func(t *testing.T) {
		labels, err := labelService.ListByWorkspace(ctx, workspace.ID, adminID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("member can list workspace labels", func(t *testing.T) {
		labels, err := labelService.ListByWorkspace(ctx, workspace.ID, memberID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("viewer can list workspace labels", func(t *testing.T) {
		labels, err := labelService.ListByWorkspace(ctx, workspace.ID, viewerID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("non-member cannot list workspace labels", func(t *testing.T) {
		_, err := labelService.ListByWorkspace(ctx, workspace.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("admin can add label to issue", func(t *testing.T) {
		err := labelService.AddToIssue(ctx, issue.ID, adminLabel.ID, adminID)

		require.NoError(t, err)
	})

	t.Run("member can add label to issue", func(t *testing.T) {
		err := labelService.AddToIssue(ctx, issue.ID, memberLabel.ID, memberID)

		require.NoError(t, err)
	})

	t.Run("viewer cannot add label to issue", func(t *testing.T) {
		err := labelService.AddToIssue(ctx, issue.ID, adminLabel.ID, viewerID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot add label to issue", func(t *testing.T) {
		err := labelService.AddToIssue(ctx, issue.ID, adminLabel.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("admin can list issue labels", func(t *testing.T) {
		labels, err := labelService.ListForIssue(ctx, issue.ID, adminID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("member can list issue labels", func(t *testing.T) {
		labels, err := labelService.ListForIssue(ctx, issue.ID, memberID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("viewer can list issue labels", func(t *testing.T) {
		labels, err := labelService.ListForIssue(ctx, issue.ID, viewerID)

		require.NoError(t, err)
		assert.Len(t, labels, 2)
	})

	t.Run("non-member cannot list issue labels", func(t *testing.T) {
		_, err := labelService.ListForIssue(ctx, issue.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("viewer cannot remove label from issue", func(t *testing.T) {
		err := labelService.RemoveFromIssue(ctx, issue.ID, adminLabel.ID, viewerID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot remove label from issue", func(t *testing.T) {
		err := labelService.RemoveFromIssue(ctx, issue.ID, adminLabel.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("member can remove label from issue", func(t *testing.T) {
		err := labelService.RemoveFromIssue(ctx, issue.ID, memberLabel.ID, memberID)

		require.NoError(t, err)

		labels, err := labelService.ListForIssue(ctx, issue.ID, memberID)
		require.NoError(t, err)
		assert.Len(t, labels, 1)
	})

	t.Run("admin can remove label from issue", func(t *testing.T) {
		err := labelService.RemoveFromIssue(ctx, issue.ID, adminLabel.ID, adminID)

		require.NoError(t, err)

		labels, err := labelService.ListForIssue(ctx, issue.ID, adminID)
		require.NoError(t, err)
		assert.Empty(t, labels)
	})

	t.Run("cannot add label from another workspace", func(t *testing.T) {
		created, err := labelService.Create(ctx, otherWorkspace.ID, otherAdminID, model.CreateLabelRequest{
			Name: "Other Workspace Label",
		})
		require.NoError(t, err)
		otherWorkspaceLabel = created

		err = labelService.AddToIssue(ctx, issue.ID, otherWorkspaceLabel.ID, adminID)

		assert.ErrorIs(t, err, service.ErrLabelNotFound)
	})

	t.Run("cannot remove label from another workspace", func(t *testing.T) {
		err := labelService.RemoveFromIssue(ctx, otherIssue.ID, adminLabel.ID, otherAdminID)

		assert.ErrorIs(t, err, service.ErrLabelNotFound)
	})

	t.Run("cannot list labels in another workspace", func(t *testing.T) {
		_, err := labelService.ListByWorkspace(ctx, otherWorkspace.ID, adminID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}
