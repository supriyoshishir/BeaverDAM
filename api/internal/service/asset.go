package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	// Image format registrations — import for side effects only.
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/storage"
)

// ── Error sentinels ───────────────────────────────────────────────────────────

var (
	ErrAssetNotFound       = errors.New("asset not found")
	ErrVersionNotFound     = errors.New("version not found")
	ErrBlobNotFound        = errors.New("blob not found in storage — upload may not have completed")
	ErrQuotaExceeded       = errors.New("upload would exceed tenant storage quota")
	ErrUnsupportedMIME     = errors.New("file type is not supported")
	ErrBulkLimitExceeded   = errors.New("bulk operation exceeds the maximum of 20 assets")
	ErrBulkSizeExceeded    = errors.New("bulk download exceeds the 1 GB size limit")
	ErrPermUploadWindow    = 30 * time.Minute
	ErrDownloadURLDuration = 1 * time.Hour
)

const (
	uploadURLExpiry   = 30 * time.Minute
	downloadURLExpiry = 1 * time.Hour
	bulkMaxAssets     = 20
	bulkMaxBytes      = 1 << 30 // 1 GB
)

// allowedMIMETypes is the set of accepted content types.
var allowedMIMETypes = map[string]bool{
	// Image
	"image/jpeg": true, "image/png": true, "image/gif": true,
	"image/webp": true, "image/tiff": true, "image/bmp": true,
	"image/svg+xml": true, "image/heic": true, "image/heif": true,
	// Video
	"video/mp4": true, "video/quicktime": true, "video/x-msvideo": true,
	"video/webm": true, "video/x-matroska": true,
	// Audio
	"audio/mpeg": true, "audio/ogg": true, "audio/wav": true,
	"audio/webm": true, "audio/aac": true, "audio/flac": true, "audio/x-m4a": true,
	// Documents
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
	"application/vnd.ms-powerpoint":                                             true,
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
	// Adobe
	"application/vnd.adobe.photoshop": true, "application/postscript": true,
	"application/illustrator": true,
	// Misc
	"text/plain": true, "text/csv": true, "application/json": true, "application/zip": true,
}

// ── Request / Response types ──────────────────────────────────────────────────

type UploadURLRequest struct {
	Filename      string `json:"filename"`
	ContentType   string `json:"content_type"`
	FileSizeBytes int64  `json:"file_size_bytes"`
}

type UploadURLResponse struct {
	AssetID   uuid.UUID `json:"asset_id"`
	UploadURL string    `json:"upload_url"`
	BlobPath  string    `json:"blob_path"`
	ExpiresAt time.Time `json:"expires_at"`
}

type ConfirmUploadResult struct {
	Asset       *domain.Asset
	DuplicateOf *uuid.UUID // non-nil if a duplicate was detected
}

type AssetDetail struct {
	*domain.Asset
	DownloadURL   string                 `json:"download_url"`
	ThumbnailURLs map[string]string      `json:"thumbnail_urls"`
	Versions      []*domain.AssetVersion `json:"versions"`
	DuplicateOf   *uuid.UUID             `json:"duplicate_of,omitempty"`
}

// AssetListItem is an asset enriched with thumbnail URLs + tag names so the grid
// can render real previews and tags without a per-asset detail fetch.
type AssetListItem struct {
	*domain.Asset
	ThumbnailURLs map[string]string `json:"thumbnail_urls"`
	Tags          []string          `json:"tags"`
}

type AssetPage struct {
	Assets     []*AssetListItem
	NextCursor string
	HasMore    bool
}

// ── Service ───────────────────────────────────────────────────────────────────

type AssetService struct {
	db         *repository.DB
	storage    storage.Storage
	queue      queue.Queue
	assetRepo  *repository.AssetRepo
	tenantRepo *repository.TenantRepo
	tagRepo    *repository.TagRepo
}

func NewAssetService(db *repository.DB, stor storage.Storage, q queue.Queue) *AssetService {
	return &AssetService{
		db:         db,
		storage:    stor,
		queue:      q,
		assetRepo:  repository.NewAssetRepo(),
		tenantRepo: repository.NewTenantRepo(),
		tagRepo:    repository.NewTagRepo(),
	}
}

// ── Upload flow ───────────────────────────────────────────────────────────────

