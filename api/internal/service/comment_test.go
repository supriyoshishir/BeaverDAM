package service_test

import (
	"context"
	"testing"

	"github.com/beaverdam/beaverdam/internal/service"
)

func TestCommentThreading(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "doc.png", "image/png")
	assetID := asset.Asset.ID

	// Two top-level comments.
	top1, err := suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "First"}, false)
	if err != nil {
		t.Fatalf("create top1: %v", err)
	}
	_, err = suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "Second"}, false)
	if err != nil {
		t.Fatalf("create top2: %v", err)
	}

	// Two replies to the first.
	_, err = suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "Reply A", ParentID: &top1.ID}, false)
	if err != nil {
		t.Fatalf("reply A: %v", err)
	}
	_, err = suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "Reply B", ParentID: &top1.ID}, false)
	if err != nil {
		t.Fatalf("reply B: %v", err)
	}

	threads, err := suite.commentSvc.List(ctx, tenantID, assetID, false)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(threads) != 2 {
		t.Fatalf("top-level count: got %d want 2", len(threads))
	}

	// Find top1 and check it has 2 replies.
	var node *service.CommentNode
	for _, n := range threads {
		if n.ID == top1.ID {
			node = n
		}
	}
	if node == nil {
		t.Fatal("top1 not found")
	}
	if len(node.Replies) != 2 {
		t.Errorf("top1 replies: got %d want 2", len(node.Replies))
	}
}

func TestCommentInternalExternalVisibility(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "shared.png", "image/png")
	assetID := asset.Asset.ID

	// One internal, one external (public) comment.
	_, err := suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "internal note", IsInternal: true}, false)
	if err != nil {
		t.Fatalf("internal: %v", err)
	}
	_, err = suite.commentSvc.Create(ctx, tenantID, assetID, userID,
		service.CreateCommentInput{Body: "public comment", IsInternal: false}, false)
	if err != nil {
		t.Fatalf("public: %v", err)
	}

	// Internal staff view: sees both.
	staffView, _ := suite.commentSvc.List(ctx, tenantID, assetID, false)
	if len(staffView) != 2 {
		t.Errorf("staff view: got %d want 2", len(staffView))
	}

	// External view: sees only the public one.
	extView, _ := suite.commentSvc.List(ctx, tenantID, assetID, true)
	if len(extView) != 1 {
		t.Fatalf("external view: got %d want 1", len(extView))
	}
	if extView[0].Body != "public comment" {
		t.Errorf("external sees wrong comment: %q", extView[0].Body)
	}
}

func TestCommentExternalCannotCreateInternal(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "ext.png", "image/png")

	// External user requests is_internal=true; service must force it to false.
	c, err := suite.commentSvc.Create(ctx, tenantID, asset.Asset.ID, userID,
		service.CreateCommentInput{Body: "sneaky", IsInternal: true}, true)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if c.IsInternal {
		t.Error("external user's comment must be forced to is_internal=false")
	}
}

func TestCommentOwnershipEnforcement(t *testing.T) {
	suite := newSuite(t)
	tenantID, ownerID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, ownerID, "own.png", "image/png")
	c, err := suite.commentSvc.Create(ctx, tenantID, asset.Asset.ID, ownerID,
		service.CreateCommentInput{Body: "mine"}, false)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// A different user (not the author) without delete permission cannot delete.
	_, strangerID := suite.seedTenant(t) // different user
	err = suite.commentSvc.Delete(ctx, tenantID, c.ID, strangerID, false)
	if err == nil {
		t.Error("non-owner without permission should not be able to delete")
	}

	// The owner can delete their own comment.
	if err := suite.commentSvc.Delete(ctx, tenantID, c.ID, ownerID, false); err != nil {
		t.Errorf("owner delete failed: %v", err)
	}
}
