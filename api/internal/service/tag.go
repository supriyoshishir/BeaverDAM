package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

var ErrTagNotFound = errors.New("tag not found")

type TagService struct {
	db      *repository.DB
	tagRepo *repository.TagRepo
}

func NewTagService(db *repository.DB) *TagService {
	return &TagService{db: db, tagRepo: repository.NewTagRepo()}
}

// List returns tags with usage counts, optionally filtered.
func (s *TagService) List(ctx context.Context, tenantID uuid.UUID, category, namePrefix string) ([]*repository.TagWithCount, error) {
	var tags []*repository.TagWithCount
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		tags, err = s.tagRepo.List(ctx, tx, category, namePrefix)
		return err
	})
	return tags, err
}

func (s *TagService) Create(ctx context.Context, tenantID uuid.UUID, name, category string) (*domain.Tag, error) {
	tag := &domain.Tag{
		ID:       uuid.New(),
		TenantID: tenantID,
		Name:     strings.TrimSpace(name),
	}
	if category != "" {
		tag.Category = &category
	}
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.tagRepo.Create(ctx, tx, tag)
	})
	return tag, err
}

func (s *TagService) Update(ctx context.Context, tenantID, id uuid.UUID, name, category *string) (*domain.Tag, error) {
	var tag *domain.Tag
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		t, err := s.tagRepo.GetByID(ctx, tx, id)
		if err != nil {
			return ErrTagNotFound
		}
		if name != nil {
			t.Name = *name
		}
		if category != nil {
			t.Category = category
		}
		tag = t
		return s.tagRepo.Update(ctx, tx, t)
	})
	return tag, err
}

func (s *TagService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.tagRepo.GetByID(ctx, tx, id); err != nil {
			return ErrTagNotFound
		}
		return s.tagRepo.Delete(ctx, tx, id)
	})
}

// ── Asset tagging ─────────────────────────────────────────────────────────────

// AttachToAsset attaches existing tags by ID and creates+attaches free-text tags.
// All attachments are marked source='manual'. Returns the asset's full tag list.
func (s *TagService) AttachToAsset(ctx context.Context, tenantID, assetID uuid.UUID, tagIDs []uuid.UUID, newTags []string) ([]*domain.Tag, error) {
	var tags []*domain.Tag
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		for _, tagID := range tagIDs {
			if err := s.tagRepo.AttachToAsset(ctx, tx, assetID, tagID, domain.TagSourceManual); err != nil {
				return err
			}
		}
		for _, name := range newTags {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			tag, err := s.tagRepo.GetOrCreateByName(ctx, tx, tenantID, name)
			if err != nil {
				return err
			}
			if err := s.tagRepo.AttachToAsset(ctx, tx, assetID, tag.ID, domain.TagSourceManual); err != nil {
				return err
			}
		}
		var err error
		tags, err = s.tagRepo.ListForAsset(ctx, tx, assetID)
		return err
	})
	return tags, err
}

func (s *TagService) DetachFromAsset(ctx context.Context, tenantID, assetID uuid.UUID, tagIDs []uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.tagRepo.DetachFromAsset(ctx, tx, assetID, tagIDs)
	})
}