// RequestUploadURL validates the upload request, reserves an asset record, and
// returns a pre-signed URL the client can use to PUT the file directly to storage.
func (s *AssetService) RequestUploadURL(
	ctx context.Context, tenantID, userID uuid.UUID, req UploadURLRequest,
) (*UploadURLResponse, error) {
	if !allowedMIMETypes[req.ContentType] {
		return nil, ErrUnsupportedMIME
	}
	if req.FileSizeBytes <= 0 {
		return nil, errors.New("file_size_bytes must be positive")
	}

	var resp *UploadURLResponse

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		// Quota check.
		limit, used, err := s.assetRepo.GetTenantStorageStats(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if used+req.FileSizeBytes > limit {
			return ErrQuotaExceeded
		}

		assetID := uuid.New()
		blobPath := storage.BlobPath(tenantID, assetID, 1, req.Filename)

		// Reserve the asset record before the client uploads.
		asset := &domain.Asset{
			ID:               assetID,
			TenantID:         tenantID,
			UploadedBy:       userID,
			Filename:         req.Filename,
			OriginalFilename: req.Filename,
			MimeType:         req.ContentType,
			FileSizeBytes:    req.FileSizeBytes,
			BlobPath:         blobPath,
			Status:           domain.AssetStatusPending,
			CurrentVersion:   1,
		}
		if err := s.assetRepo.Create(ctx, tx, asset); err != nil {
			return err
		}

		uploadURL, err := s.storage.GenerateUploadURL(ctx, tenantID, blobPath, req.ContentType, uploadURLExpiry)
		if err != nil {
			return err
		}

		resp = &UploadURLResponse{
			AssetID:   assetID,
			UploadURL: uploadURL,
			BlobPath:  blobPath,
			ExpiresAt: time.Now().Add(uploadURLExpiry),
		}
		return nil
	})

	return resp, err
}

// ConfirmUpload verifies the blob exists, computes its checksum, detects duplicates,
// and marks the asset as processing. Publishes an event for the background worker.
func (s *AssetService) ConfirmUpload(
	ctx context.Context, tenantID, userID, assetID uuid.UUID,
) (*ConfirmUploadResult, error) {
	var result *ConfirmUploadResult

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}
		if asset.Status != domain.AssetStatusPending {
			return fmt.Errorf("asset is in %s state; expected pending_upload", asset.Status)
		}

		// Verify blob was actually uploaded.
		meta, err := s.storage.GetBlobMetadata(ctx, tenantID, asset.BlobPath)
		if err != nil {
			return ErrBlobNotFound
		}
		asset.FileSizeBytes = meta.ContentLength // trust the stored size

		// Download for checksum + optional metadata extraction.
		checksum, width, height, err := s.analyzeBlob(ctx, tenantID, asset.BlobPath, asset.MimeType)
		if err != nil {
			return fmt.Errorf("analyze blob: %w", err)
		}
		asset.Checksum = &checksum
		asset.Width = width
		asset.Height = height
		asset.Status = domain.AssetStatusProcessing

		// Duplicate detection (scoped to tenant by RLS).
		var dupeOf *uuid.UUID
		dupes, err := s.assetRepo.FindByChecksum(ctx, tx, checksum)
		if err != nil {
			return err
		}
		for _, d := range dupes {
			if d.ID != assetID {
				id := d.ID
				dupeOf = &id
				break
			}
		}

		if err := s.assetRepo.Update(ctx, tx, asset); err != nil {
			return err
		}

		// Create version 1 record.
		if err := s.assetRepo.CreateVersion(ctx, tx, &domain.AssetVersion{
			ID:            uuid.New(),
			AssetID:       assetID,
			TenantID:      tenantID,
			VersionNumber: 1,
			BlobPath:      asset.BlobPath,
			FileSizeBytes: asset.FileSizeBytes,
			UploadedBy:    userID,
		}); err != nil {
			return err
		}

		// Update quota.
		if err := s.assetRepo.AddStorageUsed(ctx, tx, tenantID, asset.FileSizeBytes); err != nil {
			return err
		}

		// Audit log.
		if err := s.assetRepo.InsertAuditLog(ctx, tx, &domain.AuditLog{
			ID:           uuid.New(),
			TenantID:     tenantID,
			UserID:       &userID,
			Action:       "asset.uploaded",
			ResourceType: "asset",
			ResourceID:   &assetID,
		}); err != nil {
			return err
		}

		result = &ConfirmUploadResult{Asset: asset, DuplicateOf: dupeOf}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Publish event outside the DB transaction to avoid holding the tx open.
	if body, mErr := queue.Marshal(queue.AssetUploadedPayload{
		TenantID: tenantID,
		AssetID:  assetID,
		BlobPath: result.Asset.BlobPath,
		MimeType: result.Asset.MimeType,
	}); mErr == nil {
		_ = s.queue.Publish(ctx, queue.TopicAssetUploaded, body)
	}

	return result, nil
}

