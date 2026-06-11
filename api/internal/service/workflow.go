package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

var (
	ErrWorkflowDefNotFound   = errors.New("workflow definition not found")
	ErrWorkflowNotFound      = errors.New("workflow instance not found")
	ErrWorkflowNotActive     = errors.New("workflow is not in progress")
	ErrNotAssignee           = errors.New("you are not an eligible approver for this step")
	ErrAlreadyActed          = errors.New("you have already acted on this step")
	ErrInvalidWorkflowAction = errors.New("invalid workflow action")
	ErrWorkflowNoSteps       = errors.New("workflow definition has no steps")
)

type WorkflowService struct {
	db         *repository.DB
	wfRepo     *repository.WorkflowRepo
	memberRepo *repository.MembershipRepo
	notifRepo  *repository.NotificationRepo
}

func NewWorkflowService(db *repository.DB) *WorkflowService {
	return &WorkflowService{
		db:         db,
		wfRepo:     repository.NewWorkflowRepo(),
		memberRepo: repository.NewMembershipRepo(),
		notifRepo:  repository.NewNotificationRepo(),
	}
}

// ── Definitions ─────────────────────────────────────────────────────────────

func (s *WorkflowService) CreateDefinition(ctx context.Context, tenantID, userID uuid.UUID, name string, description *string, steps []domain.WorkflowStepDef) (*domain.WorkflowDefinition, error) {
	if len(steps) == 0 {
		return nil, ErrWorkflowNoSteps
	}
	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return nil, err
	}
	def := &domain.WorkflowDefinition{
		ID:          uuid.New(),
		TenantID:    tenantID,
		Name:        name,
		Description: description,
		Steps:       stepsJSON,
		IsActive:    true,
		CreatedBy:   userID,
	}
	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.wfRepo.CreateDefinition(ctx, tx, def)
	})
	return def, err
}

func (s *WorkflowService) ListDefinitions(ctx context.Context, tenantID uuid.UUID) ([]*domain.WorkflowDefinition, error) {
	var out []*domain.WorkflowDefinition
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.wfRepo.ListDefinitions(ctx, tx)
		return err
	})
	return out, err
}

// ── Instances ───────────────────────────────────────────────────────────────

// Start creates an instance for an asset and notifies the first step's assignees.
func (s *WorkflowService) Start(ctx context.Context, tenantID, userID, assetID, definitionID uuid.UUID) (*domain.WorkflowInstance, error) {
	var inst *domain.WorkflowInstance
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		def, err := s.wfRepo.GetDefinition(ctx, tx, definitionID)
		if err != nil {
			return ErrWorkflowDefNotFound
		}
		steps, err := parseSteps(def.Steps)
		if err != nil {
			return err
		}
		if len(steps) == 0 {
			return ErrWorkflowNoSteps
		}

		inst = &domain.WorkflowInstance{
			ID:           uuid.New(),
			TenantID:     tenantID,
			DefinitionID: definitionID,
			AssetID:      assetID,
			Status:       domain.WorkflowStatusInProgress,
			CurrentStep:  0,
			InitiatedBy:  userID,
		}
		if err := s.wfRepo.CreateInstance(ctx, tx, inst); err != nil {
			return err
		}

		// Notify the first step's assignees.
		return s.notifyStepAssignees(ctx, tx, tenantID, inst, steps[0])
	})
	return inst, err
}

