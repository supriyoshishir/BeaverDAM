package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/service"
)

// threeStepDef builds a 3-step approval workflow: admin → admin → owner.
func threeStepDef() []domain.WorkflowStepDef {
	return []domain.WorkflowStepDef{
		{Name: "Manager Review", Type: "approval", AssigneeRole: "admin", RequiredApprovals: 1, AutoAdvance: true},
		{Name: "Legal Review", Type: "approval", AssigneeRole: "admin", RequiredApprovals: 1, AutoAdvance: true},
		{Name: "Final Sign-off", Type: "approval", AssigneeRole: "owner", RequiredApprovals: 1, AutoAdvance: true},
	}
}

func TestWorkflowApproveThroughAllSteps(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	adminID := suite.addUser(t, tenantID, "admin")
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "doc.png", "image/png")

	def, err := suite.workflowSvc.CreateDefinition(ctx, tenantID, ownerID, "Standard", nil, threeStepDef())
	if err != nil {
		t.Fatalf("create definition: %v", err)
	}

	inst, err := suite.workflowSvc.Start(ctx, tenantID, ownerID, asset.Asset.ID, def.ID)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if inst.Status != domain.WorkflowStatusInProgress || inst.CurrentStep != 0 {
		t.Fatalf("after start: status=%s step=%d", inst.Status, inst.CurrentStep)
	}

	// Step 0 (admin) approves → advances to step 1.
	inst, err = suite.workflowSvc.Action(ctx, tenantID, adminID, inst.ID, domain.WorkflowActionApprove, nil)
	if err != nil {
		t.Fatalf("approve step 0: %v", err)
	}
	if inst.CurrentStep != 1 {
		t.Errorf("after step 0: current_step=%d want 1", inst.CurrentStep)
	}

	// Step 1 (admin) approves → advances to step 2.
	inst, err = suite.workflowSvc.Action(ctx, tenantID, adminID, inst.ID, domain.WorkflowActionApprove, nil)
	if err != nil {
		t.Fatalf("approve step 1: %v", err)
	}
	if inst.CurrentStep != 2 {
		t.Errorf("after step 1: current_step=%d want 2", inst.CurrentStep)
	}

	// Step 2 (owner) approves → workflow approved.
	inst, err = suite.workflowSvc.Action(ctx, tenantID, ownerID, inst.ID, domain.WorkflowActionApprove, nil)
	if err != nil {
		t.Fatalf("approve step 2: %v", err)
	}
	if inst.Status != domain.WorkflowStatusApproved {
		t.Errorf("final status=%s want approved", inst.Status)
	}
	if inst.CompletedAt == nil {
		t.Error("completed_at should be set on approval")
	}
}

func TestWorkflowRejectAtStepTwo(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	adminID := suite.addUser(t, tenantID, "admin")
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "doc.png", "image/png")
	def, _ := suite.workflowSvc.CreateDefinition(ctx, tenantID, ownerID, "Standard", nil, threeStepDef())
	inst, _ := suite.workflowSvc.Start(ctx, tenantID, ownerID, asset.Asset.ID, def.ID)

	// Approve step 0 → advance to step 1.
	inst, err := suite.workflowSvc.Action(ctx, tenantID, adminID, inst.ID, domain.WorkflowActionApprove, nil)
	if err != nil {
		t.Fatalf("approve step 0: %v", err)
	}

	// Reject at step 1.
	note := "does not meet legal requirements"
	inst, err = suite.workflowSvc.Action(ctx, tenantID, adminID, inst.ID, domain.WorkflowActionReject, &note)
	if err != nil {
		t.Fatalf("reject step 1: %v", err)
	}
	if inst.Status != domain.WorkflowStatusRejected {
		t.Errorf("status=%s want rejected", inst.Status)
	}

	// Further actions on a completed workflow are rejected.
	_, err = suite.workflowSvc.Action(ctx, tenantID, ownerID, inst.ID, domain.WorkflowActionApprove, nil)
	if err == nil {
		t.Error("expected error acting on a rejected workflow")
	}
}

func TestWorkflowNonAssigneeCannotApprove(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	viewerID := suite.addUser(t, tenantID, "viewer")
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "doc.png", "image/png")
	// Step 0 requires the "admin" role; a viewer is not eligible.
	def, _ := suite.workflowSvc.CreateDefinition(ctx, tenantID, ownerID, "Standard", nil, threeStepDef())
	inst, _ := suite.workflowSvc.Start(ctx, tenantID, ownerID, asset.Asset.ID, def.ID)

	_, err := suite.workflowSvc.Action(ctx, tenantID, viewerID, inst.ID, domain.WorkflowActionApprove, nil)
	if !isError(err, service.ErrNotAssignee) {
		t.Errorf("expected ErrNotAssignee, got %v", err)
	}
}

func TestWorkflowAssigneeByUserList(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	specificUser := suite.addUser(t, tenantID, "viewer") // role wouldn't qualify
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "doc.png", "image/png")

	// Single step assigned to a specific user (not by role).
	steps := []domain.WorkflowStepDef{
		{Name: "Specific Approver", Type: "approval", AssigneeUsers: []uuid.UUID{specificUser}, RequiredApprovals: 1},
	}
	def, _ := suite.workflowSvc.CreateDefinition(ctx, tenantID, ownerID, "Direct", nil, steps)
	inst, _ := suite.workflowSvc.Start(ctx, tenantID, ownerID, asset.Asset.ID, def.ID)

	inst, err := suite.workflowSvc.Action(ctx, tenantID, specificUser, inst.ID, domain.WorkflowActionApprove, nil)
	if err != nil {
		t.Fatalf("specific-user approve: %v", err)
	}
	if inst.Status != domain.WorkflowStatusApproved {
		t.Errorf("status=%s want approved", inst.Status)
	}
}

func TestWorkflowInboxAndNotifications(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	adminID := suite.addUser(t, tenantID, "admin")
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "doc.png", "image/png")
	def, _ := suite.workflowSvc.CreateDefinition(ctx, tenantID, ownerID, "Standard", nil, threeStepDef())
	_, _ = suite.workflowSvc.Start(ctx, tenantID, ownerID, asset.Asset.ID, def.ID)

	// The admin is an assignee of step 0 → should appear in their inbox.
	inbox, err := suite.workflowSvc.Inbox(ctx, tenantID, adminID)
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1 {
		t.Errorf("admin inbox: got %d want 1", len(inbox))
	}

	// The admin should also have a workflow_assigned notification.
	page, err := suite.notifSvc.List(ctx, tenantID, adminID, true, 25, 0)
	if err != nil {
		t.Fatalf("notifications: %v", err)
	}
	if page.UnreadCount < 1 {
		t.Errorf("expected >=1 unread notification, got %d", page.UnreadCount)
	}

	// The owner (not a step-0 assignee) should have an empty inbox.
	ownerInbox, _ := suite.workflowSvc.Inbox(ctx, tenantID, ownerID)
	if len(ownerInbox) != 0 {
		t.Errorf("owner inbox: got %d want 0", len(ownerInbox))
	}
}
