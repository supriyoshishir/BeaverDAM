package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type TokenRepo struct{}

func NewTokenRepo() *TokenRepo { return &TokenRepo{} }

func (r *TokenRepo) Create(ctx context.Context, tx pgx.Tx, t *domain.RefreshToken) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (id,user_id,tenant_id,role_id,token_hash,expires_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, t.ID, t.UserID, t.TenantID, t.RoleID, t.TokenHash, t.ExpiresAt)
	return err
}

func (r *TokenRepo) GetByHash(ctx context.Context, tx pgx.Tx, hash string) (*domain.RefreshToken, error) {
	t := &domain.RefreshToken{}
	err := tx.QueryRow(ctx, `
		SELECT id,user_id,tenant_id,role_id,token_hash,expires_at,created_at,revoked_at
		FROM refresh_tokens WHERE token_hash=$1
	`, hash).Scan(
		&t.ID, &t.UserID, &t.TenantID, &t.RoleID, &t.TokenHash,
		&t.ExpiresAt, &t.CreatedAt, &t.RevokedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan refresh token: %w", err)
	}
	return t, nil
}

func (r *TokenRepo) Revoke(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	now := time.Now()
	_, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=$1 WHERE id=$2`, now, id)
	return err
}

func (r *TokenRepo) RevokeAllForUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	now := time.Now()
	_, err := tx.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at=$1
		WHERE user_id=$2 AND revoked_at IS NULL
	`, now, userID)
	return err
}
