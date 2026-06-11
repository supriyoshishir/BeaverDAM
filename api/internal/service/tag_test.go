package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestTagAutocompleteAndUsageCounts(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	// Create some tags.
	food, _ := suite.tagSvc.Create(ctx, tenantID, "food", "subject")
	_, _ = suite.tagSvc.Create(ctx, tenantID, "football", "subject")
	_, _ = suite.tagSvc.Create(ctx, tenantID, "ontario", "location")

	// Attach "food" to two assets to give it a usage count of 2.
	a1 := suite.doUpload(t, ctx, tenantID, userID, "f1.png", "image/png")
	a2 := suite.doUpload(t, ctx, tenantID, userID, "f2.png", "image/png")
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, a1.Asset.ID, []uuid.UUID{food.ID}, nil); err != nil {
		t.Fatalf("attach a1: %v", err)
	}
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, a2.Asset.ID, []uuid.UUID{food.ID}, nil); err != nil {
		t.Fatalf("attach a2: %v", err)
	}

	// Autocomplete on "foo" → matches food + football.
	results, err := suite.tagSvc.List(ctx, tenantID, "", "foo")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("autocomplete 'foo': got %d want 2", len(results))
	}

	// Usage count for "food" should be 2, and it should sort first (highest usage).
	if results[0].Name != "food" {
		t.Errorf("expected 'food' first (highest usage), got %q", results[0].Name)
	}
	if results[0].UsageCount != 2 {
		t.Errorf("food usage: got %d want 2", results[0].UsageCount)
	}

	// Category filter.
	locTags, err := suite.tagSvc.List(ctx, tenantID, "location", "")
	if err != nil {
		t.Fatalf("category list: %v", err)
	}
	if len(locTags) != 1 || locTags[0].Name != "ontario" {
		t.Errorf("location filter: got %v", locTags)
	}
}

func TestTagNewTagsCreatedOnAttach(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "x.png", "image/png")

	// Attach free-text tags that don't exist yet.
	tags, err := suite.tagSvc.AttachToAsset(ctx, tenantID, asset.Asset.ID, nil, []string{"sunset", "beach"})
	if err != nil {
		t.Fatalf("attach new tags: %v", err)
	}
	if len(tags) != 2 {
		t.Errorf("asset tags: got %d want 2", len(tags))
	}

	// The new tags should now appear in the tenant's tag list.
	all, _ := suite.tagSvc.List(ctx, tenantID, "", "")
	if len(all) != 2 {
		t.Errorf("tenant tag count: got %d want 2", len(all))
	}

	// Re-attaching the same free-text tag should not create a duplicate.
	asset2 := suite.doUpload(t, ctx, tenantID, userID, "y.png", "image/png")
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, asset2.Asset.ID, nil, []string{"sunset"}); err != nil {
		t.Fatalf("re-attach: %v", err)
	}
	all, _ = suite.tagSvc.List(ctx, tenantID, "", "")
	if len(all) != 2 {
		t.Errorf("tenant tag count after re-attach: got %d want 2 (no dupes)", len(all))
	}
}

func TestTagDeleteRemovesFromAssets(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	tag, _ := suite.tagSvc.Create(ctx, tenantID, "temporary", "")
	asset := suite.doUpload(t, ctx, tenantID, userID, "z.png", "image/png")
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, asset.Asset.ID, []uuid.UUID{tag.ID}, nil); err != nil {
		t.Fatalf("attach: %v", err)
	}

	if err := suite.tagSvc.Delete(ctx, tenantID, tag.ID); err != nil {
		t.Fatalf("delete tag: %v", err)
	}

	// Tag is gone from the tenant list (the asset_tags link cascade-deleted).
	all, _ := suite.tagSvc.List(ctx, tenantID, "", "")
	if len(all) != 0 {
		t.Errorf("expected 0 tags after delete, got %d", len(all))
	}
}
