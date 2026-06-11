package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type WorkflowRepo struct{}

func NewWorkflowRepo() *WorkflowRepo { return &WorkflowRepo{} }

// ── Definitions ─────────────────────────────────────────────────────────────

func (r *WorkflowRepo) CreateDefinition(ctx context.Context, tx pgx.Tx, d *domain.WorkflowDefinition) error {
	steps := d.Steps
	if len(steps) == 0 {
		steps = json.RawMessage(`[]`)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO workflow_definitions (id,tenant_id,name,description,steps,is_active,created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, d.ID, d.TenantID, d.Name, d.Description, steps, d.IsActive, d.CreatedBy)
	return err
}

func (r *WorkflowRepo) GetDefinition(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.WorkflowDefinition, error) {
	d := &domain.WorkflowDefinition{}
	err := tx.QueryRow(ctx, `
		SELECT id,tenant_id,name,description,steps,is_active,created_by,created_at,updated_at
		FROM workflow_definitions WHERE id=$1
	`, id).Scan(&d.ID, &d.TenantID, &d.Name, &d.Description, &d.Steps,
		&d.IsActive, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan definition: %w", err)
	}
	return d, nil
}

func (r *WorkflowRepo) ListDefinitions(ctx context.Context, tx pgx.Tx) ([]*domain.WorkflowDefinition, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,name,description,steps,is_active,created_by,created_at,updated_at
		FROM workflow_definitions ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.WorkflowDefinition
	for rows.Next() {
		d := &domain.WorkflowDefinition{}
		if err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &d.Description, &d.Steps,
			&d.IsActive, &d.CreatedBy, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// ── Instances ───────────────────────────────────────────────────────────────

func (r *WorkflowRepo) CreateInstance(ctx context.Context, tx pgx.Tx, i *domain.WorkflowInstance) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO workflow_instances (id,tenant_id,definition_id,asset_id,status,current_step,initiated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, i.ID, i.TenantID, i.DefinitionID, i.AssetID, string(i.Status), i.CurrentStep, i.InitiatedBy)
	return err
}

func (r *WorkflowRepo) GetInstance(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.WorkflowInstance, error) {
	return scanInstance(tx.QueryRow(ctx, `
		SELECT id,tenant_id,definition_id,asset_id,status,current_step,initiated_by,completed_at,created_at,updated_at
		FROM workflow_instances WHERE id=$1
	`, id))
}

// UpdateInstance persists status, current_step and completed_at.
func (r *WorkflowRepo) UpdateInstance(ctx context.Context, tx pgx.Tx, i *domain.WorkflowInstance) error {
	_, err := tx.Exec(ctx, `
		UPDATE workflow_instances
		SET status=$2, current_step=$3, completed_at=$4
		WHERE id=$1
	`, i.ID, string(i.Status), i.CurrentStep, i.CompletedAt)
	return err
}

// ListInProgress returns all in-progress instances for the tenant.
func (r *WorkflowRepo) ListInProgress(ctx context.Context, tx pgx.Tx) ([]*domain.WorkflowInstance, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,definition_id,asset_id,status,current_step,initiated_by,completed_at,created_at,updated_at
		FROM workflow_instances WHERE status='in_progress' ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.WorkflowInstance
	for rows.Next() {
		i, err := scanInstance(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, nil
}

// ListAll returns every instance for the tenant, newest first. An empty
// statusFilter returns all statuses; otherwise only matching ones.
func (r *WorkflowRepo) ListAll(ctx context.Context, tx pgx.Tx, statusFilter string) ([]*domain.WorkflowInstance, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,definition_id,asset_id,status,current_step,initiated_by,completed_at,created_at,updated_at
		FROM workflow_instances
		WHERE ($1 = '' OR status = $1)
		ORDER BY created_at DESC
	`, statusFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.WorkflowInstance
	for rows.Next() {
		i, err := scanInstance(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, nil
}

// ── Actions ─────────────────────────────────────────────────────────────────

func (r *WorkflowRepo) CreateAction(ctx context.Context, tx pgx.Tx, a *domain.WorkflowAction) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO workflow_actions (id,instance_id,tenant_id,step_index,action,acted_by,comment)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, a.ID, a.InstanceID, a.TenantID, a.StepIndex, string(a.Action), a.ActedBy, a.Comment)
	return err
}

func (r *WorkflowRepo) ListActions(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID) ([]*domain.WorkflowAction, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,instance_id,tenant_id,step_index,action,acted_by,comment,created_at
		FROM workflow_actions WHERE instance_id=$1 ORDER BY created_at ASC
	`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.WorkflowAction
	for rows.Next() {
		a := &domain.WorkflowAction{}
		var action string
		if err := rows.Scan(&a.ID, &a.InstanceID, &a.TenantID, &a.StepIndex,
			&action, &a.ActedBy, &a.Comment, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.Action = domain.WorkflowActionType(action)
		out = append(out, a)
	}
	return out, nil
}

// CountApprovals returns how many approve actions exist for an instance step.
func (r *WorkflowRepo) CountApprovals(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, stepIndex int) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM workflow_actions
		WHERE instance_id=$1 AND step_index=$2 AND action='approve'
	`, instanceID, stepIndex).Scan(&n)
	return n, err
}

// HasActed reports whether the user already approved/rejected this step
// (prevents one user satisfying a multi-approval requirement alone).
func (r *WorkflowRepo) HasActed(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, stepIndex int, userID uuid.UUID) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM workflow_actions
			WHERE instance_id=$1 AND step_index=$2 AND acted_by=$3 AND action IN ('approve','reject')
		)
	`, instanceID, stepIndex, userID).Scan(&exists)
	return exists, err
}

func scanInstance(row scannable) (*domain.WorkflowInstance, error) {
	i := &domain.WorkflowInstance{}
	var status string
	err := row.Scan(&i.ID, &i.TenantID, &i.DefinitionID, &i.AssetID, &status,
		&i.CurrentStep, &i.InitiatedBy, &i.CompletedAt, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan instance: %w", err)
	}
	i.Status = domain.WorkflowInstanceStatus(status)
	return i, nil
}
