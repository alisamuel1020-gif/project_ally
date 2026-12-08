package model

import "time"

// Action constants — what happened
const (
	ActionIssueCreated      = "issue.created"
	ActionIssueUpdated      = "issue.updated"
	ActionIssueDeleted      = "issue.deleted"
	ActionStatusChanged     = "issue.status_changed"
	ActionPriorityChanged   = "issue.priority_changed"
	ActionAssigned          = "issue.assigned"
	ActionCommentAdded      = "comment.added"
	ActionCommentUpdated    = "comment.updated"
	ActionMemberInvited     = "workspace.member_invited"
	ActionMemberRemoved     = "workspace.member_removed"
	ActionSprintStarted     = "sprint.started"
	ActionSprintCompleted   = "sprint.completed"
	ActionLabelAdded        = "issue.label_added"
	ActionLabelRemoved      = "issue.label_removed"
)

// EntityType constants — what was acted on
const (
	EntityIssue     = "issue"
	EntityComment   = "comment"
	EntityWorkspace = "workspace"
	EntitySprint    = "sprint"
	EntityProject   = "project"
)

// ActivityResponse is the public shape of an activity log entry
type ActivityResponse struct {
	ID         string         `json:"id"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	ActorID    *string        `json:"actor_id"`
	Action     string         `json:"action"`
	Metadata   map[string]any `json:"metadata"`
	CreatedAt  time.Time      `json:"created_at"`
}
