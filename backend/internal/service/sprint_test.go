package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
)

func TestSprintAuthorizationAndValidation(t *testing.T) {
	ctx := context.Background()

	projectService, workspaceService, queries := setupProjectService(t)

	adminID := createProjectTestUser(t, queries, "sprint-admin")
	memberID := createProjectTestUser(t, queries, "sprint-member")
	viewerID := createProjectTestUser(t, queries, "sprint-viewer")
	outsiderID := createProjectTestUser(t, queries, "sprint-outsider")
	otherAdminID := createProjectTestUser(t, queries, "sprint-other-admin")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)
	otherWorkspace := createProjectTestWorkspace(t, workspaceService, otherAdminID)

	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")
	addIssueTestMemberWithRole(t, queries, workspace.ID, viewerID, "viewer")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name:        "Sprint Authorization Project",
		Description: "Project for sprint authorization tests",
	})
	require.NoError(t, err)

	otherProject, err := projectService.Create(ctx, otherWorkspace.ID, otherAdminID, model.CreateProjectRequest{
		Name:        "Other Sprint Project",
		Description: "Separate project for cross-project tests",
	})
	require.NoError(t, err)

	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)
	sprintService := service.NewSprintService(queries)

	issue, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Issue in sprint project",
	})
	require.NoError(t, err)

	otherIssue, err := issueService.Create(ctx, otherProject.ID, otherAdminID, model.CreateIssueRequest{
		Title: "Issue in another project",
	})
	require.NoError(t, err)

	var sprintOne *model.SprintResponse
	var sprintTwo *model.SprintResponse

	t.Run("admin_can_create_sprint", func(t *testing.T) {
		sprintOne, err = sprintService.Create(ctx, project.ID, adminID, model.CreateSprintRequest{
			Name: "Sprint One",
		})
		require.NoError(t, err)
		require.NotNil(t, sprintOne)
		assert.Equal(t, "planned", sprintOne.Status)
	})

	t.Run("member_can_create_sprint", func(t *testing.T) {
		sprint, createErr := sprintService.Create(ctx, project.ID, memberID, model.CreateSprintRequest{
			Name: "Member Sprint",
		})
		require.NoError(t, createErr)
		require.NotNil(t, sprint)
	})

	t.Run("viewer_cannot_create_sprint", func(t *testing.T) {
		_, createErr := sprintService.Create(ctx, project.ID, viewerID, model.CreateSprintRequest{
			Name: "Viewer Sprint",
		})
		assert.ErrorIs(t, createErr, service.ErrForbidden)
	})

	t.Run("non_member_cannot_create_sprint", func(t *testing.T) {
		_, createErr := sprintService.Create(ctx, project.ID, outsiderID, model.CreateSprintRequest{
			Name: "Outsider Sprint",
		})
		assert.ErrorIs(t, createErr, service.ErrForbidden)
	})

	t.Run("viewer_can_list_sprints", func(t *testing.T) {
		sprints, listErr := sprintService.ListByProject(ctx, project.ID, viewerID)
		require.NoError(t, listErr)
		assert.NotEmpty(t, sprints)
	})

	t.Run("non_member_cannot_list_sprints", func(t *testing.T) {
		_, listErr := sprintService.ListByProject(ctx, project.ID, outsiderID)
		assert.ErrorIs(t, listErr, service.ErrForbidden)
	})

	t.Run("viewer_can_get_sprint", func(t *testing.T) {
		result, getErr := sprintService.GetByID(ctx, sprintOne.ID, viewerID)
		require.NoError(t, getErr)
		assert.Equal(t, sprintOne.ID, result.ID)
	})

	t.Run("non_member_cannot_get_sprint", func(t *testing.T) {
		_, getErr := sprintService.GetByID(ctx, sprintOne.ID, outsiderID)
		assert.ErrorIs(t, getErr, service.ErrForbidden)
	})

	t.Run("member_can_update_sprint", func(t *testing.T) {
		name := "Sprint One Updated"
		updated, updateErr := sprintService.Update(ctx, sprintOne.ID, memberID, model.UpdateSprintRequest{
			Name: &name,
		})
		require.NoError(t, updateErr)
		assert.Equal(t, name, updated.Name)
		sprintOne = updated
	})

	t.Run("viewer_cannot_update_sprint", func(t *testing.T) {
		name := "Unauthorized Update"
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, viewerID, model.UpdateSprintRequest{
			Name: &name,
		})
		assert.ErrorIs(t, updateErr, service.ErrForbidden)
	})

	t.Run("non_member_cannot_update_sprint", func(t *testing.T) {
		name := "Unauthorized Update"
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, outsiderID, model.UpdateSprintRequest{
			Name: &name,
		})
		assert.ErrorIs(t, updateErr, service.ErrForbidden)
	})

	t.Run("member_can_add_issue_to_sprint", func(t *testing.T) {
		addErr := sprintService.AddIssue(ctx, sprintOne.ID, issue.ID, memberID)
		require.NoError(t, addErr)
	})

	t.Run("viewer_cannot_add_issue_to_sprint", func(t *testing.T) {
		addErr := sprintService.AddIssue(ctx, sprintOne.ID, issue.ID, viewerID)
		assert.ErrorIs(t, addErr, service.ErrForbidden)
	})

	t.Run("non_member_cannot_add_issue_to_sprint", func(t *testing.T) {
		addErr := sprintService.AddIssue(ctx, sprintOne.ID, issue.ID, outsiderID)
		assert.ErrorIs(t, addErr, service.ErrForbidden)
	})

	t.Run("cannot_add_issue_from_another_project", func(t *testing.T) {
		addErr := sprintService.AddIssue(ctx, sprintOne.ID, otherIssue.ID, adminID)
		assert.ErrorIs(t, addErr, service.ErrInvalidSprintRequest)
	})

	t.Run("cannot_remove_issue_from_another_project", func(t *testing.T) {
		removeErr := sprintService.RemoveIssue(ctx, sprintOne.ID, otherIssue.ID, adminID)
		assert.ErrorIs(t, removeErr, service.ErrInvalidSprintRequest)
	})

	t.Run("viewer_cannot_remove_issue", func(t *testing.T) {
		removeErr := sprintService.RemoveIssue(ctx, sprintOne.ID, issue.ID, viewerID)
		assert.ErrorIs(t, removeErr, service.ErrForbidden)
	})

	t.Run("non_member_cannot_remove_issue", func(t *testing.T) {
		removeErr := sprintService.RemoveIssue(ctx, sprintOne.ID, issue.ID, outsiderID)
		assert.ErrorIs(t, removeErr, service.ErrForbidden)
	})

	t.Run("member_can_remove_issue", func(t *testing.T) {
		removeErr := sprintService.RemoveIssue(ctx, sprintOne.ID, issue.ID, memberID)
		require.NoError(t, removeErr)
	})
	t.Run("cannot_create_sprint_with_invalid_start_date", func(t *testing.T) {
		invalidDate := "not-a-date"
		_, createErr := sprintService.Create(ctx, project.ID, adminID, model.CreateSprintRequest{
			Name:      "Invalid Date Sprint",
			StartDate: &invalidDate,
		})
		assert.ErrorIs(t, createErr, service.ErrInvalidSprintRequest)
	})

	t.Run("cannot_remove_issue_twice_from_sprint", func(t *testing.T) {
		removeErr := sprintService.RemoveIssue(ctx, sprintOne.ID, issue.ID, memberID)
		assert.ErrorIs(t, removeErr, service.ErrIssueNotInSprint)
	})

	t.Run("cannot_create_sprint_with_end_date_before_start_date", func(t *testing.T) {
		startDate := "2026-12-20"
		endDate := "2026-12-10"
		_, createErr := sprintService.Create(ctx, project.ID, adminID, model.CreateSprintRequest{
			Name:      "Reversed Date Sprint",
			StartDate: &startDate,
			EndDate:   &endDate,
		})
		assert.ErrorIs(t, createErr, service.ErrInvalidSprintRequest)
	})

	t.Run("cannot_update_sprint_with_invalid_date", func(t *testing.T) {
		invalidDate := "invalid"
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, adminID, model.UpdateSprintRequest{
			StartDate: &invalidDate,
		})
		assert.ErrorIs(t, updateErr, service.ErrInvalidSprintRequest)
	})

	t.Run("cannot_update_sprint_with_end_date_before_start_date", func(t *testing.T) {
		startDate := "2026-12-25"
		endDate := "2026-12-15"
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, adminID, model.UpdateSprintRequest{
			StartDate: &startDate,
			EndDate:   &endDate,
		})
		assert.ErrorIs(t, updateErr, service.ErrInvalidSprintRequest)
	})

	t.Run("cannot_update_sprint_with_empty_request", func(t *testing.T) {
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, adminID, model.UpdateSprintRequest{})
		assert.ErrorIs(t, updateErr, service.ErrInvalidSprintRequest)
	})

	t.Run("admin_can_create_second_sprint", func(t *testing.T) {
		sprintTwo, err = sprintService.Create(ctx, project.ID, adminID, model.CreateSprintRequest{
			Name: "Sprint Two",
		})
		require.NoError(t, err)
		require.NotNil(t, sprintTwo)
	})

	t.Run("only_one_active_sprint_per_project", func(t *testing.T) {
		activeStatus := "active"
		_, updateErr := sprintService.Update(ctx, sprintOne.ID, adminID, model.UpdateSprintRequest{
			Status: &activeStatus,
		})
		require.NoError(t, updateErr)

		_, conflictErr := sprintService.Update(ctx, sprintTwo.ID, adminID, model.UpdateSprintRequest{
			Status: &activeStatus,
		})
		assert.ErrorIs(t, conflictErr, service.ErrActiveSprintExists)
	})

	t.Run("updating_already_active_sprint_does_not_conflict_with_itself", func(t *testing.T) {
		name := "Active Sprint Renamed"
		updated, updateErr := sprintService.Update(ctx, sprintOne.ID, adminID, model.UpdateSprintRequest{
			Name: &name,
		})
		require.NoError(t, updateErr)
		assert.Equal(t, name, updated.Name)
	})

	t.Run("member_of_one_workspace_cannot_access_another_workspace_sprint", func(t *testing.T) {
		otherSprint, createErr := sprintService.Create(ctx, otherProject.ID, otherAdminID, model.CreateSprintRequest{
			Name: "Other Workspace Sprint",
		})
		require.NoError(t, createErr)

		_, getErr := sprintService.GetByID(ctx, otherSprint.ID, adminID)
		assert.ErrorIs(t, getErr, service.ErrForbidden)
	})

	_ = otherWorkspace
}
