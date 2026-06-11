package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type TagRepo struct{}

func NewTagRepo() *TagRepo { return &TagRepo{} }

// TagWithCount is a tag plus how many assets reference it.
type TagWithCount struct {
	*domain.Tag
	UsageCount int
}

// ListNamesForAssets batch-loads tag names per asset for the given asset IDs.
func (r *TagRepo) ListNamesForAssets(ctx context.Context, tx pgx.Tx, ids []uuid.UUID) (map[uuid.UUID][]string, error) {
	out := make(map[uuid.UUID][]string)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `
		SELECT at.asset_id, t.name
		FROM asset_tags at
		JOIN tags t ON t.id = at.tag_id
		WHERE at.asset_id = ANY($1)
		ORDER BY t.name ASC
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var assetID uuid.UUID
		var name string
		if err := rows.Scan(&assetID, &name); err != nil {
			return nil, err
		}
		out[assetID] = append(out[assetID], name)
	}
	return out, nil
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (r *TagRepo) Create(ctx context.Context, tx pgx.Tx, t *domain.Tag) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO tags (id,tenant_id,name,category)
		VALUES ($1,$2,$3,$4)
	`, t.ID, t.TenantID, t.Name, t.Category)
	return err
}

func (r *TagRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Tag, error) {
	t := &domain.Tag{}
	err := tx.QueryRow(ctx,
		`SELECT id,tenant_id,name,category,created_at FROM tags WHERE id=$1`, id,
	).Scan(&t.ID, &t.TenantID, &t.Name, &t.Category, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan tag: %w", err)
	}
	return t, nil
}

// GetOrCreateByName returns the existing tag with the given name, or creates it.
// Used when attaching free-text tags to an asset.
func (r *TagRepo) GetOrCreateByName(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, name string) (*domain.Tag, error) {
	t := &domain.Tag{}
	err := tx.QueryRow(ctx,
		`SELECT id,tenant_id,name,category,created_at FROM tags WHERE tenant_id=$1 AND name=$2`,
		tenantID, name,
	).Scan(&t.ID, &t.TenantID, &t.Name, &t.Category, &t.CreatedAt)
	if err == nil {
		return t, nil
	}

	// Not found — create it.
	t = &domain.Tag{ID: uuid.New(), TenantID: tenantID, Name: name}
	if err := r.Create(ctx, tx, t); err != nil {
		return nil, err
	}
	// Re-read to populate created_at.
	return r.GetByID(ctx, tx, t.ID)
}

func (r *TagRepo) Update(ctx context.Context, tx pgx.Tx, t *domain.Tag) error {
	_, err := tx.Exec(ctx,
		`UPDATE tags SET name=$2, category=$3 WHERE id=$1`,
		t.ID, t.Name, t.Category,
	)
	return err
}

func (r *TagRepo) Delete(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	// asset_tags rows cascade-delete via FK.
	_, err := tx.Exec(ctx, `DELETE FROM tags WHERE id=$1`, id)
	return err
}

// ── Listing ───────────────────────────────────────────────────────────────────

// List returns tags with usage counts, optionally filtered by category and name prefix.
func (r *TagRepo) List(ctx context.Context, tx pgx.Tx, category, namePrefix string) ([]*TagWithCount, error) {
	var args []any
	add := func(v any) int { args = append(args, v); return len(args) }

	conds := []string{"1=1"}
	if category != "" {
		conds = append(conds, fmt.Sprintf("t.category=$%d", add(category)))
	}
	if namePrefix != "" {
		conds = append(conds, fmt.Sprintf("t.name ILIKE $%d", add(namePrefix+"%")))
	}

	q := `
		SELECT t.id,t.tenant_id,t.name,t.category,t.created_at,
		       COUNT(at.asset_id) AS usage_count
		FROM tags t
		LEFT JOIN asset_tags at ON at.tag_id = t.id
		WHERE ` + join(conds, " AND ") + `
		GROUP BY t.id
		ORDER BY usage_count DESC, t.name ASC
	`
	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*TagWithCount
	for rows.Next() {
		t := &domain.Tag{}
		var count int
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Name, &t.Category, &t.CreatedAt, &count); err != nil {
			return nil, err
		}
		out = append(out, &TagWithCount{Tag: t, UsageCount: count})
	}
	return out, nil
}

// ── Asset ↔ Tag links ─────────────────────────────────────────────────────────

func (r *TagRepo) AttachToAsset(ctx context.Context, tx pgx.Tx, assetID, tagID uuid.UUID, source domain.TagSource) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO asset_tags (asset_id,tag_id,source)
		VALUES ($1,$2,$3)
		ON CONFLICT (asset_id,tag_id) DO NOTHING
	`, assetID, tagID, string(source))
	return err
}

func (r *TagRepo) DetachFromAsset(ctx context.Context, tx pgx.Tx, assetID uuid.UUID, tagIDs []uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`DELETE FROM asset_tags WHERE asset_id=$1 AND tag_id = ANY($2)`,
		assetID, tagIDs,
	)
	return err
}

// ListForAsset returns all tags attached to an asset.
func (r *TagRepo) ListForAsset(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) ([]*domain.Tag, error) {
	rows, err := tx.Query(ctx, `
		SELECT t.id,t.tenant_id,t.name,t.category,t.created_at
		FROM tags t JOIN asset_tags at ON at.tag_id=t.id
		WHERE at.asset_id=$1
		ORDER BY t.name ASC
	`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []*domain.Tag
	for rows.Next() {
		t := &domain.Tag{}
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Name, &t.Category, &t.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func join(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
