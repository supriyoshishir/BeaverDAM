package worker_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/ai"
	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/imaging"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/scan"
	"github.com/beaverdam/beaverdam/internal/search"
	"github.com/beaverdam/beaverdam/internal/service"
	"github.com/beaverdam/beaverdam/internal/storage"
	"github.com/beaverdam/beaverdam/internal/testutil"
	"github.com/beaverdam/beaverdam/internal/worker"
)

// ── Harness ───────────────────────────────────────────────────────────────────

type harness struct {
	db        *repository.DB
	stor      storage.Storage
	pipeline  *worker.Pipeline
	assetRepo *repository.AssetRepo
	tagRepo   *repository.TagRepo
}

func newHarness(t *testing.T, vision ai.VisionService, scanner scan.Scanner) *harness {
	t.Helper()
	pool := testutil.SetupDB(t)
	stor := testutil.SetupAzurite(t)
	db := repository.NewDB(pool)

	proc, err := imaging.NewProcessor()
	if err != nil {
		t.Fatalf("imaging processor: %v", err)
	}

	pipeline := worker.NewPipeline(worker.Deps{
		DB:      db,
		Storage: stor,
		Imaging: proc,
		Vision:  vision,
		Scanner: scanner,
		Search:  search.NewPostgres(db),
		Health:  worker.NewHealth(),
	})

	return &harness{
		db:        db,
		stor:      stor,
		pipeline:  pipeline,
		assetRepo: repository.NewAssetRepo(),
		tagRepo:   repository.NewTagRepo(),
	}
}

// seedTenant registers a tenant+user via the auth service and returns their IDs.
func (h *harness) seedTenant(t *testing.T) (tenantID, userID uuid.UUID) {
	t.Helper()
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	authSvc := service.NewAuthService(h.db, jwt, nil, "http://localhost:3000")
	email := "wk-" + uuid.NewString()[:8] + "@test.com"
	tokens, err := authSvc.Register(context.Background(), email, "password123", "WK", "Org-"+uuid.NewString()[:6])
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	claims, err := jwt.Parse(tokens.AccessToken)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return claims.TenantID, claims.UserID
}

// seedAsset uploads a blob and creates a processing asset record. Returns the payload.
func (h *harness) seedAsset(t *testing.T, tenantID, userID uuid.UUID, pngData []byte) queue.AssetUploadedPayload {
	t.Helper()
	ctx := context.Background()
	assetID := uuid.New()
	blobPath := storage.BlobPath(tenantID, assetID, 1, "photo.png")

	if err := h.stor.UploadBlob(ctx, tenantID, blobPath, pngData, "image/png"); err != nil {
		t.Fatalf("upload blob: %v", err)
	}

	asset := &domain.Asset{
		ID:               assetID,
		TenantID:         tenantID,
		UploadedBy:       userID,
		Filename:         "photo.png",
		OriginalFilename: "photo.png",
		MimeType:         "image/png",
		FileSizeBytes:    int64(len(pngData)),
		BlobPath:         blobPath,
		Status:           domain.AssetStatusProcessing,
		CurrentVersion:   1,
	}
	err := h.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return h.assetRepo.Create(ctx, tx, asset)
	})
	if err != nil {
		t.Fatalf("create asset: %v", err)
	}

	return queue.AssetUploadedPayload{
		TenantID: tenantID, AssetID: assetID, BlobPath: blobPath, MimeType: "image/png",
	}
}

func (h *harness) getAsset(t *testing.T, tenantID, assetID uuid.UUID) *domain.Asset {
	t.Helper()
	var a *domain.Asset
	err := h.db.WithTenant(context.Background(), tenantID, func(tx pgx.Tx) error {
		var err error
		a, err = h.assetRepo.GetByID(context.Background(), tx, assetID)
		return err
	})
	if err != nil {
		t.Fatalf("get asset: %v", err)
	}
	return a
}

func (h *harness) thumbnails(t *testing.T, tenantID, assetID uuid.UUID) []*domain.AssetThumbnail {
	t.Helper()
	var ts []*domain.AssetThumbnail
	err := h.db.WithTenant(context.Background(), tenantID, func(tx pgx.Tx) error {
		var err error
		ts, err = h.assetRepo.GetThumbnails(context.Background(), tx, assetID)
		return err
	})
	if err != nil {
		t.Fatalf("get thumbnails: %v", err)
	}
	return ts
}

