package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type CommentRepo struct{}

func NewCommentRepo() *CommentRepo { return &CommentRepo{} }

func (r *CommentRepo) Create(ctx context.Context, tx pgx.Tx, c *domain.Comment) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO comments (id,tenant_id,asset_id,user_id,parent_id,body,is_internal)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, c.ID, c.TenantID, c.AssetID, c.UserID, c.ParentID, c.Body, c.IsInternal)
	return err
}

func (r *CommentRepo) GetByID(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*domain.Comment, error) {
	return scanComment(tx.QueryRow(ctx, `
		SELECT id,tenant_id,asset_id,user_id,parent_id,body,is_internal,created_at,updated_at
		FROM comments WHERE id=$1
	`, id))
}

func (r *CommentRepo) Update(ctx context.Context, tx pgx.Tx, id uuid.UUID, body string) error {
	_, err := tx.Exec(ctx, `UPDATE comments SET body=$2 WHERE id=$1`, id, body)
	return err
}

func (r *CommentRepo) Delete(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	// Replies cascade-delete via the self-referencing FK.
	_, err := tx.Exec(ctx, `DELETE FROM comments WHERE id=$1`, id)
	return err
}

// ListForAsset returns all comments for an asset ordered oldest-first.
// When includeInternal is false, is_internal=true comments are excluded
// (used for external_viewer role).
func (r *CommentRepo) ListForAsset(ctx context.Context, tx pgx.Tx, assetID uuid.UUID, includeInternal bool) ([]*domain.Comment, error) {
	q := `
		SELECT id,tenant_id,asset_id,user_id,parent_id,body,is_internal,created_at,updated_at
		FROM comments WHERE asset_id=$1
	`
	if !includeInternal {
		q += ` AND is_internal=false`
	}
	q += ` ORDER BY created_at ASC`

	rows, err := tx.Query(ctx, q, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cs []*domain.Comment
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

// CountForAsset returns the number of comments on an asset.
func (r *CommentRepo) CountForAsset(ctx context.Context, tx pgx.Tx, assetID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM comments WHERE asset_id=$1`, assetID).Scan(&n)
	return n, err
}

func scanComment(row scannable) (*domain.Comment, error) {
	c := &domain.Comment{}
	err := row.Scan(
		&c.ID, &c.TenantID, &c.AssetID, &c.UserID, &c.ParentID,
		&c.Body, &c.IsInternal, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan comment: %w", err)
	}
	return c, nil
}