// ── Retrieval ─────────────────────────────────────────────────────────────────

func (s *AssetService) ListAssets(
	ctx context.Context, tenantID uuid.UUID, f repository.AssetFilter, cursor string, limit int,
) (*AssetPage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	// Decode cursor if present.
	if cursor != "" {
		ca, id, err := decodeCursor(cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		f.CursorCreatedAt = &ca
		f.CursorID = &id
	}

	var assets []*domain.Asset
	var thumbsByAsset map[uuid.UUID][]*domain.AssetThumbnail
	var tagsByAsset map[uuid.UUID][]string
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		assets, err = s.assetRepo.List(ctx, tx, f, limit)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(assets))
		for i, a := range assets {
			ids[i] = a.ID
		}
		if thumbsByAsset, err = s.assetRepo.GetThumbnailsForAssets(ctx, tx, ids); err != nil {
			return err
		}
		tagsByAsset, err = s.tagRepo.ListNamesForAssets(ctx, tx, ids)
		return err
	})
	if err != nil {
		return nil, err
	}

	page := &AssetPage{HasMore: len(assets) > limit}
	if page.HasMore {
		assets = assets[:limit]
	}
	page.Assets = make([]*AssetListItem, 0, len(assets))
	for _, a := range assets {
		urls := make(map[string]string)
		for _, t := range thumbsByAsset[a.ID] {
			if u, uerr := s.storage.GenerateDownloadURL(ctx, tenantID, t.BlobPath, downloadURLExpiry); uerr == nil {
				urls[string(t.Preset)] = u
			}
		}
		tags := tagsByAsset[a.ID]
		if tags == nil {
			tags = []string{}
		}
		page.Assets = append(page.Assets, &AssetListItem{Asset: a, ThumbnailURLs: urls, Tags: tags})
	}
	if page.HasMore && len(assets) > 0 {
		last := assets[len(assets)-1]
		page.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func (s *AssetService) GetAssetDetail(
	ctx context.Context, tenantID, assetID uuid.UUID,
) (*AssetDetail, error) {
	var detail *AssetDetail

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}

		versions, err := s.assetRepo.GetVersions(ctx, tx, assetID)
		if err != nil {
			return err
		}

		thumbs, err := s.assetRepo.GetThumbnails(ctx, tx, assetID)
		if err != nil {
			return err
		}

		downloadURL, _ := s.storage.GenerateDownloadURL(ctx, tenantID, asset.BlobPath, downloadURLExpiry)

		thumbnailURLs := make(map[string]string, len(thumbs))
		for _, t := range thumbs {
			u, err := s.storage.GenerateDownloadURL(ctx, tenantID, t.BlobPath, downloadURLExpiry)
			if err == nil {
				thumbnailURLs[string(t.Preset)] = u
			}
		}

		detail = &AssetDetail{
			Asset:         asset,
			DownloadURL:   downloadURL,
			ThumbnailURLs: thumbnailURLs,
			Versions:      versions,
		}
		return nil
	})

	return detail, err
}

// ── Delete ────────────────────────────────────────────────────────────────────

