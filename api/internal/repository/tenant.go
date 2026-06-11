package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type TenantRepo struct{}

func NewTenantRepo() *TenantRepo { return &TenantRepo{} }

func (r *TenantRepo) Create(ctx context.Context, tx pgx.Tx, t *domain.Tenant) error {
	settings := t.Settings
	if settings == nil {
		settings = json.RawMessage(`{}`)
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO tenants (id,name,slug,plan,storage_limit_bytes,storage_used_bytes,settings)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, t.ID, t.Name, t.Slug, t.Plan, t.StorageLimitBytes, t.StorageUsedBytes, settings)
	return err
}

func (r *TenantRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Tenant, error) {
	t := &domain.Tenant{}
	err := tx.QueryRow(ctx, `
		SELECT id,name,slug,plan,storage_limit_bytes,storage_used_bytes,settings,created_at,updated_at
		FROM tenants WHERE id=$1
	`, id).Scan(
		&t.ID, &t.Name, &t.Slug, &t.Plan,
		&t.StorageLimitBytes, &t.StorageUsedBytes, &t.Settings,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan tenant: %w", err)
	}
	return t, nil
}

// Update changes a tenant's display name and settings JSONB.
func (r *TenantRepo) Update(ctx context.Context, tx pgx.Tx, id uuid.UUID, name string, settings json.RawMessage) error {
	if settings == nil {
		settings = json.RawMessage(`{}`)
	}
	_, err := tx.Exec(ctx,
		`UPDATE tenants SET name=$2, settings=$3, updated_at=now() WHERE id=$1`,
		id, name, settings)
	return err
}

// Counts returns the tenant's asset + active-member counts. Must run within the
// tenant RLS context (assets and tenant_memberships are tenant-scoped).
func (r *TenantRepo) Counts(ctx context.Context, tx pgx.Tx) (assetCount, memberCount int, err error) {
	if err = tx.QueryRow(ctx,
		`SELECT count(*) FROM assets WHERE status <> 'archived'`).Scan(&assetCount); err != nil {
		return 0, 0, err
	}
	if err = tx.QueryRow(ctx,
		`SELECT count(*) FROM tenant_memberships WHERE is_active = true`).Scan(&memberCount); err != nil {
		return 0, 0, err
	}
	return assetCount, memberCount, nil
}

// GetBySlug resolves a tenant by its URL slug (tenants table has no RLS).
func (r *TenantRepo) GetBySlug(ctx context.Context, tx pgx.Tx, slug string) (*domain.Tenant, error) {
	t := &domain.Tenant{}
	err := tx.QueryRow(ctx, `
		SELECT id,name,slug,plan,storage_limit_bytes,storage_used_bytes,settings,created_at,updated_at
		FROM tenants WHERE slug=$1
	`, slug).Scan(
		&t.ID, &t.Name, &t.Slug, &t.Plan,
		&t.StorageLimitBytes, &t.StorageUsedBytes, &t.Settings,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TenantRepo) SlugExists(ctx context.Context, tx pgx.Tx, slug string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM tenants WHERE slug=$1)", slug,
	).Scan(&exists)
	return exists, err
}
