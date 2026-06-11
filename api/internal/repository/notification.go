package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
)

type NotificationRepo struct{}

func NewNotificationRepo() *NotificationRepo { return &NotificationRepo{} }

func (r *NotificationRepo) Create(ctx context.Context, tx pgx.Tx, n *domain.Notification) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO notifications (id,tenant_id,user_id,type,title,body,resource_type,resource_id,is_read)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, n.ID, n.TenantID, n.UserID, n.Type, n.Title, n.Body, n.ResourceType, n.ResourceID, n.IsRead)
	return err
}

// List returns a user's notifications, newest first. When unreadOnly is true,
// only unread rows are returned. Fetches limit+1 for cursor-style has-more.
func (r *NotificationRepo) List(ctx context.Context, tx pgx.Tx, userID uuid.UUID, unreadOnly bool, limit, offset int) ([]*domain.Notification, error) {
	q := `
		SELECT id,tenant_id,user_id,type,title,body,resource_type,resource_id,is_read,created_at
		FROM notifications WHERE user_id=$1
	`
	if unreadOnly {
		q += ` AND is_read=false`
	}
	q += ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := tx.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Notification
	for rows.Next() {
		n := &domain.Notification{}
		if err := rows.Scan(&n.ID, &n.TenantID, &n.UserID, &n.Type, &n.Title, &n.Body,
			&n.ResourceType, &n.ResourceID, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (r *NotificationRepo) UnreadCount(ctx context.Context, tx pgx.Tx, userID uuid.UUID) (int, error) {
	var n int
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id=$1 AND is_read=false`, userID,
	).Scan(&n)
	return n, err
}

// MarkRead marks one notification read; only the owner's row is affected.
func (r *NotificationRepo) MarkRead(ctx context.Context, tx pgx.Tx, id, userID uuid.UUID) error {
	tag, err := tx.Exec(ctx,
		`UPDATE notifications SET is_read=true WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("notification not found")
	}
	return nil
}

func (r *NotificationRepo) MarkAllRead(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		`UPDATE notifications SET is_read=true WHERE user_id=$1 AND is_read=false`, userID)
	return err
}
