package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/service"
)

func TestCollectionTreeNesting(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	// Build a tree:
	//   Root A
	//     ├── Child A1
	//     └── Child A2
	//           └── Grandchild A2a
	//   Root B
	rootA, err := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Root A"})
	if err != nil {
		t.Fatalf("create Root A: %v", err)
	}
	a1, err := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Child A1", ParentID: &rootA.ID})
	if err != nil {
		t.Fatalf("create A1: %v", err)
	}
	a2, err := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Child A2", ParentID: &rootA.ID})
	if err != nil {
		t.Fatalf("create A2: %v", err)
	}
	_, err = suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Grandchild A2a", ParentID: &a2.ID})
	if err != nil {
		t.Fatalf("create A2a: %v", err)
	}
	_, err = suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Root B"})
	if err != nil {
		t.Fatalf("create Root B: %v", err)
	}

	// Nested list: expect 2 roots.
	tree, err := suite.collSvc.List(ctx, tenantID, true)
	if err != nil {
		t.Fatalf("nested list: %v", err)
	}
	if len(tree) != 2 {
		t.Fatalf("root count: got %d want 2", len(tree))
	}

	// Find Root A in the tree and verify its children.
	var nodeA *service.CollectionNode
	for _, n := range tree {
		if n.ID == rootA.ID {
			nodeA = n
		}
	}
	if nodeA == nil {
		t.Fatal("Root A not found among roots")
	}
	if len(nodeA.Children) != 2 {
		t.Errorf("Root A children: got %d want 2", len(nodeA.Children))
	}

	// Verify the grandchild is nested under A2.
	var nodeA2 *service.CollectionNode
	for _, c := range nodeA.Children {
		if c.ID == a2.ID {
			nodeA2 = c
		}
	}
	if nodeA2 == nil {
		t.Fatal("A2 not found under Root A")
	}
	if len(nodeA2.Children) != 1 {
		t.Errorf("A2 children: got %d want 1", len(nodeA2.Children))
	}

	// Flat list: expect all 5.
	flat, err := suite.collSvc.List(ctx, tenantID, false)
	if err != nil {
		t.Fatalf("flat list: %v", err)
	}
	if len(flat) != 5 {
		t.Errorf("flat count: got %d want 5", len(flat))
	}

	_ = a1
}

func TestCollectionSlugDeduplication(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	c1, _ := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "My Photos"})
	c2, _ := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "My Photos"})

	if c1.Slug != "my-photos" {
		t.Errorf("c1 slug: got %q want my-photos", c1.Slug)
	}
	if c2.Slug == c1.Slug {
		t.Errorf("c2 slug should differ from c1; both are %q", c2.Slug)
	}
}

func TestCollectionAssetMembership(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	coll, _ := suite.collSvc.Create(ctx, tenantID, userID, service.CreateCollectionInput{Name: "Gallery"})

	a1 := suite.doUpload(t, ctx, tenantID, userID, "a1.png", "image/png")
	a2 := suite.doUpload(t, ctx, tenantID, userID, "a2.png", "image/png")

	if err := suite.collSvc.AddAssets(ctx, tenantID, coll.ID, []uuid.UUID{a1.Asset.ID, a2.Asset.ID}, 0); err != nil {
		t.Fatalf("AddAssets: %v", err)
	}

	node, err := suite.collSvc.Get(ctx, tenantID, coll.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if node.AssetCount != 2 {
		t.Errorf("asset count: got %d want 2", node.AssetCount)
	}

	// Remove one — count drops to 1; asset itself still exists.
	if err := suite.collSvc.RemoveAssets(ctx, tenantID, coll.ID, []uuid.UUID{a1.Asset.ID}); err != nil {
		t.Fatalf("RemoveAssets: %v", err)
	}
	node, _ = suite.collSvc.Get(ctx, tenantID, coll.ID)
	if node.AssetCount != 1 {
		t.Errorf("asset count after remove: got %d want 1", node.AssetCount)
	}

	// Deleting the collection must not delete the assets.
	if err := suite.collSvc.Delete(ctx, tenantID, coll.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := suite.assetSvc.GetAssetDetail(ctx, tenantID, a2.Asset.ID); err != nil {
		t.Errorf("asset should still exist after collection delete: %v", err)
	}
}
