package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/search"
)

// seedSearchCorpus uploads a small mixed-type corpus and returns the tenant/user.
func seedSearchCorpus(t *testing.T, suite *testSuite) (tenantID, userID uuid.UUID) {
	t.Helper()
	tenantID, userID = suite.seedTenant(t)
	ctx := context.Background()

	// Filenames double as the FTS search terms (weight A).
	suite.doUpload(t, ctx, tenantID, userID, "sunset-beach-photo.png", "image/png")
	suite.doUpload(t, ctx, tenantID, userID, "sunset-mountain-photo.png", "image/png")
	suite.doUpload(t, ctx, tenantID, userID, "corporate-report.pdf", "application/pdf")
	suite.doUpload(t, ctx, tenantID, userID, "promo-video.mp4", "video/mp4")
	return tenantID, userID
}

func TestSearchTextQuery(t *testing.T) {
	suite := newSuite(t)
	tenantID, _ := seedSearchCorpus(t, suite)
	ctx := context.Background()

	res, err := suite.searchSvc.Search(ctx, tenantID, search.Query{Q: "sunset"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) != 2 {
		t.Errorf("'sunset' hits: got %d want 2", len(res.Hits))
	}
	// Highlights should be present on a text query.
	for _, h := range res.Hits {
		if h.Highlights == nil {
			t.Error("expected highlight snippet on text-query hit")
		}
	}
}

func TestSearchTypeFilter(t *testing.T) {
	suite := newSuite(t)
	tenantID, _ := seedSearchCorpus(t, suite)
	ctx := context.Background()

	res, err := suite.searchSvc.Search(ctx, tenantID, search.Query{Type: "image"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) != 2 {
		t.Errorf("image hits: got %d want 2", len(res.Hits))
	}

	vid, _ := suite.searchSvc.Search(ctx, tenantID, search.Query{Type: "video"})
	if len(vid.Hits) != 1 {
		t.Errorf("video hits: got %d want 1", len(vid.Hits))
	}
}

func TestSearchFacetCounts(t *testing.T) {
	suite := newSuite(t)
	tenantID, _ := seedSearchCorpus(t, suite)
	ctx := context.Background()

	// No filter → facets reflect the whole corpus.
	res, err := suite.searchSvc.Search(ctx, tenantID, search.Query{})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if res.Facets.Type["image"] != 2 {
		t.Errorf("facet image: got %d want 2", res.Facets.Type["image"])
	}
	if res.Facets.Type["video"] != 1 {
		t.Errorf("facet video: got %d want 1", res.Facets.Type["video"])
	}
	if res.Facets.Type["document"] != 1 {
		t.Errorf("facet document: got %d want 1", res.Facets.Type["document"])
	}
}

func TestSearchTagFacetsAndFilter(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	a1 := suite.doUpload(t, ctx, tenantID, userID, "tagged-1.png", "image/png")
	a2 := suite.doUpload(t, ctx, tenantID, userID, "tagged-2.png", "image/png")
	suite.doUpload(t, ctx, tenantID, userID, "untagged.png", "image/png")

	// Tag a1 and a2 with "food"; a1 also with "ontario".
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, a1.Asset.ID, nil, []string{"food", "ontario"}); err != nil {
		t.Fatalf("attach a1: %v", err)
	}
	if _, err := suite.tagSvc.AttachToAsset(ctx, tenantID, a2.Asset.ID, nil, []string{"food"}); err != nil {
		t.Fatalf("attach a2: %v", err)
	}

	// Filter by tag "food" → 2 hits.
	res, err := suite.searchSvc.Search(ctx, tenantID, search.Query{Tags: []string{"food"}})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) != 2 {
		t.Errorf("food tag hits: got %d want 2", len(res.Hits))
	}
	if res.Facets.Tags["food"] != 2 {
		t.Errorf("food facet: got %d want 2", res.Facets.Tags["food"])
	}
	if res.Facets.Tags["ontario"] != 1 {
		t.Errorf("ontario facet: got %d want 1", res.Facets.Tags["ontario"])
	}

	// AND semantics: food + ontario → only a1.
	both, _ := suite.searchSvc.Search(ctx, tenantID, search.Query{Tags: []string{"food", "ontario"}})
	if len(both.Hits) != 1 {
		t.Errorf("food AND ontario: got %d want 1", len(both.Hits))
	}
}

func TestSearchTenantIsolation(t *testing.T) {
	suite := newSuite(t)
	tenantA, _ := seedSearchCorpus(t, suite)
	tenantB, _ := suite.seedTenant(t)
	ctx := context.Background()

	// Tenant B has no assets — searching "sunset" must return nothing.
	res, err := suite.searchSvc.Search(ctx, tenantB, search.Query{Q: "sunset"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res.Hits) != 0 {
		t.Errorf("tenant B should see 0 hits, got %d", len(res.Hits))
	}

	// Tenant A still sees its own.
	resA, _ := suite.searchSvc.Search(ctx, tenantA, search.Query{Q: "sunset"})
	if len(resA.Hits) != 2 {
		t.Errorf("tenant A: got %d want 2", len(resA.Hits))
	}
}
