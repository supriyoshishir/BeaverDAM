package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PasswordResetToken is a single-use, time-limited token for the password-reset
// and invite "set password" flows. Stored as a hash only.
type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	Purpose   string // "reset" | "invite"
	ExpiresAt time.Time
	UsedAt    *time.Time
}

type PasswordResetRepo struct{}

func NewPasswordResetRepo() *PasswordResetRepo { return &PasswordResetRepo{} }

func (r *PasswordResetRepo) Create(ctx context.Context, tx pgx.Tx, t *PasswordResetToken) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO password_reset_tokens (id, user_id, token_hash, purpose, expires_at)
		VALUES ($1,$2,$3,$4,$5)
	`, t.ID, t.UserID, t.TokenHash, t.Purpose, t.ExpiresAt)
	return err
}

func (r *PasswordResetRepo) GetByHash(ctx context.Context, tx pgx.Tx, hash string) (*PasswordResetToken, error) {
	t := &PasswordResetToken{}
	err := tx.QueryRow(ctx, `
		SELECT id, user_id, token_hash, purpose, expires_at, used_at
		FROM password_reset_tokens WHERE token_hash = $1
	`, hash).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.Purpose, &t.ExpiresAt, &t.UsedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *PasswordResetRepo) MarkUsed(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE password_reset_tokens SET used_at = now() WHERE id = $1`, id)
	return err
}

// DeleteActiveForUser removes any outstanding (unused) tokens for a user so that
// requesting a new reset invalidates older links.
func (r *PasswordResetRepo) DeleteActiveForUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID, purpose string) error {
	_, err := tx.Exec(ctx,
		`DELETE FROM password_reset_tokens WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`,
		userID, purpose)
	return err
}

// SetPasswordHash updates a user's password and marks the email verified.
func (r *UserRepo) SetPasswordHash(ctx context.Context, tx pgx.Tx, userID uuid.UUID, hash string) error {
	_, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $2, email_verified = true WHERE id = $1`,
		userID, hash)
	return err
}
