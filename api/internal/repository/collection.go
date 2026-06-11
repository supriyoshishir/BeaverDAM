package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type CollectionRepo struct{}

func NewCollectionRepo() *CollectionRepo { return &CollectionRepo{} }

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (r *CollectionRepo) Create(ctx context.Context, tx pgx.Tx, c *domain.Collection) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO collections
			(id,tenant_id,parent_id,name,description,slug,is_public,cover_asset_id,created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, c.ID, c.TenantID, c.ParentID, c.Name, c.Description, c.Slug,
		c.IsPublic, c.CoverAssetID, c.CreatedBy)
	return err
}

func (r *CollectionRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Collection, error) {
	return scanCollection(tx.QueryRow(ctx, `
		SELECT id,tenant_id,parent_id,name,description,slug,is_public,cover_asset_id,
		       created_by,created_at,updated_at
		FROM collections WHERE id=$1
	`, id))
}

func (r *CollectionRepo) Update(ctx context.Context, tx pgx.Tx, c *domain.Collection) error {
	_, err := tx.Exec(ctx, `
		UPDATE collections SET
			name=$2, description=$3, is_public=$4, cover_asset_id=$5, parent_id=$6
		WHERE id=$1
	`, c.ID, c.Name, c.Description, c.IsPublic, c.CoverAssetID, c.ParentID)
	return err
}

func (r *CollectionRepo) Delete(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM collections WHERE id=$1`, id)
	return err
}

// ListAll returns every collection for the tenant (RLS scoped), ordered by name.
func (r *CollectionRepo) ListAll(ctx context.Context, tx pgx.Tx) ([]*domain.Collection, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,parent_id,name,description,slug,is_public,cover_asset_id,
		       created_by,created_at,updated_at
		FROM collections ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cs []*domain.Collection
	for rows.Next() {
		c, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

// ── Slug deduplication ────────────────────────────────────────────────────────

// SlugExistsInParent reports whether a slug is already taken within the same parent.
// A nil parent is treated as the root level.
func (r *CollectionRepo) SlugExistsInParent(ctx context.Context, tx pgx.Tx, parentID *uuid.UUID, slug string) (bool, error) {
	var exists bool
	var err error
	if parentID == nil {
		err = tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM collections WHERE parent_id IS NULL AND slug=$1)`,
			slug,
		).Scan(&exists)
	} else {
		err = tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM collections WHERE parent_id=$1 AND slug=$2)`,
			*parentID, slug,
		).Scan(&exists)
	}
	return exists, err
}

// ── Membership ────────────────────────────────────────────────────────────────

// AddAssets inserts assets into a collection starting at sortStart.
// Duplicate (collection_id, asset_id) pairs are ignored.
func (r *CollectionRepo) AddAssets(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID, assetIDs []uuid.UUID, sortStart int) error {
	for i, assetID := range assetIDs {
		_, err := tx.Exec(ctx, `
			INSERT INTO collection_assets (collection_id,asset_id,sort_order)
			VALUES ($1,$2,$3)
			ON CONFLICT (collection_id,asset_id) DO NOTHING
		`, collectionID, assetID, sortStart+i)
		if err != nil {
			return fmt.Errorf("add asset %s: %w", assetID, err)
		}
	}
	return nil
}

func (r *CollectionRepo) RemoveAssets(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID, assetIDs []uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`DELETE FROM collection_assets WHERE collection_id=$1 AND asset_id = ANY($2)`,
		collectionID, assetIDs,
	)
	return err
}

// Reorder updates sort_order to match the position of each asset in assetIDs.
func (r *CollectionRepo) Reorder(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID, assetIDs []uuid.UUID) error {
	for i, assetID := range assetIDs {
		_, err := tx.Exec(ctx,
			`UPDATE collection_assets SET sort_order=$1 WHERE collection_id=$2 AND asset_id=$3`,
			i, collectionID, assetID,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// AssetCount returns the number of assets in a collection.
func (r *CollectionRepo) AssetCount(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM collection_assets WHERE collection_id=$1`, collectionID,
	).Scan(&n)
	return n, err
}

// AssetCounts returns a map of collection_id → asset count for all collections.
func (r *CollectionRepo) AssetCounts(ctx context.Context, tx pgx.Tx) (map[uuid.UUID]int, error) {
	rows, err := tx.Query(ctx,
		`SELECT collection_id, COUNT(*) FROM collection_assets GROUP BY collection_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[uuid.UUID]int)
	for rows.Next() {
		var id uuid.UUID
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		counts[id] = n
	}
	return counts, nil
}

// ListAssetIDs returns the asset IDs in a collection ordered by sort_order, paginated.
func (r *CollectionRepo) ListAssetIDs(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID, limit, offset int) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `
		SELECT asset_id FROM collection_assets
		WHERE collection_id=$1
		ORDER BY sort_order ASC, added_at ASC
		LIMIT $2 OFFSET $3
	`, collectionID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ── Scanner ───────────────────────────────────────────────────────────────────

func scanCollection(row scannable) (*domain.Collection, error) {
	c := &domain.Collection{}
	err := row.Scan(
		&c.ID, &c.TenantID, &c.ParentID, &c.Name, &c.Description, &c.Slug,
		&c.IsPublic, &c.CoverAssetID, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan collection: %w", err)
	}
	return c, nil
}
