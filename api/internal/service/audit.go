package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/repository"
)

type AuditService struct {
	db   *repository.DB
	repo *repository.AuditRepo
}

func NewAuditService(db *repository.DB) *AuditService {
	return &AuditService{db: db, repo: repository.NewAuditRepo()}
}

type AuditPage struct {
	Entries    []*repository.AuditEntry
	NextCursor string
	HasMore    bool
}

func (s *AuditService) List(ctx context.Context, tenantID uuid.UUID, f repository.AuditFilter, cursor string, limit int) (*AuditPage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if cursor != "" {
		ca, id, err := decodeCursor(cursor)
		if err == nil {
			f.CursorCreatedAt = &ca
			f.CursorID = &id
		}
	}

	var entries []*repository.AuditEntry
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var e error
		entries, e = s.repo.List(ctx, tx, f, limit)
		return e
	})
	if err != nil {
		return nil, err
	}

	page := &AuditPage{HasMore: len(entries) > limit}
	if page.HasMore {
		entries = entries[:limit]
	}
	page.Entries = entries
	if page.HasMore && len(entries) > 0 {
		last := entries[len(entries)-1]
		page.NextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

// All returns every matching entry for CSV export.
func (s *AuditService) All(ctx context.Context, tenantID uuid.UUID, f repository.AuditFilter) ([]*repository.AuditEntry, error) {
	var entries []*repository.AuditEntry
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var e error
		entries, e = s.repo.All(ctx, tx, f)
		return e
	})
	return entries, err
}
