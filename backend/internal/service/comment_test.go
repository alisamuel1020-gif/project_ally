package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ali-samuel/ally/internal/model"
	"github.com/ali-samuel/ally/internal/service"
)

func TestCommentAuthorization(t *testing.T) {
	projectService, workspaceService, queries := setupProjectService(t)

	ctx := context.Background()

	activityService := service.NewActivityService(queries)
	issueService := service.NewIssueService(queries, activityService)
	commentService := service.NewCommentService(queries)

	adminID := createProjectTestUser(t, queries, "Comment Test Admin")
	memberID := createProjectTestUser(t, queries, "Comment Test Member")
	anotherMemberID := createProjectTestUser(t, queries, "Comment Test Another Member")
	viewerID := createProjectTestUser(t, queries, "Comment Test Viewer")
	outsiderID := createProjectTestUser(t, queries, "Comment Test Outsider")

	workspace := createProjectTestWorkspace(t, workspaceService, adminID)

	addIssueTestMemberWithRole(t, queries, workspace.ID, memberID, "member")
	addIssueTestMemberWithRole(t, queries, workspace.ID, anotherMemberID, "member")
	addIssueTestMemberWithRole(t, queries, workspace.ID, viewerID, "viewer")

	project, err := projectService.Create(ctx, workspace.ID, adminID, model.CreateProjectRequest{
		Name:        "Comment Authorization Project",
		Description: "Testing comment permissions",
	})
	require.NoError(t, err)
	require.NotNil(t, project)

	issue, err := issueService.Create(ctx, project.ID, memberID, model.CreateIssueRequest{
		Title:       "Comment Authorization Issue",
		Description: "Issue for comment authorization tests",
	})
	require.NoError(t, err)
	require.NotNil(t, issue)

	var memberComment *model.CommentResponse
	var adminComment *model.CommentResponse

	t.Run("whitespace-only comment creation is rejected", func(t *testing.T) {
		_, err := commentService.Create(ctx, issue.ID, memberID, "   \t\n  ")
		assert.ErrorIs(t, err, service.ErrInvalidCommentBody)
	})

	t.Run("member can create comment", func(t *testing.T) {
		created, err := commentService.Create(
			ctx,
			issue.ID,
			memberID,
			"Comment created by a workspace member",
		)

		require.NoError(t, err)
		require.NotNil(t, created)

		memberComment = created

		assert.Equal(t, issue.ID, created.IssueID)
		assert.Equal(t, memberID, *created.AuthorID)
		assert.Equal(t, "Comment created by a workspace member", created.Body)
	})

	t.Run("admin can create comment", func(t *testing.T) {
		created, err := commentService.Create(
			ctx,
			issue.ID,
			adminID,
			"Comment created by an admin",
		)

		require.NoError(t, err)
		require.NotNil(t, created)

		adminComment = created

		assert.Equal(t, adminID, *created.AuthorID)
	})

	t.Run("viewer cannot create comment", func(t *testing.T) {
		_, err := commentService.Create(
			ctx,
			issue.ID,
			viewerID,
			"Unauthorized viewer comment",
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot create comment", func(t *testing.T) {
		_, err := commentService.Create(
			ctx,
			issue.ID,
			outsiderID,
			"Unauthorized outsider comment",
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("member can list comments", func(t *testing.T) {
		comments, err := commentService.ListByIssue(ctx, issue.ID, memberID)

		require.NoError(t, err)
		assert.Len(t, comments, 2)
	})

	t.Run("admin can list comments", func(t *testing.T) {
		comments, err := commentService.ListByIssue(ctx, issue.ID, adminID)

		require.NoError(t, err)
		assert.Len(t, comments, 2)
	})

	t.Run("viewer can list comments", func(t *testing.T) {
		comments, err := commentService.ListByIssue(ctx, issue.ID, viewerID)

		require.NoError(t, err)
		assert.Len(t, comments, 2)
	})

	t.Run("non-member cannot list comments", func(t *testing.T) {
		_, err := commentService.ListByIssue(ctx, issue.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("whitespace-only comment update is rejected", func(t *testing.T) {
		_, err := commentService.Update(
			ctx,
			memberComment.ID,
			memberID,
			"   \t\n  ",
		)
		assert.ErrorIs(t, err, service.ErrInvalidCommentBody)
	})

	t.Run("author can update own comment", func(t *testing.T) {
		newBody := "Updated comment by its author"

		updated, err := commentService.Update(
			ctx,
			memberComment.ID,
			memberID,
			"  "+newBody+"  ",
		)

		require.NoError(t, err)
		require.NotNil(t, updated)

		assert.Equal(t, newBody, updated.Body)
		assert.Equal(t, memberID, *updated.AuthorID)
	})

	t.Run("another member cannot update someone else's comment", func(t *testing.T) {
		_, err := commentService.Update(
			ctx,
			memberComment.ID,
			anotherMemberID,
			"Unauthorized update",
		)

		assert.ErrorIs(t, err, service.ErrNotCommentAuthor)
	})

	t.Run("viewer cannot update comment", func(t *testing.T) {
		_, err := commentService.Update(
			ctx,
			memberComment.ID,
			viewerID,
			"Unauthorized viewer update",
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot update comment", func(t *testing.T) {
		_, err := commentService.Update(
			ctx,
			memberComment.ID,
			outsiderID,
			"Unauthorized outsider update",
		)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("author can delete own comment", func(t *testing.T) {
		err := commentService.Delete(ctx, memberComment.ID, memberID)

		require.NoError(t, err)

		comments, err := commentService.ListByIssue(ctx, issue.ID, memberID)
		require.NoError(t, err)
		assert.Len(t, comments, 1)
	})

	t.Run("another member cannot delete someone else's comment", func(t *testing.T) {
		err := commentService.Delete(ctx, adminComment.ID, anotherMemberID)

		assert.ErrorIs(t, err, service.ErrNotCommentAuthor)
	})

	t.Run("viewer cannot delete comment", func(t *testing.T) {
		err := commentService.Delete(ctx, adminComment.ID, viewerID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("non-member cannot delete comment", func(t *testing.T) {
		err := commentService.Delete(ctx, adminComment.ID, outsiderID)

		assert.ErrorIs(t, err, service.ErrForbidden)
	})

	t.Run("author can delete remaining comment", func(t *testing.T) {
		err := commentService.Delete(ctx, adminComment.ID, adminID)

		require.NoError(t, err)

		comments, err := commentService.ListByIssue(ctx, issue.ID, adminID)
		require.NoError(t, err)
		assert.Empty(t, comments)
	})

	t.Run("missing comment returns not found", func(t *testing.T) {
		_, err := commentService.Update(ctx, "00000000-0000-0000-0000-000000000000", adminID, "Missing")

		assert.ErrorIs(t, err, service.ErrCommentNotFound)
	})
}