// makePNG builds a solid-color PNG of the given size.
func makePNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.RGBA{R: 200, G: 100, B: 50, A: 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// ── Test doubles ──────────────────────────────────────────────────────────────

type maliciousScanner struct{}

func (maliciousScanner) Scan(_ context.Context, _ uuid.UUID, _ string) (*scan.Result, error) {
	return &scan.Result{Verdict: scan.VerdictMalicious, Detail: "EICAR test signature"}, nil
}

type failingVision struct{}

func (failingVision) AnalyzeImage(_ context.Context, _ string) (*ai.ImageAnalysis, error) {
	return nil, errors.New("vision service unavailable")
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestPipelineEndToEnd(t *testing.T) {
	h := newHarness(t, ai.NewMock(), scan.NewAllowAll())
	tenantID, userID := h.seedTenant(t)
	payload := h.seedAsset(t, tenantID, userID, makePNG(800, 600))
	msg, _ := json.Marshal(payload)

	if err := h.pipeline.HandleAssetUploaded(context.Background(), msg); err != nil {
		t.Fatalf("pipeline: %v", err)
	}

	asset := h.getAsset(t, tenantID, payload.AssetID)
	if asset.Status != domain.AssetStatusClean {
		t.Errorf("status: got %s want clean", asset.Status)
	}
	if asset.Width == nil || *asset.Width != 800 {
		t.Errorf("width: got %v want 800", asset.Width)
	}

	// 3 thumbnails generated.
	thumbs := h.thumbnails(t, tenantID, payload.AssetID)
	if len(thumbs) != 3 {
		t.Fatalf("thumbnails: got %d want 3", len(thumbs))
	}
	// small preset is a 150x150 center crop.
	for _, th := range thumbs {
		if th.Preset == domain.ThumbnailPresetSmall {
			if th.Width != 150 || th.Height != 150 {
				t.Errorf("small thumb: got %dx%d want 150x150", th.Width, th.Height)
			}
		}
	}

	// AI tags applied (mock returns 3).
	if len(asset.AITags) == 0 || string(asset.AITags) == "[]" {
		t.Errorf("expected ai_tags to be populated, got %s", asset.AITags)
	}
}

func TestPipelineIdempotent(t *testing.T) {
	h := newHarness(t, ai.NewMock(), scan.NewAllowAll())
	tenantID, userID := h.seedTenant(t)
	payload := h.seedAsset(t, tenantID, userID, makePNG(800, 600))
	msg, _ := json.Marshal(payload)

	for i := 0; i < 2; i++ {
		if err := h.pipeline.HandleAssetUploaded(context.Background(), msg); err != nil {
			t.Fatalf("pipeline run %d: %v", i, err)
		}
	}

	// Processing twice must not create duplicate thumbnails.
	thumbs := h.thumbnails(t, tenantID, payload.AssetID)
	if len(thumbs) != 3 {
		t.Errorf("thumbnails after 2 runs: got %d want 3", len(thumbs))
	}

	// And no duplicate AI tag links.
	var tagCount int
	_ = h.db.WithTenant(context.Background(), tenantID, func(tx pgx.Tx) error {
		tags, err := h.tagRepo.ListForAsset(context.Background(), tx, payload.AssetID)
		tagCount = len(tags)
		return err
	})
	// Mock yields up to 3 distinct tags; running twice must not exceed that.
	if tagCount == 0 || tagCount > 3 {
		t.Errorf("ai tag links: got %d want 1..3 (no duplicates)", tagCount)
	}
}

func TestPipelineQuarantineStops(t *testing.T) {
	h := newHarness(t, ai.NewMock(), maliciousScanner{})
	tenantID, userID := h.seedTenant(t)
	payload := h.seedAsset(t, tenantID, userID, makePNG(400, 400))
	msg, _ := json.Marshal(payload)

	if err := h.pipeline.HandleAssetUploaded(context.Background(), msg); err != nil {
		t.Fatalf("pipeline: %v", err)
	}

	asset := h.getAsset(t, tenantID, payload.AssetID)
	if asset.Status != domain.AssetStatusQuarantined {
		t.Errorf("status: got %s want quarantined", asset.Status)
	}
	// Pipeline must have stopped before thumbnail generation.
	if thumbs := h.thumbnails(t, tenantID, payload.AssetID); len(thumbs) != 0 {
		t.Errorf("quarantined asset should have 0 thumbnails, got %d", len(thumbs))
	}
}

func TestPipelineFailedAIDoesNotBlock(t *testing.T) {
	h := newHarness(t, failingVision{}, scan.NewAllowAll())
	tenantID, userID := h.seedTenant(t)
	payload := h.seedAsset(t, tenantID, userID, makePNG(800, 600))
	msg, _ := json.Marshal(payload)

	if err := h.pipeline.HandleAssetUploaded(context.Background(), msg); err != nil {
		t.Fatalf("pipeline: %v", err)
	}

	asset := h.getAsset(t, tenantID, payload.AssetID)
	// Despite AI failure, the asset is still processed to clean...
	if asset.Status != domain.AssetStatusClean {
		t.Errorf("status: got %s want clean", asset.Status)
	}
	// ...thumbnails still generated...
	if thumbs := h.thumbnails(t, tenantID, payload.AssetID); len(thumbs) != 3 {
		t.Errorf("thumbnails: got %d want 3", len(thumbs))
	}
	// ...and the AI failure is recorded in metadata.processing_errors.
	var meta map[string]any
	if err := json.Unmarshal(asset.Metadata, &meta); err != nil {
		t.Fatalf("unmarshal metadata: %v", err)
	}
	procErrs, ok := meta["processing_errors"].(map[string]any)
	if !ok {
		t.Fatalf("expected processing_errors in metadata, got %v", meta)
	}
	if _, ok := procErrs["ai_tagging"]; !ok {
		t.Errorf("expected ai_tagging error recorded, got %v", procErrs)
	}
}
