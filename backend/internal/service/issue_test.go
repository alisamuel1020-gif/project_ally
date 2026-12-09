package service_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/service"
)

func addIssueTestMemberWithRole(
	t *testing.T,
	queries *db.Queries,
	workspaceID string,
	userID string,
	role string,
) {
	t.Helper()

	workspaceUUID, err := uuid.Parse(workspaceID)
	require.NoError(t, err)

	userUUID, err := uuid.Parse(userID)
	require.NoError(t, err)

	_, err = queries.AddWorkspaceMember(context.Background(), db.AddWorkspaceMemberParams{
		WorkspaceID: workspaceUUID,
		UserID:      userUUID,
		Role:        role,
	})
	require.NoError(t, err)
}

func TestIssueAuthorization(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)

	ctx := context.Background()

	adminID := createProjectTestUser(t, queries, "Issue Test Admin")
	memberID := createProjectTestUser(t, queries, "Issue Test Member")
	viewerID := createProjectTestUser(t, queries, "Issue Test Viewer")
	outsiderID := createProjectTestUser(t, queries, "Issue Test Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)

	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")
	addIssueTestMemberWithRole(t, queries, workspace.ID, viewerID, "viewer")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name:        "Issue Authorization Project",
		Description: "Testing issue permissions",
	})
	require.NoError(t, err)
	require.NotNil(t, project)

	createRequest := model.CreateIssueRequest{
		Title:       "Authorization Test Issue",
		Description: "Testing workspace role permissions",
	}

	var issue *model.IssueResponse

	t.Run("member can create issue", func(t *testing.T) {
		created, err := issueService.Create(ctx, project.ID, memberID, createRequest)

		require.NoError(t, err)
		require.NotNil(t, created)

		issue = created
		assert.Equal(t, createRequest.Title, created.Title)
		assert.Equal(t, project.ID, created.ProjectID)
		assert.Equal(t, memberID, *created.ReporterID)
	})

	t.Run("admin can create issue", func(t *testing.T) {
		created, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title: "Admin Created Issue",
		})

		require.NoError(t, err)
		require.NotNil(t, created)
		assert.Equal(t, "Admin Created Issue", created.Title)
	})

	t.Run("viewer cannot create issue", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, viewerID, createRequest)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot create issue", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, outsiderID, createRequest)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	require.NotNil(t, issue)

	t.Run("admin can retrieve issue", func(t *testing.T) {
		result, err := issueService.GetByID(ctx, issue.ID, adminID)

		require.NoError(t, err)
		assert.Equal(t, issue.ID, result.ID)
	})

	t.Run("member can retrieve issue", func(t *testing.T) {
		result, err := issueService.GetByID(ctx, issue.ID, memberID)

		require.NoError(t, err)
		assert.Equal(t, issue.ID, result.ID)
	})

	t.Run("viewer can retrieve issue", func(t *testing.T) {
		result, err := issueService.GetByID(ctx, issue.ID, viewerID)

		require.NoError(t, err)
		assert.Equal(t, issue.ID, result.ID)
	})

	t.Run("non-member cannot retrieve issue", func(t *testing.T) {
		_, err := issueService.GetByID(ctx, issue.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("member can list project issues", func(t *testing.T) {
		result, err := issueService.List(ctx, project.ID, memberID, model.IssueFilter{})

		require.NoError(t, err)
		assert.GreaterOrEqual(t, result.Total, int64(2))
	})

	t.Run("viewer can list project issues", func(t *testing.T) {
		result, err := issueService.List(ctx, project.ID, viewerID, model.IssueFilter{})

		require.NoError(t, err)
		assert.GreaterOrEqual(t, result.Total, int64(2))
	})

	t.Run("non-member cannot list project issues", func(t *testing.T) {
		_, err := issueService.List(ctx, project.ID, outsiderID, model.IssueFilter{})

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("viewer can view issue activity", func(t *testing.T) {
		activities, err := issueService.ListActivity(ctx, issue.ID, viewerID, 20, 0)

		require.NoError(t, err)
		assert.NotEmpty(t, activities)

		foundCreatedActivity := false
		for _, activity := range activities {
			if activity.Action == model.ActionIssueCreated {
				foundCreatedActivity = true
				break
			}
		}

		assert.True(t, foundCreatedActivity, "expected issue.created activity")
	})

	t.Run("non-member cannot view issue activity", func(t *testing.T) {
		_, err := issueService.ListActivity(ctx, issue.ID, outsiderID, 20, 0)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("member can update issue", func(t *testing.T) {
		newTitle := "Updated Authorization Test Issue"

		updated, err := issueService.Update(ctx, issue.ID, memberID, model.UpdateIssueRequest{
			Title: &newTitle,
		})

		require.NoError(t, err)
		assert.Equal(t, newTitle, updated.Title)
	})

	t.Run("admin can update issue", func(t *testing.T) {
		newTitle := "Admin Updated Issue"

		updated, err := issueService.Update(ctx, issue.ID, adminID, model.UpdateIssueRequest{
			Title: &newTitle,
		})

		require.NoError(t, err)
		assert.Equal(t, newTitle, updated.Title)
	})

	t.Run("viewer cannot update issue", func(t *testing.T) {
		newTitle := "Unauthorized Viewer Update"

		_, err := issueService.Update(ctx, issue.ID, viewerID, model.UpdateIssueRequest{
			Title: &newTitle,
		})

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot update issue", func(t *testing.T) {
		newTitle := "Unauthorized Outsider Update"

		_, err := issueService.Update(ctx, issue.ID, outsiderID, model.UpdateIssueRequest{
			Title: &newTitle,
		})

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("viewer cannot delete issue", func(t *testing.T) {
		err := issueService.Delete(ctx, issue.ID, viewerID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot delete issue", func(t *testing.T) {
		err := issueService.Delete(ctx, issue.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("member can delete issue", func(t *testing.T) {
		err := issueService.Delete(ctx, issue.ID, memberID)

		require.NoError(t, err)

		_, err = issueService.GetByID(ctx, issue.ID, memberID)
		assert.ErrorIs(t, err, service.ErrIssueNotFound)
	})
}

func TestIssueValidationAndAssigneeMembership(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()
	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)

	adminID := createProjectTestUser(t, queries, "Issue Validation Admin")
	memberID := createProjectTestUser(t, queries, "Issue Validation Member")
	outsiderID := createProjectTestUser(t, queries, "Issue Validation Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)
	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name:        "Issue Validation Project",
		Description: "Testing issue validation",
	})
	require.NoError(t, err)

	validIssue, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Validation Test Issue",
	})
	require.NoError(t, err)
	require.NotNil(t, validIssue)

	t.Run("member can be assigned to an issue", func(t *testing.T) {
		created, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:      "Assigned Issue",
			AssigneeID: &memberID,
		})

		require.NoError(t, err)
		require.NotNil(t, created)
		require.NotNil(t, created.AssigneeID)
		assert.Equal(t, memberID, *created.AssigneeID)
	})

	t.Run("workspace outsider cannot be assigned", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:      "Invalid Assignee Issue",
			AssigneeID: &outsiderID,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid assignee UUID is rejected", func(t *testing.T) {
		invalidID := "not-a-uuid"

		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:      "Invalid UUID Assignee",
			AssigneeID: &invalidID,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid status is rejected", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:  "Invalid Status Issue",
			Status: "pending",
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid priority is rejected", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:    "Invalid Priority Issue",
			Priority: "critical",
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("empty title is rejected", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title: "   ",
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("title longer than 255 characters is rejected", func(t *testing.T) {
		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title: strings.Repeat("a", 256),
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("estimate below one is rejected", func(t *testing.T) {
		estimate := int32(0)

		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:    "Invalid Estimate Issue",
			Estimate: &estimate,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid due date is rejected", func(t *testing.T) {
		dueDate := "09-12-2026"

		_, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
			Title:   "Invalid Due Date Issue",
			DueDate: &dueDate,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("empty update request is rejected", func(t *testing.T) {
		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid update status is rejected", func(t *testing.T) {
		status := "pending"

		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			Status: &status,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("blank update title is rejected", func(t *testing.T) {
		title := "   "

		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			Title: &title,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid update estimate is rejected", func(t *testing.T) {
		estimate := int32(0)

		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			Estimate: &estimate,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid update due date is rejected", func(t *testing.T) {
		dueDate := "not-a-date"

		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			DueDate: model.OptionalString{Set: true, Value: &dueDate},
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("outsider cannot be assigned during update", func(t *testing.T) {
		_, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			AssigneeID: model.OptionalString{Set: true, Value: &outsiderID},
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("member can be assigned during update", func(t *testing.T) {
		updated, err := issueService.Update(ctx, validIssue.ID, adminID, model.UpdateIssueRequest{
			AssigneeID: model.OptionalString{Set: true, Value: &memberID},
		})

		require.NoError(t, err)
		require.NotNil(t, updated.AssigneeID)
		assert.Equal(t, memberID, *updated.AssigneeID)
	})
	t.Run("assignee can be cleared", func(t *testing.T) {
		updated, err := issueService.Update(
			ctx,
			validIssue.ID,
			adminID,
			model.UpdateIssueRequest{
				AssigneeID: model.OptionalString{Set: true},
			},
		)

		require.NoError(t, err)
		assert.Nil(t, updated.AssigneeID)
	})

	t.Run("due date can be cleared", func(t *testing.T) {
		dueDate := "2026-12-15"

		assigned, err := issueService.Update(
			ctx,
			validIssue.ID,
			adminID,
			model.UpdateIssueRequest{
				DueDate: model.OptionalString{Set: true, Value: &dueDate},
			},
		)

		require.NoError(t, err)
		require.NotNil(t, assigned.DueDate)

		cleared, err := issueService.Update(
			ctx,
			validIssue.ID,
			adminID,
			model.UpdateIssueRequest{
				DueDate: model.OptionalString{Set: true},
			},
		)

		require.NoError(t, err)
		assert.Nil(t, cleared.DueDate)
	})

}

func TestIssueAssigneeFilter(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()
	issueService := service.NewIssueService(
		queries,
		service.NewActivityService(queries),
	)

	adminID := createProjectTestUser(t, queries, "Assignee Filter Admin")
	memberID := createProjectTestUser(t, queries, "Assignee Filter Member")
	outsiderID := createProjectTestUser(t, queries, "Assignee Filter Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)
	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name: "Assignee Filter Project",
	})
	require.NoError(t, err)

	_, err = issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title:      "Member Assigned Issue One",
		AssigneeID: &memberID,
	})
	require.NoError(t, err)

	_, err = issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title:      "Member Assigned Issue Two",
		AssigneeID: &memberID,
	})
	require.NoError(t, err)

	_, err = issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Unassigned Issue",
	})
	require.NoError(t, err)

	t.Run("filters issues by workspace member", func(t *testing.T) {
		result, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			AssigneeID: &memberID,
		})

		require.NoError(t, err)
		assert.Equal(t, int64(2), result.Total)
		require.Len(t, result.Issues, 2)

		for _, issue := range result.Issues {
			require.NotNil(t, issue.AssigneeID)
			assert.Equal(t, memberID, *issue.AssigneeID)
		}
	})

	t.Run("outsider assignee filter is rejected", func(t *testing.T) {
		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			AssigneeID: &outsiderID,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid assignee UUID filter is rejected", func(t *testing.T) {
		invalidID := "not-a-uuid"

		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			AssigneeID: &invalidID,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("unfiltered list includes assigned and unassigned issues", func(t *testing.T) {
		result, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{})

		require.NoError(t, err)
		assert.Equal(t, int64(3), result.Total)
		assert.Len(t, result.Issues, 3)
	})
}

func TestIssueListFilterValidation(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()
	issueService := service.NewIssueService(
		queries,
		service.NewActivityService(queries),
	)

	adminID := createProjectTestUser(t, queries, "Issue Filter Validation Admin")
	workspace := createProjectTestWorkspace(t, workspaceService, adminID)

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name: "Issue Filter Validation Project",
	})
	require.NoError(t, err)

	_, err = issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Valid Filter Test Issue",
	})
	require.NoError(t, err)

	t.Run("invalid status filter is rejected", func(t *testing.T) {
		status := "pending"

		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			Status: &status,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("invalid priority filter is rejected", func(t *testing.T) {
		priority := "critical"

		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			Priority: &priority,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})
}

func TestIssuePaginationAndUpdateActivity(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()
	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)

	adminID := createProjectTestUser(t, queries, "Issue Pagination Admin")
	workspace := createProjectTestWorkspace(t, workspaceService, adminID)

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name: "Issue Pagination Project",
	})
	require.NoError(t, err)

	issue, err := issueService.Create(ctx, project.ID, adminID, model.CreateIssueRequest{
		Title: "Activity Regression Issue",
	})
	require.NoError(t, err)

	t.Run("rejects page size above maximum", func(t *testing.T) {
		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			PageSize: 101,
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("rejects page number that overflows database offset", func(t *testing.T) {
		_, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			Page: int(^uint(0) >> 1),
		})

		assert.ErrorIs(t, err, service.ErrInvalidIssueRequest)
	})

	t.Run("accepts maximum page size", func(t *testing.T) {
		result, err := issueService.List(ctx, project.ID, adminID, model.IssueFilter{
			Page:     1,
			PageSize: 100,
		})

		require.NoError(t, err)
		assert.Equal(t, 100, result.PageSize)
		assert.Equal(t, 1, result.Page)
	})

	t.Run("records both status and priority changes", func(t *testing.T) {
		newStatus := "in_progress"
		newPriority := "high"

		_, err := issueService.Update(ctx, issue.ID, adminID, model.UpdateIssueRequest{
			Status:   &newStatus,
			Priority: &newPriority,
		})
		require.NoError(t, err)

		activities, err := issueService.ListActivity(ctx, issue.ID, adminID, 20, 0)
		require.NoError(t, err)

		var statusEvent *model.ActivityResponse
		var priorityEvent *model.ActivityResponse

		for i := range activities {
			switch activities[i].Action {
			case model.ActionStatusChanged:
				statusEvent = &activities[i]
			case model.ActionPriorityChanged:
				priorityEvent = &activities[i]
			}
		}

		require.NotNil(t, statusEvent, "status change activity should be recorded")
		require.NotNil(t, priorityEvent, "priority change activity should be recorded")

		assert.Equal(t, "backlog", statusEvent.Metadata["status_from"])
		assert.Equal(t, "in_progress", statusEvent.Metadata["status_to"])
		assert.Equal(t, "none", priorityEvent.Metadata["priority_from"])
		assert.Equal(t, "high", priorityEvent.Metadata["priority_to"])
	})
}
