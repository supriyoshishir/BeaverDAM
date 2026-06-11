// Package worker implements the background asset-processing pipeline.
package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	// Register image decoders so image.DecodeConfig works regardless of the
	// imaging backend (the vips build does not pull in the pure-Go decoders).
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/beaverdam/beaverdam/internal/ai"
	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/imaging"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/scan"
	"github.com/beaverdam/beaverdam/internal/search"
	"github.com/beaverdam/beaverdam/internal/storage"
)

// Pipeline processes asset.uploaded messages through the full ingest pipeline.
type Pipeline struct {
	db      *repository.DB
	storage storage.Storage
	imaging imaging.Processor
	vision  ai.VisionService // may be nil to disable AI globally
	scanner scan.Scanner
	search  search.SearchService
	health  *Health

	assetRepo  *repository.AssetRepo
	tagRepo    *repository.TagRepo
	tenantRepo *repository.TenantRepo
}

// Deps groups the pipeline's collaborators.
type Deps struct {
	DB      *repository.DB
	Storage storage.Storage
	Imaging imaging.Processor
	Vision  ai.VisionService
	Scanner scan.Scanner
	Search  search.SearchService
	Health  *Health
}

func NewPipeline(d Deps) *Pipeline {
	return &Pipeline{
		db:         d.DB,
		storage:    d.Storage,
		imaging:    d.Imaging,
		vision:     d.Vision,
		scanner:    d.Scanner,
		search:     d.Search,
		health:     d.Health,
		assetRepo:  repository.NewAssetRepo(),
		tagRepo:    repository.NewTagRepo(),
		tenantRepo: repository.NewTenantRepo(),
	}
}

// HandleAssetUploaded is the queue handler for the asset.uploaded topic.
//
// Reliability contract:
//   - Returns an error only for retryable infrastructure failures (so the queue
//     retries / dead-letters). Per-step content failures are logged, recorded in
//     asset.metadata.processing_errors, and do not abort the rest of the pipeline.
//   - Idempotent: thumbnails upsert by (asset, preset); AI tag links use
//     ON CONFLICT DO NOTHING; status transitions are deterministic.
func (p *Pipeline) HandleAssetUploaded(ctx context.Context, msg []byte) error {
	var payload queue.AssetUploadedPayload
	if err := json.Unmarshal(msg, &payload); err != nil {
		// Malformed message: do not retry — log and drop.
		zerolog.Ctx(ctx).Error().Err(err).Msg("asset.uploaded: bad payload")
		return nil
	}

	logger := zerolog.Ctx(ctx).With().
		Str("tenant_id", payload.TenantID.String()).
		Str("asset_id", payload.AssetID.String()).
		Logger()
	ctx = logger.WithContext(ctx)

	if p.health != nil {
		defer p.health.MarkProcessed()
	}

	// ── Load asset ────────────────────────────────────────────────────────────
	asset, err := p.loadAsset(ctx, payload.TenantID, payload.AssetID)
	if err != nil {
		logger.Error().Err(err).Str("step", "load").Msg("cannot load asset")
		return err // retryable
	}
	if asset == nil {
		logger.Warn().Str("step", "load").Msg("asset gone; dropping message")
		return nil
	}

	procErrors := map[string]string{}

	// ── Step 1: virus scan ──────────────────────────────────────────────────────
	verdict, err := p.scanner.Scan(ctx, payload.TenantID, asset.BlobPath)
	if err != nil {
		logger.Error().Err(err).Str("step", "scan").Msg("scan failed")
		return err // retryable infra failure
	}
	if verdict.Verdict == scan.VerdictMalicious {
		logger.Warn().Str("step", "scan").Str("detail", verdict.Detail).Msg("asset quarantined")
		asset.Status = domain.AssetStatusQuarantined
		setMetadata(asset, "scan", map[string]any{"verdict": "malicious", "detail": verdict.Detail})
		if err := p.persist(ctx, payload.TenantID, asset); err != nil {
			return err
		}
		return nil // pipeline stops for quarantined assets
	}
	// VerdictPending means an async scanner (Defender for Storage) will report the
	// real verdict later; we still run the rest of the pipeline but the asset stays
	// in the "scanning" state until worker.HandleScanResult clears it.
	scanPending := verdict.Verdict == scan.VerdictPending
	setMetadata(asset, "scan", map[string]any{"verdict": string(verdict.Verdict), "detail": verdict.Detail})

	// ── Download original once (used by metadata + thumbnails) ──────────────────
	var raw []byte
	if isImage(asset.MimeType) {
		raw, err = p.download(ctx, payload.TenantID, asset.BlobPath)
		if err != nil {
			logger.Error().Err(err).Str("step", "download").Msg("download failed")
			procErrors["download"] = err.Error()
		}
	}

	// ── Step 2: metadata extraction ─────────────────────────────────────────────
	if raw != nil {
		if err := p.extractMetadata(asset, raw); err != nil {
			logger.Error().Err(err).Str("step", "metadata").Msg("metadata extraction failed")
			procErrors["metadata"] = err.Error()
		}
	}

	// ── Step 3: thumbnail generation ────────────────────────────────────────────
	if raw != nil {
		if err := p.generateThumbnails(ctx, asset, raw); err != nil {
			logger.Error().Err(err).Str("step", "thumbnails").Msg("thumbnail generation failed")
			procErrors["thumbnails"] = err.Error()
		}
	}

	// ── Step 4: AI tagging ──────────────────────────────────────────────────────
	if p.vision != nil && isImage(asset.MimeType) {
		if enabled, _ := p.aiEnabled(ctx, payload.TenantID); enabled {
			if err := p.aiTag(ctx, payload.TenantID, asset); err != nil {
				logger.Error().Err(err).Str("step", "ai_tagging").Msg("AI tagging failed")
				procErrors["ai_tagging"] = err.Error() // non-fatal
			}
		}
	}

	// ── Step 5: search indexing ─────────────────────────────────────────────────
	if err := p.search.IndexAsset(ctx, payload.TenantID, asset); err != nil {
		logger.Error().Err(err).Str("step", "search").Msg("search index failed")
		procErrors["search"] = err.Error()
	}

	// ── Step 6: finalize ────────────────────────────────────────────────────────
	if len(procErrors) > 0 {
		setMetadata(asset, "processing_errors", procErrors)
	}
	if scanPending {
		asset.Status = domain.AssetStatusScanning
	} else {
		asset.Status = domain.AssetStatusClean
	}
	if err := p.persist(ctx, payload.TenantID, asset); err != nil {
		logger.Error().Err(err).Str("step", "finalize").Msg("status update failed")
		return err // retryable
	}

	logger.Info().Int("errors", len(procErrors)).Bool("scan_pending", scanPending).Msg("pipeline complete")
	return nil
}

