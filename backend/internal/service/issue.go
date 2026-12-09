package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ali-samuel/ally/internal/model"
	db "github.com/ali-samuel/ally/internal/repository/db"
)

var (
	ErrIssueNotFound       = errors.New("issue not found")
	ErrProjectNotFound     = errors.New("project not found")
	ErrInvalidIssueRequest = errors.New("invalid issue request")
)

type IssueService struct {
	queries  *db.Queries
	activity *ActivityService
}

func NewIssueService(queries *db.Queries, activity *ActivityService) *IssueService {
	return &IssueService{queries: queries, activity: activity}
}

func (s *IssueService) authorizeProject(
	ctx context.Context,
	project db.Project,
	requesterID string,
	requiredRole string,
) error {
	requesterUUID, err := uuid.Parse(requesterID)
	if err != nil {
		return ErrForbidden
	}

	member, err := s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: project.WorkspaceID,
		UserID:      requesterUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("checking workspace membership: %w", err)
	}

	if requiredRole == "member" {
		hierarchy := map[string]int{
			"viewer": 1,
			"member": 2,
			"admin":  3,
		}
		if hierarchy[member.Role] < hierarchy["member"] {
			return ErrForbidden
		}
	}

	return nil
}

// validateAssignee ensures that an assignee belongs to the project's workspace.
func (s *IssueService) validateAssignee(
	ctx context.Context,
	workspaceID uuid.UUID,
	assigneeID string,
) (uuid.UUID, error) {
	assigneeUUID, err := uuid.Parse(assigneeID)
	if err != nil {
		return uuid.Nil, ErrInvalidIssueRequest
	}

	_, err = s.queries.GetWorkspaceMember(ctx, db.GetWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      assigneeUUID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, ErrInvalidIssueRequest
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("validating issue assignee: %w", err)
	}

	return assigneeUUID, nil
}

func validIssueStatus(status string) bool {
	switch status {
	case "backlog", "todo", "in_progress", "in_review", "done", "cancelled":
		return true
	default:
		return false
	}
}

func validIssuePriority(priority string) bool {
	switch priority {
	case "none", "low", "medium", "high", "urgent":
		return true
	default:
		return false
	}
}

func parseIssueDueDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, ErrInvalidIssueRequest
	}
	return parsed, nil
}

// getAuthorizedIssue retrieves an issue and verifies access through its project.
func (s *IssueService) getAuthorizedIssue(
	ctx context.Context,
	issueID string,
	requesterID string,
	requiredRole string,
) (db.Issue, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return db.Issue{}, ErrIssueNotFound
	}

	issue, err := s.queries.GetIssueByID(ctx, issueUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Issue{}, ErrIssueNotFound
	}
	if err != nil {
		return db.Issue{}, fmt.Errorf("getting issue: %w", err)
	}

	project, err := s.queries.GetProjectByID(ctx, issue.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Issue{}, ErrProjectNotFound
	}
	if err != nil {
		return db.Issue{}, fmt.Errorf("getting issue project: %w", err)
	}

	if err := s.authorizeProject(ctx, project, requesterID, requiredRole); err != nil {
		return db.Issue{}, err
	}

	return issue, nil
}

func (s *IssueService) Create(
	ctx context.Context,
	projectID, reporterID string,
	req model.CreateIssueRequest,
) (*model.IssueResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	project, err := s.queries.GetProjectByID(ctx, projectUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting project: %w", err)
	}

	if err := s.authorizeProject(ctx, project, reporterID, "member"); err != nil {
		return nil, err
	}

	reporterUUID, err := uuid.Parse(reporterID)
	if err != nil {
		return nil, ErrForbidden
	}

	title := strings.TrimSpace(req.Title)
	if len(title) < 1 || len(title) > 255 {
		return nil, ErrInvalidIssueRequest
	}

	status := "backlog"
	priority := "none"

	if req.Status != "" {
		if !validIssueStatus(req.Status) {
			return nil, ErrInvalidIssueRequest
		}
		status = req.Status
	}

	if req.Priority != "" {
		if !validIssuePriority(req.Priority) {
			return nil, ErrInvalidIssueRequest
		}
		priority = req.Priority
	}

	params := db.CreateIssueParams{
		ProjectID: projectUUID,
		Title:     title,
		Description: sql.NullString{
			String: req.Description,
			Valid:  req.Description != "",
		},
		Status:     status,
		Priority:   priority,
		ReporterID: uuid.NullUUID{UUID: reporterUUID, Valid: true},
	}

	if req.AssigneeID != nil {
		assigneeUUID, err := s.validateAssignee(
			ctx,
			project.WorkspaceID,
			*req.AssigneeID,
		)
		if err != nil {
			return nil, err
		}
		params.AssigneeID = uuid.NullUUID{
			UUID:  assigneeUUID,
			Valid: true,
		}
	}

	if req.Estimate != nil {
		if *req.Estimate < 1 {
			return nil, ErrInvalidIssueRequest
		}
		params.Estimate = sql.NullInt32{
			Int32: *req.Estimate,
			Valid: true,
		}
	}

	if req.DueDate != nil {
		dueDate, err := parseIssueDueDate(*req.DueDate)
		if err != nil {
			return nil, err
		}
		params.DueDate = sql.NullTime{
			Time:  dueDate,
			Valid: true,
		}
	}

	issue, err := s.queries.CreateIssue(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating issue: %w", err)
	}

	_ = s.activity.Log(
		ctx,
		model.EntityIssue,
		issue.ID.String(),
		reporterID,
		model.ActionIssueCreated,
		map[string]any{
			"title":    issue.Title,
			"status":   issue.Status,
			"priority": issue.Priority,
		},
	)

	return toIssueResponse(issue), nil
}

