package model

import "time"

// CreateWorkspaceRequest is the body for POST /api/v1/workspaces
type CreateWorkspaceRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Slug string `json:"slug" validate:"required,min=2,max=50,alphanum"`
}

// UpdateWorkspaceRequest is the body for PUT /api/v1/workspaces/:id
type UpdateWorkspaceRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

// InviteMemberRequest is the body for POST /api/v1/workspaces/:id/members.
// It adds an existing user to a workspace using their registered email.
type InviteMemberRequest struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `json:"role" validate:"required,oneof=admin member viewer"`
}

// UpdateMemberRoleRequest is the body for PUT /api/v1/workspaces/:id/members/:userId
type UpdateMemberRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=admin member viewer"`
}

// WorkspaceResponse is the public shape of a workspace
type WorkspaceResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	OwnerID   *string   `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MemberResponse is the public shape of a workspace member
type MemberResponse struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}
