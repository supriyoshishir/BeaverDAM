package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PublicPortalRepo reads public collections + their assets. Its queries rely on
// the public-portal RLS policies (migration 000021), so they MUST run inside
// DB.WithPublicTenant.
type PublicPortalRepo struct{}

func NewPublicPortalRepo() *PublicPortalRepo { return &PublicPortalRepo{} }

// PublicCollection is a public collection summary for the portal browser.
type PublicCollection struct {
	ID          uuid.UUID
	Name        string
	Slug        string
	Description *string
	AssetCount  int
}

// PublicAsset is a clean asset within a public collection.
type PublicAsset struct {
	ID            uuid.UUID
	Filename      string
	MimeType      string
	BlobPath      string
	ThumbnailPath *string // medium preset, if generated
}

// ListPublicCollections returns the tenant's public collections (RLS-filtered).
func (r *PublicPortalRepo) ListPublicCollections(ctx context.Context, tx pgx.Tx) ([]*PublicCollection, error) {
	rows, err := tx.Query(ctx, `
		SELECT c.id, c.name, c.slug, c.description,
		       (SELECT count(*) FROM collection_assets ca
		        JOIN assets a ON a.id = ca.asset_id
		        WHERE ca.collection_id = c.id AND a.status = 'clean') AS asset_count
		FROM collections c
		WHERE c.is_public = true
		ORDER BY c.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PublicCollection
	for rows.Next() {
		c := &PublicCollection{}
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.AssetCount); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// GetPublicCollectionBySlug returns a single public collection by slug.
func (r *PublicPortalRepo) GetPublicCollectionBySlug(ctx context.Context, tx pgx.Tx, slug string) (*PublicCollection, error) {
	c := &PublicCollection{}
	err := tx.QueryRow(ctx, `
		SELECT id, name, slug, description
		FROM collections
		WHERE is_public = true AND slug = $1
		LIMIT 1
	`, slug).Scan(&c.ID, &c.Name, &c.Slug, &c.Description)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListPublicCollectionAssets returns the clean assets in a public collection,
// each with its medium thumbnail path if available.
func (r *PublicPortalRepo) ListPublicCollectionAssets(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID) ([]*PublicAsset, error) {
	rows, err := tx.Query(ctx, `
		SELECT a.id, a.filename, a.mime_type, a.blob_path,
		       (SELECT t.blob_path FROM asset_thumbnails t
		        WHERE t.asset_id = a.id AND t.preset = 'medium' LIMIT 1) AS thumb_path
		FROM collection_assets ca
		JOIN assets a ON a.id = ca.asset_id
		WHERE ca.collection_id = $1 AND a.status = 'clean'
		ORDER BY ca.sort_order ASC, a.created_at DESC
	`, collectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*PublicAsset
	for rows.Next() {
		a := &PublicAsset{}
		if err := rows.Scan(&a.ID, &a.Filename, &a.MimeType, &a.BlobPath, &a.ThumbnailPath); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}