// ── Steps ─────────────────────────────────────────────────────────────────────

func (p *Pipeline) loadAsset(ctx context.Context, tenantID, assetID uuid.UUID) (*domain.Asset, error) {
	var asset *domain.Asset
	err := p.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		a, err := p.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return nil // treat as not found
		}
		asset = a
		return nil
	})
	return asset, err
}

func (p *Pipeline) download(ctx context.Context, tenantID uuid.UUID, blobPath string) ([]byte, error) {
	rc, _, err := p.storage.DownloadBlob(ctx, tenantID, blobPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(rc)
}

// extractMetadata reads image dimensions and EXIF, merging into asset.metadata.
func (p *Pipeline) extractMetadata(asset *domain.Asset, raw []byte) error {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	asset.Width = &cfg.Width
	asset.Height = &cfg.Height

	meta := map[string]any{
		"format": format,
		"width":  cfg.Width,
		"height": cfg.Height,
	}
	if exif := extractEXIF(raw); len(exif) > 0 {
		meta["exif"] = exif
	}
	setMetadata(asset, "image", meta)
	return nil
}

// generateThumbnails creates and uploads each preset, upserting a DB record.
// Each preset is independent; one failure doesn't abort the others.
func (p *Pipeline) generateThumbnails(ctx context.Context, asset *domain.Asset, raw []byte) error {
	var firstErr error
	for _, preset := range imaging.DefaultPresets {
		res, err := p.imaging.Thumbnail(ctx, raw, preset)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		path := storage.ThumbnailPath(asset.TenantID, asset.ID, preset.Name, baseName(asset.Filename), res.Format)
		if err := p.storage.UploadBlob(ctx, asset.TenantID, path, res.Data, contentTypeFor(res.Format)); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		thumb := &domain.AssetThumbnail{
			ID:       uuid.New(),
			AssetID:  asset.ID,
			TenantID: asset.TenantID,
			Preset:   domain.ThumbnailPreset(preset.Name),
			BlobPath: path,
			Width:    res.Width,
			Height:   res.Height,
		}
		err = p.db.WithTenant(ctx, asset.TenantID, func(tx pgx.Tx) error {
			return p.assetRepo.UpsertThumbnail(ctx, tx, thumb)
		})
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// aiTag analyzes the image and stores tags both as JSONB and as asset_tags rows.
func (p *Pipeline) aiTag(ctx context.Context, tenantID uuid.UUID, asset *domain.Asset) error {
	url, err := p.storage.GenerateDownloadURL(ctx, tenantID, asset.BlobPath, downloadURLTTL)
	if err != nil {
		return err
	}
	analysis, err := p.vision.AnalyzeImage(ctx, url)
	if err != nil {
		return err
	}

	// Store the raw analysis tags on the asset JSONB column.
	names := make([]string, 0, len(analysis.Tags))
	for _, t := range analysis.Tags {
		names = append(names, t.Name)
	}
	aiTagsJSON, _ := json.Marshal(names)
	asset.AITags = aiTagsJSON
	setMetadata(asset, "ai", map[string]any{
		"caption":    analysis.Caption,
		"categories": analysis.Categories,
	})

	// Create tag rows + asset_tags links (source=ai), idempotently.
	return p.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		for _, t := range analysis.Tags {
			tag, err := p.tagRepo.GetOrCreateByName(ctx, tx, tenantID, t.Name)
			if err != nil {
				return err
			}
			if err := p.tagRepo.AttachToAsset(ctx, tx, asset.ID, tag.ID, domain.TagSourceAI); err != nil {
				return err
			}
		}
		return nil
	})
}

// persist writes the mutated asset back within a tenant transaction.
func (p *Pipeline) persist(ctx context.Context, tenantID uuid.UUID, asset *domain.Asset) error {
	return p.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return p.assetRepo.Update(ctx, tx, asset)
	})
}

// aiEnabled reads the tenant's settings to decide whether AI tagging runs.
// Default is enabled unless settings explicitly contain {"ai_tagging": false}
// (optionally nested under "features").
func (p *Pipeline) aiEnabled(ctx context.Context, tenantID uuid.UUID) (bool, error) {
	var raw json.RawMessage
	err := p.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		t, err := p.tenantRepo.GetByID(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		raw = t.Settings
		return nil
	})
	if err != nil {
		return true, err // default on, but surface the error
	}
	return parseAIEnabled(raw), nil
}
