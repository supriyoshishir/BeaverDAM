package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type WorkflowInstanceStatus string
type WorkflowActionType string

const (
	WorkflowStatusPending    WorkflowInstanceStatus = "pending"
	WorkflowStatusInProgress WorkflowInstanceStatus = "in_progress"
	WorkflowStatusApproved   WorkflowInstanceStatus = "approved"
	WorkflowStatusRejected   WorkflowInstanceStatus = "rejected"
	WorkflowStatusCancelled  WorkflowInstanceStatus = "cancelled"

	WorkflowActionApprove  WorkflowActionType = "approve"
	WorkflowActionReject   WorkflowActionType = "reject"
	WorkflowActionComment  WorkflowActionType = "comment"
	WorkflowActionReassign WorkflowActionType = "reassign"
)

// WorkflowStepDef is one step in a workflow definition's Steps JSONB array.
type WorkflowStepDef struct {
	Name              string      `json:"name"`
	Type              string      `json:"type"` // currently always "approval"
	AssigneeRole      string      `json:"assignee_role,omitempty"`
	AssigneeUsers     []uuid.UUID `json:"assignee_users,omitempty"`
	RequiredApprovals int         `json:"required_approvals"`
	AutoAdvance       bool        `json:"auto_advance"`
}

// WorkflowDefinition is a reusable template describing the approval steps.
type WorkflowDefinition struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	Name        string
	Description *string
	Steps       json.RawMessage // ordered array of step definitions
	IsActive    bool
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// WorkflowInstance is a running workflow for a specific asset.
type WorkflowInstance struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	DefinitionID uuid.UUID
	AssetID      uuid.UUID
	Status       WorkflowInstanceStatus
	CurrentStep  int
	InitiatedBy  uuid.UUID
	CompletedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type WorkflowAction struct {
	ID         uuid.UUID
	InstanceID uuid.UUID
	TenantID   uuid.UUID
	StepIndex  int
	Action     WorkflowActionType
	ActedBy    uuid.UUID
	Comment    *string
	CreatedAt  time.Time
}
