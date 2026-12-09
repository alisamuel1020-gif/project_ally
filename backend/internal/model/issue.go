package model

import (
	"bytes"
	"encoding/json"
	"time"
)

// OptionalString distinguishes an omitted JSON field from an explicit null.
type OptionalString struct {
	Set   bool
	Value *string
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true

	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = &value
	return nil
}

// CreateIssueRequest is the body for POST /api/v1/projects/:id/issues.
type CreateIssueRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=255"`
	Description string  `json:"description"`
	Status      string  `json:"status" validate:"omitempty,oneof=backlog todo in_progress in_review done cancelled"`
	Priority    string  `json:"priority" validate:"omitempty,oneof=none low medium high urgent"`
	AssigneeID  *string `json:"assignee_id" validate:"omitempty,uuid4"`
	Estimate    *int32  `json:"estimate" validate:"omitempty,min=1"`
	DueDate     *string `json:"due_date" validate:"omitempty"`
}

// UpdateIssueRequest is the body for PUT /api/v1/issues/:id.
// AssigneeID and DueDate support explicit null to clear existing values.
type UpdateIssueRequest struct {
	Title       *string        `json:"title" validate:"omitempty,min=1,max=255"`
	Description *string        `json:"description"`
	Status      *string        `json:"status" validate:"omitempty,oneof=backlog todo in_progress in_review done cancelled"`
	Priority    *string        `json:"priority" validate:"omitempty,oneof=none low medium high urgent"`
	AssigneeID  OptionalString `json:"assignee_id"`
	Estimate    *int32         `json:"estimate" validate:"omitempty,min=1"`
	DueDate     OptionalString `json:"due_date"`
}

// IssueFilter holds optional query parameters for listing issues.
type IssueFilter struct {
	Status     *string
	Priority   *string
	AssigneeID *string
	Page       int
	PageSize   int
}

// IssueResponse is the public shape of an issue.
type IssueResponse struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"project_id"`
	SprintID    *string    `json:"sprint_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	AssigneeID  *string    `json:"assignee_id"`
	ReporterID  *string    `json:"reporter_id"`
	Estimate    *int32     `json:"estimate"`
	DueDate     *time.Time `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// IssueListResponse wraps a page of issues with pagination metadata.
type IssueListResponse struct {
	Issues   []IssueResponse `json:"issues"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}
