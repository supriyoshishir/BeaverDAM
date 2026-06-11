package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/storage"
)

var (
	ErrPublicTenantNotFound     = errors.New("workspace not found")
	ErrPublicCollectionNotFound = errors.New("collection not found")
)

const publicURLTTL = time.Hour

// PublicPortalService powers the unauthenticated public collection browser.
type PublicPortalService struct {
	db         *repository.DB
	storage    storage.Storage
	tenantRepo *repository.TenantRepo
	portalRepo *repository.PublicPortalRepo
}

func NewPublicPortalService(db *repository.DB, stor storage.Storage) *PublicPortalService {
	return &PublicPortalService{
		db:         db,
		storage:    stor,
		tenantRepo: repository.NewTenantRepo(),
		portalRepo: repository.NewPublicPortalRepo(),
	}
}

// PortalAsset is a public asset with signed URLs.
type PortalAsset struct {
	ID           uuid.UUID `json:"id"`
	Filename     string    `json:"filename"`
	MimeType     string    `json:"mime_type"`
	ThumbnailURL string    `json:"thumbnail_url"`
	DownloadURL  string    `json:"download_url"`
}

// resolveTenant looks up a tenant by slug (no RLS on tenants).
func (s *PublicPortalService) resolveTenant(ctx context.Context, slug string) (uuid.UUID, string, error) {
	var id uuid.UUID
	var name string
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		t, err := s.tenantRepo.GetBySlug(ctx, tx, slug)
		if err != nil {
			return ErrPublicTenantNotFound
		}
		id, name = t.ID, t.Name
		return nil
	})
	return id, name, err
}

// ListCollections returns the tenant's public collections.
func (s *PublicPortalService) ListCollections(ctx context.Context, tenantSlug string) (string, []*repository.PublicCollection, error) {
	tenantID, tenantName, err := s.resolveTenant(ctx, tenantSlug)
	if err != nil {
		return "", nil, err
	}
	var cols []*repository.PublicCollection
	err = s.db.WithPublicTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		cols, err = s.portalRepo.ListPublicCollections(ctx, tx)
		return err
	})
	return tenantName, cols, err
}

// GetCollection returns a public collection by slug with its assets + signed URLs.
func (s *PublicPortalService) GetCollection(ctx context.Context, tenantSlug, collSlug string) (*repository.PublicCollection, []*PortalAsset, error) {
	tenantID, _, err := s.resolveTenant(ctx, tenantSlug)
	if err != nil {
		return nil, nil, err
	}

	var coll *repository.PublicCollection
	var raw []*repository.PublicAsset
	err = s.db.WithPublicTenant(ctx, tenantID, func(tx pgx.Tx) error {
		c, err := s.portalRepo.GetPublicCollectionBySlug(ctx, tx, collSlug)
		if err != nil {
			return ErrPublicCollectionNotFound
		}
		coll = c
		raw, err = s.portalRepo.ListPublicCollectionAssets(ctx, tx, c.ID)
		return err
	})
	if err != nil {
		return nil, nil, err
	}

	assets := make([]*PortalAsset, 0, len(raw))
	for _, a := range raw {
		pa := &PortalAsset{ID: a.ID, Filename: a.Filename, MimeType: a.MimeType}
		if url, uerr := s.storage.GenerateDownloadURL(ctx, tenantID, a.BlobPath, publicURLTTL); uerr == nil {
			pa.DownloadURL = url
		}
		if a.ThumbnailPath != nil {
			if url, uerr := s.storage.GenerateDownloadURL(ctx, tenantID, *a.ThumbnailPath, publicURLTTL); uerr == nil {
				pa.ThumbnailURL = url
			}
		}
		assets = append(assets, pa)
	}
	return coll, assets, nil
}