// Action records an approve/reject/comment by an eligible assignee and advances
// the workflow when the required approvals for the current step are met.
func (s *WorkflowService) Action(ctx context.Context, tenantID, userID, instanceID uuid.UUID, action domain.WorkflowActionType, comment *string) (*domain.WorkflowInstance, error) {
	switch action {
	case domain.WorkflowActionApprove, domain.WorkflowActionReject, domain.WorkflowActionComment:
	default:
		return nil, ErrInvalidWorkflowAction
	}

	var inst *domain.WorkflowInstance
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		i, err := s.wfRepo.GetInstance(ctx, tx, instanceID)
		if err != nil {
			return ErrWorkflowNotFound
		}
		if i.Status != domain.WorkflowStatusInProgress {
			return ErrWorkflowNotActive
		}
		def, err := s.wfRepo.GetDefinition(ctx, tx, i.DefinitionID)
		if err != nil {
			return ErrWorkflowDefNotFound
		}
		steps, err := parseSteps(def.Steps)
		if err != nil {
			return err
		}
		if i.CurrentStep >= len(steps) {
			return ErrWorkflowNotActive
		}
		step := steps[i.CurrentStep]

		// Eligibility: the acting user must be an assignee for the current step.
		eligible, err := s.isEligible(ctx, tx, tenantID, userID, step)
		if err != nil {
			return err
		}
		if !eligible {
			return ErrNotAssignee
		}

		// A user may not approve/reject the same step twice.
		if action != domain.WorkflowActionComment {
			acted, err := s.wfRepo.HasActed(ctx, tx, instanceID, i.CurrentStep, userID)
			if err != nil {
				return err
			}
			if acted {
				return ErrAlreadyActed
			}
		}

		// Record the action.
		if err := s.wfRepo.CreateAction(ctx, tx, &domain.WorkflowAction{
			ID:         uuid.New(),
			InstanceID: instanceID,
			TenantID:   tenantID,
			StepIndex:  i.CurrentStep,
			Action:     action,
			ActedBy:    userID,
			Comment:    comment,
		}); err != nil {
			return err
		}

		switch action {
		case domain.WorkflowActionComment:
			// No state change.

		case domain.WorkflowActionReject:
			now := time.Now()
			i.Status = domain.WorkflowStatusRejected
			i.CompletedAt = &now
			if err := s.wfRepo.UpdateInstance(ctx, tx, i); err != nil {
				return err
			}
			_ = emitNotifications(ctx, tx, s.notifRepo, tenantID, []uuid.UUID{i.InitiatedBy},
				domain.NotificationWorkflowRejected,
				"Workflow rejected",
				fmt.Sprintf("Rejected at step %d (%s)", i.CurrentStep+1, step.Name),
				"workflow", &i.ID)

		case domain.WorkflowActionApprove:
			required := step.RequiredApprovals
			if required < 1 {
				required = 1
			}
			count, err := s.wfRepo.CountApprovals(ctx, tx, instanceID, i.CurrentStep)
			if err != nil {
				return err
			}
			if count >= required {
				// Step satisfied — advance or complete.
				if i.CurrentStep+1 >= len(steps) {
					now := time.Now()
					i.Status = domain.WorkflowStatusApproved
					i.CompletedAt = &now
					if err := s.wfRepo.UpdateInstance(ctx, tx, i); err != nil {
						return err
					}
					_ = emitNotifications(ctx, tx, s.notifRepo, tenantID, []uuid.UUID{i.InitiatedBy},
						domain.NotificationWorkflowApproved,
						"Workflow approved", "All steps approved", "workflow", &i.ID)
				} else {
					i.CurrentStep++
					if err := s.wfRepo.UpdateInstance(ctx, tx, i); err != nil {
						return err
					}
					if err := s.notifyStepAssignees(ctx, tx, tenantID, i, steps[i.CurrentStep]); err != nil {
						return err
					}
				}
			}
		}

		inst = i
		return nil
	})
	return inst, err
}

// Inbox returns in-progress instances where the user is an assignee of the
// current step — the user's approval queue.
func (s *WorkflowService) Inbox(ctx context.Context, tenantID, userID uuid.UUID) ([]*domain.WorkflowInstance, error) {
	var out []*domain.WorkflowInstance
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		instances, err := s.wfRepo.ListInProgress(ctx, tx)
		if err != nil {
			return err
		}
		// Cache user's role to avoid repeated lookups.
		roleName, _ := s.memberRepo.RoleNameForUser(ctx, tx, tenantID, userID)
		for _, i := range instances {
			def, err := s.wfRepo.GetDefinition(ctx, tx, i.DefinitionID)
			if err != nil {
				continue
			}
			steps, err := parseSteps(def.Steps)
			if err != nil || i.CurrentStep >= len(steps) {
				continue
			}
			if eligibleForStep(roleName, userID, steps[i.CurrentStep]) {
				out = append(out, i)
			}
		}
		return nil
	})
	return out, err
}

