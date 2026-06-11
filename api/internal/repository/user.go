package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type UserRepo struct{}

func NewUserRepo() *UserRepo { return &UserRepo{} }

func (r *UserRepo) EmailExists(ctx context.Context, tx pgx.Tx, email string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email,
	).Scan(&exists)
	return exists, err
}

func (r *UserRepo) Create(ctx context.Context, tx pgx.Tx, u *domain.User) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO users
			(id, email, password_hash, display_name, avatar_url, auth_provider,
			 external_id, email_verified, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, u.ID, u.Email, u.PasswordHash, u.DisplayName, u.AvatarURL,
		string(u.AuthProvider), u.ExternalID, u.EmailVerified, u.IsActive)
	return err
}

func (r *UserRepo) GetByEmail(ctx context.Context, tx pgx.Tx, email string) (*domain.User, error) {
	return r.scan(tx.QueryRow(ctx, `
		SELECT id,email,password_hash,display_name,avatar_url,auth_provider,
		       external_id,email_verified,is_active,last_login_at,created_at,updated_at
		FROM users WHERE email=$1
	`, email))
}

func (r *UserRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.User, error) {
	return r.scan(tx.QueryRow(ctx, `
		SELECT id,email,password_hash,display_name,avatar_url,auth_provider,
		       external_id,email_verified,is_active,last_login_at,created_at,updated_at
		FROM users WHERE id=$1
	`, id))
}

func (r *UserRepo) UpdateLastLogin(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE users SET last_login_at=now() WHERE id=$1`, id)
	return err
}

// GetByProviderExternalID finds a user previously linked to an external IdP.
func (r *UserRepo) GetByProviderExternalID(ctx context.Context, tx pgx.Tx, provider, externalID string) (*domain.User, error) {
	return r.scan(tx.QueryRow(ctx, `
		SELECT id,email,password_hash,display_name,avatar_url,auth_provider,
		       external_id,email_verified,is_active,last_login_at,created_at,updated_at
		FROM users WHERE auth_provider=$1 AND external_id=$2
	`, provider, externalID))
}

// LinkExternalIdentity attaches an external IdP identity to an existing user.
func (r *UserRepo) LinkExternalIdentity(ctx context.Context, tx pgx.Tx, userID uuid.UUID, provider, externalID string) error {
	_, err := tx.Exec(ctx,
		`UPDATE users SET auth_provider=$2, external_id=$3, email_verified=true WHERE id=$1`,
		userID, provider, externalID,
	)
	return err
}

func (r *UserRepo) scan(row pgx.Row) (*domain.User, error) {
	u := &domain.User{}
	var authProvider string
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.AvatarURL,
		&authProvider, &u.ExternalID, &u.EmailVerified, &u.IsActive,
		&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	u.AuthProvider = domain.AuthProvider(authProvider)
	return u, nil
}
