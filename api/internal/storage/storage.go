// Package storage defines the blob storage interface and path conventions.
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
)

// BlobMetadata holds the basic properties of a stored blob.
type BlobMetadata struct {
	ContentType   string
	ContentLength int64
	ETag          string
	LastModified  time.Time
}

// Storage is the interface all blob storage backends must satisfy.
type Storage interface {
	// GenerateUploadURL returns a pre-signed URL the client can use to PUT a blob.
	GenerateUploadURL(ctx context.Context, tenantID uuid.UUID, path string, contentType string, expiresIn time.Duration) (string, error)

	// GenerateDownloadURL returns a pre-signed URL valid for reading a single blob.
	GenerateDownloadURL(ctx context.Context, tenantID uuid.UUID, path string, expiresIn time.Duration) (string, error)

	// DeleteBlob permanently removes a blob.
	DeleteBlob(ctx context.Context, tenantID uuid.UUID, path string) error

	// GetBlobMetadata returns the properties of a blob without downloading its content.
	GetBlobMetadata(ctx context.Context, tenantID uuid.UUID, path string) (*BlobMetadata, error)

	// CopyBlob duplicates a blob within the same container.
	CopyBlob(ctx context.Context, tenantID uuid.UUID, srcPath string, dstPath string) error

	// UploadBlob writes bytes directly to storage (server-side, e.g. thumbnails).
	UploadBlob(ctx context.Context, tenantID uuid.UUID, path string, data []byte, contentType string) error

	// DownloadBlob streams the blob content. Caller must close the returned reader.
	DownloadBlob(ctx context.Context, tenantID uuid.UUID, path string) (io.ReadCloser, int64, error)
}

// ── Path helpers ──────────────────────────────────────────────────────────────

// BlobPath returns the canonical blob path for a versioned asset file.
//
//	{tenantID}/{assetID}/v{version}/{filename}
func BlobPath(tenantID, assetID uuid.UUID, version int, filename string) string {
	return fmt.Sprintf("%s/%s/v%d/%s", tenantID, assetID, version, filename)
}

// ThumbnailPath returns the canonical blob path for an asset thumbnail.
//
//	{tenantID}/{assetID}/thumbs/{preset}_{filename}.{ext}
//
// ext is the output container produced by the image processor ("webp" in the
// vips production build, "png" in the pure-Go default build).
func ThumbnailPath(tenantID, assetID uuid.UUID, preset, filename, ext string) string {
	return fmt.Sprintf("%s/%s/thumbs/%s_%s.%s", tenantID, assetID, preset, filename, ext)
}
