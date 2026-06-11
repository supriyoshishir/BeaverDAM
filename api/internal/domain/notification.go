package domain

import (
	"time"

	"github.com/google/uuid"
)

// Notification types.
const (
	NotificationWorkflowAssigned = "workflow_assigned"
	NotificationWorkflowApproved = "workflow_approved"
	NotificationWorkflowRejected = "workflow_rejected"
	NotificationCommentAdded     = "comment_added"
	NotificationShareAccessed    = "share_accessed"
)

type Notification struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	UserID       uuid.UUID
	Type         string
	Title        string
	Body         *string
	ResourceType *string
	ResourceID   *uuid.UUID
	IsRead       bool
	CreatedAt    time.Time
}
