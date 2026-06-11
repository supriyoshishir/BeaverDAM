package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

type NotificationService struct {
	db   *repository.DB
	repo *repository.NotificationRepo
}

func NewNotificationService(db *repository.DB) *NotificationService {
	return &NotificationService{db: db, repo: repository.NewNotificationRepo()}
}

// NotificationPage is a page of notifications plus the unread count.
type NotificationPage struct {
	Items       []*domain.Notification
	UnreadCount int
	HasMore     bool
}

func (s *NotificationService) List(ctx context.Context, tenantID, userID uuid.UUID, unreadOnly bool, limit, offset int) (*NotificationPage, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	page := &NotificationPage{}
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		items, err := s.repo.List(ctx, tx, userID, unreadOnly, limit+1, offset)
		if err != nil {
			return err
		}
		page.HasMore = len(items) > limit
		if page.HasMore {
			items = items[:limit]
		}
		page.Items = items
		page.UnreadCount, err = s.repo.UnreadCount(ctx, tx, userID)
		return err
	})
	return page, err
}

func (s *NotificationService) MarkRead(ctx context.Context, tenantID, userID, id uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.repo.MarkRead(ctx, tx, id, userID)
	})
}

func (s *NotificationService) MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.repo.MarkAllRead(ctx, tx, userID)
	})
}

// emit creates notifications for a set of recipients within an existing tx.
// Used by the workflow/share services so notifications commit atomically with
// the action that triggered them.
func emitNotifications(ctx context.Context, tx pgx.Tx, repo *repository.NotificationRepo,
	tenantID uuid.UUID, recipients []uuid.UUID, nType, title, body string,
	resourceType string, resourceID *uuid.UUID) error {
	for _, uid := range recipients {
		n := &domain.Notification{
			ID:       uuid.New(),
			TenantID: tenantID,
			UserID:   uid,
			Type:     nType,
			Title:    title,
		}
		if body != "" {
			n.Body = &body
		}
		if resourceType != "" {
			n.ResourceType = &resourceType
		}
		n.ResourceID = resourceID
		if err := repo.Create(ctx, tx, n); err != nil {
			return err
		}
	}
	return nil
}
