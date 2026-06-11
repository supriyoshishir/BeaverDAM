package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type ShareLinkRepo struct{}

func NewShareLinkRepo() *ShareLinkRepo { return &ShareLinkRepo{} }

func (r *ShareLinkRepo) Create(ctx context.Context, tx pgx.Tx, s *domain.ShareLink) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO share_links
			(id,tenant_id,token,asset_id,collection_id,created_by,permissions,
			 password_hash,expires_at,max_downloads,download_count,is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, s.ID, s.TenantID, s.Token, s.AssetID, s.CollectionID, s.CreatedBy, s.Permissions,
		s.PasswordHash, s.ExpiresAt, s.MaxDownloads, s.DownloadCount, s.IsActive)
	return err
}

// GetByToken resolves a share link by token. Works under the public_share_access
// RLS policy when `app.share_token` is set (see DB.WithShareToken).
func (r *ShareLinkRepo) GetByToken(ctx context.Context, tx pgx.Tx, token string) (*domain.ShareLink, error) {
	return scanShareLink(tx.QueryRow(ctx, `
		SELECT id,tenant_id,token,asset_id,collection_id,created_by,permissions,
		       password_hash,expires_at,max_downloads,download_count,is_active,created_at
		FROM share_links WHERE token=$1
	`, token))
}

func (r *ShareLinkRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.ShareLink, error) {
	return scanShareLink(tx.QueryRow(ctx, `
		SELECT id,tenant_id,token,asset_id,collection_id,created_by,permissions,
		       password_hash,expires_at,max_downloads,download_count,is_active,created_at
		FROM share_links WHERE id=$1
	`, id))
}

// ListActive returns all active links for the tenant (RLS scoped).
func (r *ShareLinkRepo) ListActive(ctx context.Context, tx pgx.Tx) ([]*domain.ShareLink, error) {
	rows, err := tx.Query(ctx, `
		SELECT id,tenant_id,token,asset_id,collection_id,created_by,permissions,
		       password_hash,expires_at,max_downloads,download_count,is_active,created_at
		FROM share_links WHERE is_active=true ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.ShareLink
	for rows.Next() {
		s, err := scanShareLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (r *ShareLinkRepo) Deactivate(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE share_links SET is_active=false WHERE id=$1`, id)
	return err
}

// IncrementDownloadCount bumps the counter by one (requires tenant context).
func (r *ShareLinkRepo) IncrementDownloadCount(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`UPDATE share_links SET download_count = download_count + 1 WHERE id=$1`, id)
	return err
}

func scanShareLink(row scannable) (*domain.ShareLink, error) {
	s := &domain.ShareLink{}
	err := row.Scan(&s.ID, &s.TenantID, &s.Token, &s.AssetID, &s.CollectionID, &s.CreatedBy,
		&s.Permissions, &s.PasswordHash, &s.ExpiresAt, &s.MaxDownloads, &s.DownloadCount,
		&s.IsActive, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan share link: %w", err)
	}
	return s, nil
}