func (s *IssueService) GetByID(
	ctx context.Context,
	issueID string,
	requesterID string,
) (*model.IssueResponse, error) {
	issue, err := s.getAuthorizedIssue(ctx, issueID, requesterID, "viewer")
	if err != nil {
		return nil, err
	}

	return toIssueResponse(issue), nil
}

func (s *IssueService) List(
	ctx context.Context,
	projectID string,
	requesterID string,
	filter model.IssueFilter,
) (*model.IssueListResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	project, err := s.queries.GetProjectByID(ctx, projectUUID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting project: %w", err)
	}

	if err := s.authorizeProject(ctx, project, requesterID, "viewer"); err != nil {
		return nil, err
	}

	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		return nil, ErrInvalidIssueRequest
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	const maxInt32 = int64(1<<31 - 1)
	if int64(filter.Page-1) > maxInt32/int64(filter.PageSize) {
		return nil, ErrInvalidIssueRequest
	}

	offset := int64(filter.Page-1) * int64(filter.PageSize)

	statusFilter := ""
	priorityFilter := ""

	if filter.Status != nil {
		if !validIssueStatus(*filter.Status) {
			return nil, ErrInvalidIssueRequest
		}
		statusFilter = *filter.Status
	}

	if filter.Priority != nil {
		if !validIssuePriority(*filter.Priority) {
			return nil, ErrInvalidIssueRequest
		}
		priorityFilter = *filter.Priority
	}

	assigneeFilter := uuid.NullUUID{}
	if filter.AssigneeID != nil {
		assigneeUUID, err := s.validateAssignee(
			ctx,
			project.WorkspaceID,
			*filter.AssigneeID,
		)
		if err != nil {
			return nil, err
		}
		assigneeFilter = uuid.NullUUID{
			UUID:  assigneeUUID,
			Valid: true,
		}
	}

	total, err := s.queries.CountIssuesByProject(
		ctx,
		db.CountIssuesByProjectParams{
			ProjectID:  projectUUID,
			Column2:    statusFilter,
			Column3:    priorityFilter,
			AssigneeID: assigneeFilter,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("counting issues: %w", err)
	}

	issues, err := s.queries.ListIssuesByProject(
		ctx,
		db.ListIssuesByProjectParams{
			ProjectID:  projectUUID,
			Column2:    statusFilter,
			Column3:    priorityFilter,
			Limit:      int32(filter.PageSize),
			Offset:     int32(offset),
			AssigneeID: assigneeFilter,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("listing issues: %w", err)
	}

	result := make([]model.IssueResponse, len(issues))
	for i, issue := range issues {
		result[i] = *toIssueResponse(issue)
	}

	return &model.IssueListResponse{
		Issues:   result,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

func (s *IssueService) Update(
	ctx context.Context,
	issueID, actorID string,
	req model.UpdateIssueRequest,
) (*model.IssueResponse, error) {
	current, err := s.getAuthorizedIssue(ctx, issueID, actorID, "member")
	if err != nil {
		return nil, err
	}

	if req.Title == nil &&
		req.Description == nil &&
		req.Status == nil &&
		req.Priority == nil &&
		!req.AssigneeID.Set &&
		req.Estimate == nil &&
		!req.DueDate.Set {
		return nil, ErrInvalidIssueRequest
	}

	project, err := s.queries.GetProjectByID(ctx, current.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjectNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting issue project for update: %w", err)
	}

	title := ""
	status := ""
	priority := ""

	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
		if len(title) < 1 || len(title) > 255 {
			return nil, ErrInvalidIssueRequest
		}
	}

	if req.Status != nil {
		if !validIssueStatus(*req.Status) {
			return nil, ErrInvalidIssueRequest
		}
		status = *req.Status
	}

	if req.Priority != nil {
		if !validIssuePriority(*req.Priority) {
			return nil, ErrInvalidIssueRequest
		}
		priority = *req.Priority
	}

	params := db.UpdateIssueParams{
		ID:       current.ID,
		Title:    title,
		Status:   status,
		Priority: priority,
	}

	if req.Description != nil {
		params.Description = sql.NullString{
			String: *req.Description,
			Valid:  true,
		}
	}

	if req.AssigneeID.Set {
		params.AssigneeIDSet = true

		if req.AssigneeID.Value != nil {
			assigneeUUID, err := s.validateAssignee(
				ctx,
				project.WorkspaceID,
				*req.AssigneeID.Value,
			)
			if err != nil {
				return nil, err
			}

			params.AssigneeID = uuid.NullUUID{
				UUID:  assigneeUUID,
				Valid: true,
			}
		}
	}

	if req.Estimate != nil {
		if *req.Estimate < 1 {
			return nil, ErrInvalidIssueRequest
		}
		params.Estimate = sql.NullInt32{
			Int32: *req.Estimate,
			Valid: true,
		}
	}

	if req.DueDate.Set {
		params.DueDateSet = true

		if req.DueDate.Value != nil {
			dueDate, err := parseIssueDueDate(*req.DueDate.Value)
			if err != nil {
				return nil, err
			}

			params.DueDate = sql.NullTime{
				Time:  dueDate,
				Valid: true,
			}
		}
	}

	issue, err := s.queries.UpdateIssue(ctx, params)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrIssueNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("updating issue: %w", err)
	}

	statusChanged := req.Status != nil && *req.Status != current.Status
	priorityChanged := req.Priority != nil && *req.Priority != current.Priority

	if statusChanged {
		_ = s.activity.Log(
			ctx,
			model.EntityIssue,
			issueID,
			actorID,
			model.ActionStatusChanged,
			map[string]any{
				"status_from": current.Status,
				"status_to":   issue.Status,
			},
		)
	}

	if priorityChanged {
		_ = s.activity.Log(
			ctx,
			model.EntityIssue,
			issueID,
			actorID,
			model.ActionPriorityChanged,
			map[string]any{
				"priority_from": current.Priority,
				"priority_to":   issue.Priority,
			},
		)
	}

	if !statusChanged && !priorityChanged {
		_ = s.activity.Log(
			ctx,
			model.EntityIssue,
			issueID,
			actorID,
			model.ActionIssueUpdated,
			map[string]any{},
		)
	}

	return toIssueResponse(issue), nil
}

func (s *IssueService) Delete(
	ctx context.Context,
	issueID string,
	actorID string,
) error {
	issue, err := s.getAuthorizedIssue(ctx, issueID, actorID, "member")
	if err != nil {
		return err
	}

	if err := s.queries.DeleteIssue(ctx, issue.ID); err != nil {
		return fmt.Errorf("deleting issue: %w", err)
	}

	_ = s.activity.Log(
		ctx,
		model.EntityIssue,
		issueID,
		actorID,
		model.ActionIssueDeleted,
		nil,
	)

	return nil
}

// ListActivity returns issue activity only after verifying workspace membership.
func (s *IssueService) ListActivity(
	ctx context.Context,
	issueID string,
	requesterID string,
	limit, offset int,
) ([]model.ActivityResponse, error) {
	_, err := s.getAuthorizedIssue(ctx, issueID, requesterID, "viewer")
	if err != nil {
		return nil, err
	}

	return s.activity.ListByEntity(ctx, model.EntityIssue, issueID, limit, offset)
}

func toIssueResponse(i db.Issue) *model.IssueResponse {
	resp := &model.IssueResponse{
		ID:        i.ID.String(),
		ProjectID: i.ProjectID.String(),
		Title:     i.Title,
		Status:    i.Status,
		Priority:  i.Priority,
		CreatedAt: i.CreatedAt,
		UpdatedAt: i.UpdatedAt,
	}

	if i.SprintID.Valid {
		s := i.SprintID.UUID.String()
		resp.SprintID = &s
	}
	if i.Description.Valid {
		resp.Description = &i.Description.String
	}
	if i.AssigneeID.Valid {
		s := i.AssigneeID.UUID.String()
		resp.AssigneeID = &s
	}
	if i.ReporterID.Valid {
		s := i.ReporterID.UUID.String()
		resp.ReporterID = &s
	}
	if i.Estimate.Valid {
		resp.Estimate = &i.Estimate.Int32
	}
	if i.DueDate.Valid {
		resp.DueDate = &i.DueDate.Time
	}

	return resp
}
