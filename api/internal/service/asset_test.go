package service_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/email"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
	"github.com/beaverdam/beaverdam/internal/testutil"
)

// ── Shared 1×1 PNG ────────────────────────────────────────────────────────────

// minimalPNG is a valid 1×1 transparent PNG used as test file content.
var minimalPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
	0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
	0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
	0x00, 0x00, 0x02, 0x00, 0x01, 0xe2, 0x21, 0xbc,
	0x33, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
	0x44, 0xae, 0x42, 0x60, 0x82,
}

// ── Test harness ──────────────────────────────────────────────────────────────

// testSuite holds all services sharing the same DB + Azurite instance.
// Using a shared pool ensures auth-seeded tenants are visible to the asset service.
type testSuite struct {
	db          *repository.DB
	authSvc     *service.AuthService
	assetSvc    *service.AssetService
	collSvc     *service.CollectionService
	tagSvc      *service.TagService
	commentSvc  *service.CommentService
	searchSvc   *service.SearchService
	workflowSvc *service.WorkflowService
	notifSvc    *service.NotificationService
	shareSvc    *service.ShareLinkService
	queue       *queue.MemoryQueue
}

func newSuite(t *testing.T) *testSuite {
	t.Helper()
	pool := testutil.SetupDB(t)
	stor := testutil.SetupAzurite(t)
	q := queue.NewMemoryQueue()
	db := repository.NewDB(pool)
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	return &testSuite{
		db:          db,
		authSvc:     service.NewAuthService(db, jwt, email.NewLogSender(), "https://app.test"),
		assetSvc:    service.NewAssetService(db, stor, q),
		collSvc:     service.NewCollectionService(db, stor),
		tagSvc:      service.NewTagService(db),
		commentSvc:  service.NewCommentService(db),
		searchSvc:   service.NewPostgresSearchService(db, stor),
		workflowSvc: service.NewWorkflowService(db),
		notifSvc:    service.NewNotificationService(db),
		shareSvc:    service.NewShareLinkService(db, stor, "https://app.test"),
		queue:       q,
	}
}

// addUser creates a user and grants them the named role in the tenant.
func (s *testSuite) addUser(t *testing.T, tenantID uuid.UUID, roleName string) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	userID := uuid.New()
	email := fmt.Sprintf("u-%s@test.com", uuid.NewString()[:8])

	userRepo := repository.NewUserRepo()
	roleRepo := repository.NewRoleRepo()
	memberRepo := repository.NewMembershipRepo()

	// Users are global (no RLS) — create outside tenant context.
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		return userRepo.Create(ctx, tx, &domain.User{
			ID:           userID,
			Email:        email,
			DisplayName:  "Extra User",
			AuthProvider: domain.AuthProviderLocal,
			IsActive:     true,
		})
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		roleID, err := roleRepo.GetIDByName(ctx, tx, tenantID, roleName)
		if err != nil {
			return err
		}
		return memberRepo.Create(ctx, tx, &domain.TenantMembership{
			ID:       uuid.New(),
			TenantID: tenantID,
			UserID:   userID,
			RoleID:   roleID,
			IsActive: true,
		})
	})
	if err != nil {
		t.Fatalf("add membership (%s): %v", roleName, err)
	}
	return userID
}

// seedTenant registers a fresh tenant+user pair and returns their IDs.
func (s *testSuite) seedTenant(t *testing.T) (tenantID, userID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	email := fmt.Sprintf("user-%s@test.com", uuid.NewString()[:8])
	tokens, err := s.authSvc.Register(ctx, email, "password123", "Test User", "Org-"+uuid.NewString()[:6])
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	claims, err := jwt.Parse(tokens.AccessToken)
	if err != nil {
		t.Fatalf("parse claims: %v", err)
	}
	return claims.TenantID, claims.UserID
}

