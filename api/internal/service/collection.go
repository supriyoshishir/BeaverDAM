package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/storage"
)

var (
	ErrCollectionNotFound = errors.New("collection not found")
)

// CollectionNode is a collection enriched with display data and nested children.
type CollectionNode struct {
	*domain.Collection
	AssetCount int               `json:"asset_count"`
	CoverURL   string            `json:"cover_url,omitempty"`
	Children   []*CollectionNode `json:"children,omitempty"`
}

type CollectionService struct {
	db        *repository.DB
	storage   storage.Storage
	collRepo  *repository.CollectionRepo
	assetRepo *repository.AssetRepo
}

func NewCollectionService(db *repository.DB, stor storage.Storage) *CollectionService {
	return &CollectionService{
		db:        db,
		storage:   stor,
		collRepo:  repository.NewCollectionRepo(),
		assetRepo: repository.NewAssetRepo(),
	}
}

// ── Create ────────────────────────────────────────────────────────────────────

type CreateCollectionInput struct {
	Name        string
	Description string
	ParentID    *uuid.UUID
	IsPublic    bool
}

func (s *CollectionService) Create(ctx context.Context, tenantID, userID uuid.UUID, in CreateCollectionInput) (*domain.Collection, error) {
	var coll *domain.Collection
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		slug, err := s.uniqueSlug(ctx, tx, in.ParentID, in.Name)
		if err != nil {
			return err
		}
		coll = &domain.Collection{
			ID:        uuid.New(),
			TenantID:  tenantID,
			ParentID:  in.ParentID,
			Name:      in.Name,
			Slug:      slug,
			IsPublic:  in.IsPublic,
			CreatedBy: userID,
		}
		if in.Description != "" {
			coll.Description = &in.Description
		}
		return s.collRepo.Create(ctx, tx, coll)
	})
	return coll, err
}

// uniqueSlug generates a slug from name unique within the parent scope.
func (s *CollectionService) uniqueSlug(ctx context.Context, tx pgx.Tx, parentID *uuid.UUID, name string) (string, error) {
	base := slugify(name)
	if base == "" {
		base = "collection"
	}
	for i := 0; i < 100; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		exists, err := s.collRepo.SlugExistsInParent(ctx, tx, parentID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", errors.New("could not generate unique collection slug")
}

// ── Read ──────────────────────────────────────────────────────────────────────

// List returns all collections. When nested is true they're assembled into a tree.
func (s *CollectionService) List(ctx context.Context, tenantID uuid.UUID, nested bool) ([]*CollectionNode, error) {
	var nodes []*CollectionNode
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		colls, err := s.collRepo.ListAll(ctx, tx)
		if err != nil {
			return err
		}
		counts, err := s.collRepo.AssetCounts(ctx, tx)
		if err != nil {
			return err
		}

		// Build nodes.
		byID := make(map[uuid.UUID]*CollectionNode, len(colls))
		for _, c := range colls {
			node := &CollectionNode{Collection: c, AssetCount: counts[c.ID]}
			if c.CoverAssetID != nil {
				if asset, err := s.assetRepo.GetByID(ctx, tx, *c.CoverAssetID); err == nil {
					node.CoverURL, _ = s.storage.GenerateDownloadURL(ctx, tenantID, asset.BlobPath, downloadURLExpiry)
				}
			}
			byID[c.ID] = node
		}

		if !nested {
			nodes = make([]*CollectionNode, 0, len(colls))
			for _, c := range colls {
				nodes = append(nodes, byID[c.ID])
			}
			return nil
		}

		// Assemble tree: attach children to parents, collect roots.
		for _, c := range colls {
			node := byID[c.ID]
			if c.ParentID != nil {
				if parent, ok := byID[*c.ParentID]; ok {
					parent.Children = append(parent.Children, node)
					continue
				}
			}
			nodes = append(nodes, node)
		}
		return nil
	})
	return nodes, err
}

func (s *CollectionService) Get(ctx context.Context, tenantID, id uuid.UUID) (*CollectionNode, error) {
	var node *CollectionNode
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		c, err := s.collRepo.GetByID(ctx, tx, id)
		if err != nil {
			return ErrCollectionNotFound
		}
		count, err := s.collRepo.AssetCount(ctx, tx, id)
		if err != nil {
			return err
		}
		node = &CollectionNode{Collection: c, AssetCount: count}
		if c.CoverAssetID != nil {
			if asset, err := s.assetRepo.GetByID(ctx, tx, *c.CoverAssetID); err == nil {
				node.CoverURL, _ = s.storage.GenerateDownloadURL(ctx, tenantID, asset.BlobPath, downloadURLExpiry)
			}
		}
		return nil
	})
	return node, err
}

// GetAssets returns the assets in a collection, paginated by offset.
func (s *CollectionService) GetAssets(ctx context.Context, tenantID, id uuid.UUID, limit, offset int) ([]*domain.Asset, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var assets []*domain.Asset
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.collRepo.GetByID(ctx, tx, id); err != nil {
			return ErrCollectionNotFound
		}
		ids, err := s.collRepo.ListAssetIDs(ctx, tx, id, limit, offset)
		if err != nil {
			return err
		}
		for _, assetID := range ids {
			a, err := s.assetRepo.GetByID(ctx, tx, assetID)
			if err == nil {
				assets = append(assets, a)
			}
		}
		return nil
	})
	return assets, err
}

// ── Update / Delete ───────────────────────────────────────────────────────────

type UpdateCollectionInput struct {
	Name        *string
	Description *string
	IsPublic    *bool
	ParentID    *uuid.UUID
}

func (s *CollectionService) Update(ctx context.Context, tenantID, id uuid.UUID, in UpdateCollectionInput) (*domain.Collection, error) {
	var coll *domain.Collection
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		c, err := s.collRepo.GetByID(ctx, tx, id)
		if err != nil {
			return ErrCollectionNotFound
		}
		if in.Name != nil {
			c.Name = *in.Name
		}
		if in.Description != nil {
			c.Description = in.Description
		}
		if in.IsPublic != nil {
			c.IsPublic = *in.IsPublic
		}
		if in.ParentID != nil {
			c.ParentID = in.ParentID
		}
		coll = c
		return s.collRepo.Update(ctx, tx, c)
	})
	return coll, err
}

// Delete removes the collection and its asset links but NOT the assets themselves.
func (s *CollectionService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.collRepo.GetByID(ctx, tx, id); err != nil {
			return ErrCollectionNotFound
		}
		// collection_assets rows cascade-delete via FK on collections.
		return s.collRepo.Delete(ctx, tx, id)
	})
}

// ── Membership ────────────────────────────────────────────────────────────────

func (s *CollectionService) AddAssets(ctx context.Context, tenantID, id uuid.UUID, assetIDs []uuid.UUID, sortStart int) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.collRepo.GetByID(ctx, tx, id); err != nil {
			return ErrCollectionNotFound
		}
		return s.collRepo.AddAssets(ctx, tx, id, assetIDs, sortStart)
	})
}

func (s *CollectionService) RemoveAssets(ctx context.Context, tenantID, id uuid.UUID, assetIDs []uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.collRepo.RemoveAssets(ctx, tx, id, assetIDs)
	})
}

func (s *CollectionService) Reorder(ctx context.Context, tenantID, id uuid.UUID, assetIDs []uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.collRepo.Reorder(ctx, tx, id, assetIDs)
	})
}