// ListAll returns every workflow instance for the tenant (optionally filtered by
// status), each enriched with its definition name for display.
func (s *WorkflowService) ListAll(ctx context.Context, tenantID uuid.UUID, status string) ([]*WorkflowListItem, error) {
	var out []*WorkflowListItem
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		instances, err := s.wfRepo.ListAll(ctx, tx, status)
		if err != nil {
			return err
		}
		names := map[uuid.UUID]string{} // definition id -> name cache
		for _, i := range instances {
			name, ok := names[i.DefinitionID]
			if !ok {
				if def, derr := s.wfRepo.GetDefinition(ctx, tx, i.DefinitionID); derr == nil {
					name = def.Name
				}
				names[i.DefinitionID] = name
			}
			out = append(out, &WorkflowListItem{Instance: i, DefinitionName: name})
		}
		return nil
	})
	return out, err
}

// WorkflowListItem is an instance plus its definition name for list views.
type WorkflowListItem struct {
	Instance       *domain.WorkflowInstance `json:"instance"`
	DefinitionName string                   `json:"definition_name"`
}

// InstanceDetail bundles an instance with its definition and action timeline.
type InstanceDetail struct {
	Instance   *domain.WorkflowInstance   `json:"instance"`
	Definition *domain.WorkflowDefinition `json:"definition"`
	Actions    []*domain.WorkflowAction   `json:"actions"`
}

func (s *WorkflowService) GetInstance(ctx context.Context, tenantID, instanceID uuid.UUID) (*InstanceDetail, error) {
	var detail *InstanceDetail
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		i, err := s.wfRepo.GetInstance(ctx, tx, instanceID)
		if err != nil {
			return ErrWorkflowNotFound
		}
		def, err := s.wfRepo.GetDefinition(ctx, tx, i.DefinitionID)
		if err != nil {
			return ErrWorkflowDefNotFound
		}
		actions, err := s.wfRepo.ListActions(ctx, tx, instanceID)
		if err != nil {
			return err
		}
		detail = &InstanceDetail{Instance: i, Definition: def, Actions: actions}
		return nil
	})
	return detail, err
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func parseSteps(raw json.RawMessage) ([]domain.WorkflowStepDef, error) {
	var steps []domain.WorkflowStepDef
	if err := json.Unmarshal(raw, &steps); err != nil {
		return nil, fmt.Errorf("parse workflow steps: %w", err)
	}
	return steps, nil
}

// isEligible checks whether the user can act on the given step.
func (s *WorkflowService) isEligible(ctx context.Context, tx pgx.Tx, tenantID, userID uuid.UUID, step domain.WorkflowStepDef) (bool, error) {
	roleName, err := s.memberRepo.RoleNameForUser(ctx, tx, tenantID, userID)
	if err != nil {
		// User may have no membership; treat as not eligible (unless explicitly listed).
		roleName = ""
	}
	return eligibleForStep(roleName, userID, step), nil
}

// eligibleForStep is the pure eligibility rule: assignee by role or by user list.
func eligibleForStep(roleName string, userID uuid.UUID, step domain.WorkflowStepDef) bool {
	if step.AssigneeRole != "" && step.AssigneeRole == roleName {
		return true
	}
	for _, u := range step.AssigneeUsers {
		if u == userID {
			return true
		}
	}
	return false
}

// notifyStepAssignees writes workflow_assigned notifications for everyone eligible
// for the given step (role members + explicitly listed users).
func (s *WorkflowService) notifyStepAssignees(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, inst *domain.WorkflowInstance, step domain.WorkflowStepDef) error {
	recipients := map[uuid.UUID]struct{}{}
	if step.AssigneeRole != "" {
		ids, err := s.memberRepo.ListUserIDsByRoleName(ctx, tx, tenantID, step.AssigneeRole)
		if err != nil {
			return err
		}
		for _, id := range ids {
			recipients[id] = struct{}{}
		}
	}
	for _, id := range step.AssigneeUsers {
		recipients[id] = struct{}{}
	}

	list := make([]uuid.UUID, 0, len(recipients))
	for id := range recipients {
		list = append(list, id)
	}
	return emitNotifications(ctx, tx, s.notifRepo, tenantID, list,
		domain.NotificationWorkflowAssigned,
		"Approval requested",
		fmt.Sprintf("You have a pending approval: %s", step.Name),
		"workflow", &inst.ID)
}