// putBlob sends the body directly to the pre-signed SAS URL and returns the HTTP status.
func putBlob(t *testing.T, sasURL string, body []byte, contentType string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPut, sasURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-ms-blob-type", "BlockBlob")
	req.ContentLength = int64(len(body))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT blob: %v", err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

// doUpload is a convenience wrapper: request URL → PUT to Azurite → confirm.
func (s *testSuite) doUpload(t *testing.T, ctx context.Context, tenantID, userID uuid.UUID, filename, ct string) *service.ConfirmUploadResult {
	t.Helper()
	req := service.UploadURLRequest{
		Filename:      filename,
		ContentType:   ct,
		FileSizeBytes: int64(len(minimalPNG)),
	}
	urlResp, err := s.assetSvc.RequestUploadURL(ctx, tenantID, userID, req)
	if err != nil {
		t.Fatalf("RequestUploadURL: %v", err)
	}
	if status := putBlob(t, urlResp.UploadURL, minimalPNG, ct); status != http.StatusCreated {
		t.Fatalf("PUT blob returned %d; want 201", status)
	}
	result, err := s.assetSvc.ConfirmUpload(ctx, tenantID, userID, urlResp.AssetID)
	if err != nil {
		t.Fatalf("ConfirmUpload: %v", err)
	}
	return result
}

// ── Upload flow ───────────────────────────────────────────────────────────────

func TestUploadFlow(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	result := suite.doUpload(t, ctx, tenantID, userID, "photo.png", "image/png")

	if result.Asset.Checksum == nil || *result.Asset.Checksum == "" {
		t.Error("checksum not set after confirm")
	}
	if result.Asset.Width == nil || *result.Asset.Width != 1 {
		t.Errorf("width: got %v want 1", result.Asset.Width)
	}
	if result.Asset.Height == nil || *result.Asset.Height != 1 {
		t.Errorf("height: got %v want 1", result.Asset.Height)
	}
	if result.Asset.Status != "processing" {
		t.Errorf("status: got %s want processing", result.Asset.Status)
	}

	events := suite.queue.Drain()
	if len(events) == 0 || events[0].Topic != queue.TopicAssetUploaded {
		t.Errorf("expected asset.uploaded event, got %v", events)
	}
}

// ── Duplicate detection ───────────────────────────────────────────────────────

func TestDuplicateDetection(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	first := suite.doUpload(t, ctx, tenantID, userID, "orig.png", "image/png")
	if first.DuplicateOf != nil {
		t.Error("first upload should not flag a duplicate")
	}

	second := suite.doUpload(t, ctx, tenantID, userID, "copy.png", "image/png")
	if second.DuplicateOf == nil {
		t.Error("second upload of same file should detect a duplicate")
	}
	if *second.DuplicateOf != first.Asset.ID {
		t.Errorf("duplicate_of %v; want %v", *second.DuplicateOf, first.Asset.ID)
	}

	// Different tenant — same checksum but different tenant should NOT flag duplicate.
	otherTenant, otherUser := suite.seedTenant(t)
	third := suite.doUpload(t, ctx, otherTenant, otherUser, "not-a-dupe.png", "image/png")
	if third.DuplicateOf != nil {
		t.Error("same file in a different tenant should not flag a duplicate (RLS isolation)")
	}
}

// ── Quota enforcement ─────────────────────────────────────────────────────────

func TestQuotaEnforcement(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	_, err := suite.assetSvc.RequestUploadURL(ctx, tenantID, userID, service.UploadURLRequest{
		Filename:      "toobig.mp4",
		ContentType:   "video/mp4",
		FileSizeBytes: 100 << 30, // 100 GB — exceeds 5 GB limit
	})
	if !isError(err, service.ErrQuotaExceeded) {
		t.Errorf("expected ErrQuotaExceeded, got %v", err)
	}
}

// ── Unsupported MIME ──────────────────────────────────────────────────────────

func TestUnsupportedMIME(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	_, err := suite.assetSvc.RequestUploadURL(ctx, tenantID, userID, service.UploadURLRequest{
		Filename:      "evil.exe",
		ContentType:   "application/x-msdownload",
		FileSizeBytes: 1024,
	})
	if !isError(err, service.ErrUnsupportedMIME) {
		t.Errorf("expected ErrUnsupportedMIME, got %v", err)
	}
}

// ── Versioning ────────────────────────────────────────────────────────────────

func TestVersioningAndRestore(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	// v1: initial upload.
	v1 := suite.doUpload(t, ctx, tenantID, userID, "doc.png", "image/png")
	assetID := v1.Asset.ID

	// v2: new version.
	v2URLResp, err := suite.assetSvc.RequestVersionUploadURL(ctx, tenantID, userID, assetID, service.UploadURLRequest{
		Filename:      "doc-v2.png",
		ContentType:   "image/png",
		FileSizeBytes: int64(len(minimalPNG)),
	})
	if err != nil {
		t.Fatalf("RequestVersionUploadURL: %v", err)
	}
	if status := putBlob(t, v2URLResp.UploadURL, minimalPNG, "image/png"); status != http.StatusCreated {
		t.Fatalf("v2 PUT: %d", status)
	}
	ver2, err := suite.assetSvc.ConfirmVersionUpload(ctx, tenantID, userID, assetID, v2URLResp.BlobPath, "second draft")
	if err != nil {
		t.Fatalf("ConfirmVersionUpload: %v", err)
	}
	if ver2.VersionNumber != 2 {
		t.Errorf("version number: got %d want 2", ver2.VersionNumber)
	}

	// List: should have 2 versions.
	versions, err := suite.assetSvc.ListVersions(ctx, tenantID, assetID)
	if err != nil {
		t.Fatalf("ListVersions: %v", err)
	}
	if len(versions) != 2 {
		t.Errorf("version count: got %d want 2", len(versions))
	}

	// Restore v1 → creates v3.
	restored, err := suite.assetSvc.RestoreVersion(ctx, tenantID, userID, assetID, 1)
	if err != nil {
		t.Fatalf("RestoreVersion: %v", err)
	}
	if restored.VersionNumber != 3 {
		t.Errorf("restored version number: got %d want 3", restored.VersionNumber)
	}
}

// ── Cursor pagination ─────────────────────────────────────────────────────────

func TestCursorPagination(t *testing.T) {
	suite := newSuite(t)
	tenantID, userID := suite.seedTenant(t)
	ctx := context.Background()

	const total = 5
	for i := range total {
		suite.doUpload(t, ctx, tenantID, userID,
			fmt.Sprintf("page-%d.png", i), "image/png")
	}

	page1, err := suite.assetSvc.ListAssets(ctx, tenantID, repository.AssetFilter{}, "", 3)
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	if len(page1.Assets) != 3 {
		t.Errorf("page1 count: got %d want 3", len(page1.Assets))
	}
	if !page1.HasMore {
		t.Error("page1.HasMore should be true")
	}

	page2, err := suite.assetSvc.ListAssets(ctx, tenantID, repository.AssetFilter{}, page1.NextCursor, 3)
	if err != nil {
		t.Fatalf("page2: %v", err)
	}
	if len(page2.Assets) != 2 {
		t.Errorf("page2 count: got %d want 2", len(page2.Assets))
	}
	if page2.HasMore {
		t.Error("page2.HasMore should be false")
	}

	// No overlap between pages.
	seen := make(map[uuid.UUID]bool)
	for _, a := range page1.Assets {
		seen[a.ID] = true
	}
	for _, a := range page2.Assets {
		if seen[a.ID] {
			t.Errorf("asset %s appeared on both pages", a.ID)
		}
	}
}

// ── Permission checks ─────────────────────────────────────────────────────────

// Permission enforcement is handled by middleware.RequirePermission which reads
// the permissions slice from the JWT claims. We verify here that the JWT service
// correctly embeds the permissions that control access.
func TestPermissionChecks(t *testing.T) {
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)

	tests := []struct {
		name     string
		perms    []string
		required string
		allowed  bool
	}{
		{"viewer cannot upload", []string{"asset:view", "asset:download"}, "asset:upload", false},
		{"viewer can view", []string{"asset:view", "asset:download"}, "asset:view", true},
		{"editor can upload", []string{"asset:view", "asset:upload", "asset:edit"}, "asset:upload", true},
		{"editor can delete", []string{"asset:view", "asset:upload", "asset:edit", "asset:delete"}, "asset:delete", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, _ := jwt.Generate(&service.Claims{
				UserID:      uuid.New(),
				TenantID:    uuid.New(),
				Permissions: tc.perms,
			})
			parsed, _ := jwt.Parse(raw)

			has := false
			for _, p := range parsed.Permissions {
				if p == tc.required {
					has = true
					break
				}
			}
			if has != tc.allowed {
				t.Errorf("permission %q: has=%v want %v", tc.required, has, tc.allowed)
			}
		})
	}
}