func (s *AssetService) DeleteAsset(
	ctx context.Context, tenantID, userID, assetID uuid.UUID, permanent bool,
) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}

		if permanent {
			// Delete all version blobs + thumbnails.
			versions, _ := s.assetRepo.GetVersions(ctx, tx, assetID)
			for _, v := range versions {
				_ = s.storage.DeleteBlob(ctx, tenantID, v.BlobPath)
			}
			thumbs, _ := s.assetRepo.GetThumbnails(ctx, tx, assetID)
			for _, t := range thumbs {
				_ = s.storage.DeleteBlob(ctx, tenantID, t.BlobPath)
			}
			if err := s.assetRepo.Delete(ctx, tx, assetID); err != nil {
				return err
			}
			_ = s.assetRepo.AddStorageUsed(ctx, tx, tenantID, -asset.FileSizeBytes)
		} else {
			if err := s.assetRepo.SoftDelete(ctx, tx, assetID); err != nil {
				return err
			}
		}

		return s.assetRepo.InsertAuditLog(ctx, tx, &domain.AuditLog{
			ID:           uuid.New(),
			TenantID:     tenantID,
			UserID:       &userID,
			Action:       "asset.deleted",
			ResourceType: "asset",
			ResourceID:   &assetID,
		})
	})
}

// ── Versioning ────────────────────────────────────────────────────────────────

// RequestVersionUploadURL generates a SAS URL for uploading a new version.
func (s *AssetService) RequestVersionUploadURL(
	ctx context.Context, tenantID, userID, assetID uuid.UUID, req UploadURLRequest,
) (*UploadURLResponse, error) {
	if !allowedMIMETypes[req.ContentType] {
		return nil, ErrUnsupportedMIME
	}

	var resp *UploadURLResponse
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}

		limit, used, err := s.assetRepo.GetTenantStorageStats(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if used+req.FileSizeBytes > limit {
			return ErrQuotaExceeded
		}

		nextVer := asset.CurrentVersion + 1
		blobPath := storage.BlobPath(tenantID, assetID, nextVer, req.Filename)

		uploadURL, err := s.storage.GenerateUploadURL(ctx, tenantID, blobPath, req.ContentType, uploadURLExpiry)
		if err != nil {
			return err
		}
		resp = &UploadURLResponse{
			AssetID:   assetID,
			UploadURL: uploadURL,
			BlobPath:  blobPath,
			ExpiresAt: time.Now().Add(uploadURLExpiry),
		}
		return nil
	})
	return resp, err
}

// ConfirmVersionUpload finalises a new version upload.
func (s *AssetService) ConfirmVersionUpload(
	ctx context.Context, tenantID, userID, assetID uuid.UUID, blobPath, changeNote string,
) (*domain.AssetVersion, error) {
	var ver *domain.AssetVersion

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}

		meta, err := s.storage.GetBlobMetadata(ctx, tenantID, blobPath)
		if err != nil {
			return ErrBlobNotFound
		}

		nextVer := asset.CurrentVersion + 1
		ver = &domain.AssetVersion{
			ID:            uuid.New(),
			AssetID:       assetID,
			TenantID:      tenantID,
			VersionNumber: nextVer,
			BlobPath:      blobPath,
			FileSizeBytes: meta.ContentLength,
			UploadedBy:    userID,
		}
		if changeNote != "" {
			ver.ChangeNote = &changeNote
		}

		if err := s.assetRepo.CreateVersion(ctx, tx, ver); err != nil {
			return err
		}

		asset.CurrentVersion = nextVer
		asset.BlobPath = blobPath
		if err := s.assetRepo.Update(ctx, tx, asset); err != nil {
			return err
		}

		return s.assetRepo.AddStorageUsed(ctx, tx, tenantID, meta.ContentLength)
	})
	return ver, err
}

// RestoreVersion creates a new version that is a copy of the specified old version.
func (s *AssetService) RestoreVersion(
	ctx context.Context, tenantID, userID, assetID uuid.UUID, versionNum int,
) (*domain.AssetVersion, error) {
	var newVer *domain.AssetVersion

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		asset, err := s.assetRepo.GetByID(ctx, tx, assetID)
		if err != nil {
			return ErrAssetNotFound
		}
		oldVer, err := s.assetRepo.GetVersion(ctx, tx, assetID, versionNum)
		if err != nil {
			return ErrVersionNotFound
		}

		nextVer := asset.CurrentVersion + 1
		newBlobPath := storage.BlobPath(tenantID, assetID, nextVer, asset.Filename)

		if err := s.storage.CopyBlob(ctx, tenantID, oldVer.BlobPath, newBlobPath); err != nil {
			return fmt.Errorf("copy blob: %w", err)
		}

		note := fmt.Sprintf("restored from version %d", versionNum)
		newVer = &domain.AssetVersion{
			ID:            uuid.New(),
			AssetID:       assetID,
			TenantID:      tenantID,
			VersionNumber: nextVer,
			BlobPath:      newBlobPath,
			FileSizeBytes: oldVer.FileSizeBytes,
			UploadedBy:    userID,
			ChangeNote:    &note,
		}
		if err := s.assetRepo.CreateVersion(ctx, tx, newVer); err != nil {
			return err
		}

		asset.CurrentVersion = nextVer
		asset.BlobPath = newBlobPath
		return s.assetRepo.Update(ctx, tx, asset)
	})
	return newVer, err
}

