package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

var (
	ErrIssueNotFound   = errors.New("issue not found")
	ErrProjectNotFound = errors.New("project not found")
)

type IssueService struct {
	queries  *db.Queries
	activity *ActivityService
}

func NewIssueService(queries *db.Queries, activity *ActivityService) *IssueService {
	return &IssueService{queries: queries, activity: activity}
}

func (s *IssueService) Create(ctx context.Context, projectID, reporterID string, req model.CreateIssueRequest) (*model.IssueResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	_, err = s.queries.GetProjectByID(ctx, projectUUID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	reporterUUID, _ := uuid.Parse(reporterID)

	status   := "backlog"
	priority := "none"
	if req.Status != ""   { status   = req.Status }
	if req.Priority != "" { priority = req.Priority }

	params := db.CreateIssueParams{
		ProjectID:   projectUUID,
		Title:       req.Title,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		Status:      status,
		Priority:    priority,
		ReporterID:  uuid.NullUUID{UUID: reporterUUID, Valid: true},
	}

	if req.AssigneeID != nil {
		if assigneeUUID, err := uuid.Parse(*req.AssigneeID); err == nil {
			params.AssigneeID = uuid.NullUUID{UUID: assigneeUUID, Valid: true}
		}
	}
	if req.Estimate != nil {
		params.Estimate = sql.NullInt32{Int32: *req.Estimate, Valid: true}
	}
	if req.DueDate != nil {
		if t, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
			params.DueDate = sql.NullTime{Time: t, Valid: true}
		}
	}

	issue, err := s.queries.CreateIssue(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating issue: %w", err)
	}

	// Log the activity — non-fatal if it fails
	_ = s.activity.Log(ctx, model.EntityIssue, issue.ID.String(), reporterID,
		model.ActionIssueCreated, map[string]any{
			"title":    issue.Title,
			"status":   issue.Status,
			"priority": issue.Priority,
		})

	return toIssueResponse(issue), nil
}

func (s *IssueService) GetByID(ctx context.Context, issueID string) (*model.IssueResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	issue, err := s.queries.GetIssueByID(ctx, issueUUID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	return toIssueResponse(issue), nil
}

func (s *IssueService) List(ctx context.Context, projectID string, filter model.IssueFilter) (*model.IssueListResponse, error) {
	projectUUID, err := uuid.Parse(projectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	if filter.PageSize <= 0 { filter.PageSize = 20 }
	if filter.Page <= 0    { filter.Page = 1 }
	offset := (filter.Page - 1) * filter.PageSize

	statusFilter   := ""
	priorityFilter := ""
	if filter.Status   != nil { statusFilter   = *filter.Status }
	if filter.Priority != nil { priorityFilter = *filter.Priority }

	total, err := s.queries.CountIssuesByProject(ctx, db.CountIssuesByProjectParams{
		ProjectID: projectUUID,
		Column2:   statusFilter,
		Column3:   priorityFilter,
	})
	if err != nil {
		return nil, fmt.Errorf("counting issues: %w", err)
	}

	issues, err := s.queries.ListIssuesByProject(ctx, db.ListIssuesByProjectParams{
		ProjectID: projectUUID,
		Column2:   statusFilter,
		Column3:   priorityFilter,
		Limit:     int32(filter.PageSize),
		Offset:    int32(offset),
	})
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

func (s *IssueService) Update(ctx context.Context, issueID, actorID string, req model.UpdateIssueRequest) (*model.IssueResponse, error) {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	current, err := s.queries.GetIssueByID(ctx, issueUUID)
	if err != nil {
		return nil, ErrIssueNotFound
	}

	title    := ""
	status   := ""
	priority := ""
	if req.Title    != nil { title    = *req.Title }
	if req.Status   != nil { status   = *req.Status }
	if req.Priority != nil { priority = *req.Priority }

	params := db.UpdateIssueParams{
		ID:      issueUUID,
		Column2: title,
		Column4: status,
		Column5: priority,
	}

	if req.Description != nil {
		params.Description = sql.NullString{String: *req.Description, Valid: true}
	}
	if req.AssigneeID != nil {
		if assigneeUUID, err := uuid.Parse(*req.AssigneeID); err == nil {
			params.AssigneeID = uuid.NullUUID{UUID: assigneeUUID, Valid: true}
		}
	}
	if req.Estimate != nil {
		params.Estimate = sql.NullInt32{Int32: *req.Estimate, Valid: true}
	}
	if req.DueDate != nil {
		if t, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
			params.DueDate = sql.NullTime{Time: t, Valid: true}
		}
	}

	issue, err := s.queries.UpdateIssue(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating issue: %w", err)
	}

	// Build metadata showing what changed
	changes := map[string]any{}
	if req.Status != nil && *req.Status != current.Status {
		changes["status_from"] = current.Status
		changes["status_to"]   = *req.Status
		_ = s.activity.Log(ctx, model.EntityIssue, issueID, actorID,
			model.ActionStatusChanged, changes)
	} else if req.Priority != nil && *req.Priority != current.Priority {
		changes["priority_from"] = current.Priority
		changes["priority_to"]   = *req.Priority
		_ = s.activity.Log(ctx, model.EntityIssue, issueID, actorID,
			model.ActionPriorityChanged, changes)
	} else {
		_ = s.activity.Log(ctx, model.EntityIssue, issueID, actorID,
			model.ActionIssueUpdated, changes)
	}

	return toIssueResponse(issue), nil
}

func (s *IssueService) Delete(ctx context.Context, issueID, actorID string) error {
	issueUUID, err := uuid.Parse(issueID)
	if err != nil {
		return ErrIssueNotFound
	}

	_, err = s.queries.GetIssueByID(ctx, issueUUID)
	if err != nil {
		return ErrIssueNotFound
	}

	if err := s.queries.DeleteIssue(ctx, issueUUID); err != nil {
		return err
	}

	_ = s.activity.Log(ctx, model.EntityIssue, issueID, actorID,
		model.ActionIssueDeleted, nil)
	return nil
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
