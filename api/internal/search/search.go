// Package search defines the search interface and associated types.
// The interface is designed to be backed by Postgres FTS for v1 and
// swapped to Azure AI Search later without changing the service layer.
package search

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/domain"
)

// SearchService abstracts the underlying search backend.
type SearchService interface {
	SearchAssets(ctx context.Context, tenantID uuid.UUID, q Query) (*Result, error)

	// IndexAsset notifies the backend that an asset was created or updated.
	// For the Postgres implementation this is a no-op (generated column handles it).
	IndexAsset(ctx context.Context, tenantID uuid.UUID, asset *domain.Asset) error

	// RemoveAsset notifies the backend that an asset was deleted.
	// For the Postgres implementation this is a no-op (cascade delete handles it).
	RemoveAsset(ctx context.Context, tenantID uuid.UUID, assetID uuid.UUID) error
}

// ── Query ─────────────────────────────────────────────────────────────────────

// Query carries all search parameters.
type Query struct {
	Q            string   // free-text search term
	Type         string   // "image" | "video" | "audio" | "document"
	Tags         []string // AND filter — asset must have all
	CollectionID *uuid.UUID
	DateFrom     *time.Time
	DateTo       *time.Time
	Orientation  string // "landscape" | "portrait" | "square"
	MinWidth     *int
	MaxFileSize  *int64
	SortBy       string // "relevance" (default) | "created_at" | "filename" | "file_size_bytes"
	SortOrder    string // "desc" | "asc"
	Cursor       string
	Limit        int
}

// ── Result ────────────────────────────────────────────────────────────────────

// Result is the search response.
type Result struct {
	Hits       []*Hit
	Facets     Facets
	Total      int
	NextCursor string
	HasMore    bool
}

// Hit wraps an asset with optional highlight snippets.
type Hit struct {
	Asset      *domain.Asset
	Highlights map[string]string // field → ts_headline snippet; nil when no text query
}

// Facets contains aggregated counts for refinement UI.
type Facets struct {
	Type map[string]int // "image" → 42, "video" → 7, etc.
	Tags map[string]int // tag name → document count
}