func (s *AssetService) ListVersions(
	ctx context.Context, tenantID, assetID uuid.UUID,
) ([]*domain.AssetVersion, error) {
	var vs []*domain.AssetVersion
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		vs, err = s.assetRepo.GetVersions(ctx, tx, assetID)
		return err
	})
	return vs, err
}

// ── Bulk operations ───────────────────────────────────────────────────────────

type BulkDownloadResult struct {
	AssetIDs     []uuid.UUID
	DownloadURLs map[uuid.UUID]string
}

func (s *AssetService) BulkDownload(
	ctx context.Context, tenantID uuid.UUID, assetIDs []uuid.UUID,
) (*BulkDownloadResult, error) {
	if len(assetIDs) > bulkMaxAssets {
		return nil, ErrBulkLimitExceeded
	}

	var totalBytes int64
	result := &BulkDownloadResult{
		AssetIDs:     assetIDs,
		DownloadURLs: make(map[uuid.UUID]string),
	}

	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		for _, id := range assetIDs {
			a, err := s.assetRepo.GetByID(ctx, tx, id)
			if err != nil {
				continue
			}
			totalBytes += a.FileSizeBytes
			if totalBytes > bulkMaxBytes {
				return ErrBulkSizeExceeded
			}
			u, err := s.storage.GenerateDownloadURL(ctx, tenantID, a.BlobPath, downloadURLExpiry)
			if err == nil {
				result.DownloadURLs[id] = u
			}
		}
		return nil
	})
	return result, err
}

func (s *AssetService) BulkDelete(
	ctx context.Context, tenantID, userID uuid.UUID, assetIDs []uuid.UUID, permanent bool,
) error {
	if len(assetIDs) > bulkMaxAssets {
		return ErrBulkLimitExceeded
	}
	for _, id := range assetIDs {
		if err := s.DeleteAsset(ctx, tenantID, userID, id, permanent); err != nil {
			return fmt.Errorf("delete asset %s: %w", id, err)
		}
	}
	return nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// analyzeBlob downloads the blob, computes SHA-256, and extracts image dimensions.
func (s *AssetService) analyzeBlob(
	ctx context.Context, tenantID uuid.UUID, blobPath, mimeType string,
) (checksum string, width, height *int, err error) {
	rc, _, err := s.storage.DownloadBlob(ctx, tenantID, blobPath)
	if err != nil {
		return "", nil, nil, err
	}
	defer func() { _ = rc.Close() }()

	h := sha256.New()

	if strings.HasPrefix(mimeType, "image/") {
		data, err := io.ReadAll(io.TeeReader(rc, h))
		if err != nil {
			return "", nil, nil, err
		}
		if cfg, _, decErr := image.DecodeConfig(bytes.NewReader(data)); decErr == nil {
			w, ht := cfg.Width, cfg.Height
			width, height = &w, &ht
		}
	} else {
		if _, err := io.Copy(h, rc); err != nil {
			return "", nil, nil, err
		}
	}

	return hex.EncodeToString(h.Sum(nil)), width, height, nil
}

// ── Cursor pagination ─────────────────────────────────────────────────────────

type pageCursor struct {
	CA time.Time `json:"ca"`
	ID uuid.UUID `json:"id"`
}

func encodeCursor(ca time.Time, id uuid.UUID) string {
	b, _ := json.Marshal(pageCursor{CA: ca, ID: id})
	return base64.URLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (time.Time, uuid.UUID, error) {
	b, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}
	var c pageCursor
	if err := json.Unmarshal(b, &c); err != nil {
		return time.Time{}, uuid.Nil, err
	}
	return c.CA, c.ID, nil
}
