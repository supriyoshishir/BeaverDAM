package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/beaverdam/beaverdam/internal/service"
)

func TestShareLinkCreateAndAccess(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "shared.png", "image/png")

	res, err := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:     &asset.Asset.ID,
		Permissions: []string{"view", "download"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if res.Link.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if res.URL == "" || res.URL[len(res.URL)-len(res.Link.Token):] != res.Link.Token {
		t.Errorf("url should end with token: %s", res.URL)
	}

	// Public access returns the asset with a download URL (download permitted).
	assets, err := suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "", "1.2.3.4", "test-agent")
	if err != nil {
		t.Fatalf("get shared assets: %v", err)
	}
	if len(assets) != 1 {
		t.Fatalf("shared assets: got %d want 1", len(assets))
	}
	if assets[0].DownloadURL == "" {
		t.Error("expected a download URL when permission includes download")
	}
}

func TestShareLinkViewOnlyHasNoDownloadURL(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "viewonly.png", "image/png")
	res, _ := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:     &asset.Asset.ID,
		Permissions: []string{"view"},
	})

	assets, err := suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "", "1.2.3.4", "")
	if err != nil {
		t.Fatalf("get shared assets: %v", err)
	}
	if assets[0].DownloadURL != "" {
		t.Error("view-only link must not expose a download URL")
	}
	if assets[0].ViewURL == "" {
		t.Error("view-only link should still expose a view URL")
	}
}

func TestShareLinkExpiryEnforced(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "expiring.png", "image/png")
	past := time.Now().Add(-time.Hour)
	res, _ := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:     &asset.Asset.ID,
		Permissions: []string{"view"},
		ExpiresAt:   &past,
	})

	_, err := suite.shareSvc.ResolveMeta(ctx, res.Link.Token)
	if !isError(err, service.ErrShareExpired) {
		t.Errorf("expected ErrShareExpired, got %v", err)
	}
}

func TestShareLinkPasswordFlow(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "secret.png", "image/png")
	res, _ := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:     &asset.Asset.ID,
		Permissions: []string{"view", "download"},
		Password:    "s3cret",
	})

	// Meta indicates a password is required.
	meta, err := suite.shareSvc.ResolveMeta(ctx, res.Link.Token)
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	if !meta.NeedsPassword {
		t.Error("expected needs_password=true")
	}

	// Accessing without a password fails.
	_, err = suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "", "1.2.3.4", "")
	if !isError(err, service.ErrSharePasswordReq) {
		t.Errorf("expected ErrSharePasswordReq, got %v", err)
	}

	// Wrong password fails.
	if err := suite.shareSvc.VerifyPassword(ctx, res.Link.Token, "wrong"); !isError(err, service.ErrSharePasswordBad) {
		t.Errorf("expected ErrSharePasswordBad, got %v", err)
	}

	// Correct password succeeds.
	if err := suite.shareSvc.VerifyPassword(ctx, res.Link.Token, "s3cret"); err != nil {
		t.Errorf("correct password should verify: %v", err)
	}
	assets, err := suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "s3cret", "1.2.3.4", "")
	if err != nil {
		t.Fatalf("access with password: %v", err)
	}
	if len(assets) != 1 {
		t.Errorf("expected 1 asset, got %d", len(assets))
	}
}

func TestShareLinkMaxDownloadsEnforced(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "limited.png", "image/png")
	max := 2
	res, _ := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:      &asset.Asset.ID,
		Permissions:  []string{"view", "download"},
		MaxDownloads: &max,
	})

	for i := 0; i < max; i++ {
		if _, err := suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "", "1.2.3.4", ""); err != nil {
			t.Fatalf("download %d: %v", i+1, err)
		}
	}
	// The next download exceeds the limit.
	_, err := suite.shareSvc.GetSharedAssets(ctx, res.Link.Token, "", "1.2.3.4", "")
	if !isError(err, service.ErrShareExhausted) {
		t.Errorf("expected ErrShareExhausted after %d downloads, got %v", max, err)
	}
}

func TestShareLinkDeactivatedReturnsNotFound(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	asset := suite.doUpload(t, ctx, tenantID, userID, "revoked.png", "image/png")
	res, _ := suite.shareSvc.Create(ctx, tenantID, userID, service.CreateShareLinkInput{
		AssetID:     &asset.Asset.ID,
		Permissions: []string{"view"},
	})

	if err := suite.shareSvc.Deactivate(ctx, tenantID, res.Link.ID); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	_, err := suite.shareSvc.ResolveMeta(ctx, res.Link.Token)
	if !isError(err, service.ErrShareNotFound) {
		t.Errorf("expected ErrShareNotFound for deactivated link, got %v", err)
	}
}
