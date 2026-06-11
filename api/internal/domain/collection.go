package domain

import (
	"time"

	"github.com/google/uuid"
)

type Collection struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	ParentID     *uuid.UUID // non-nil for nested collections
	Name         string
	Description  *string
	Slug         string
	IsPublic     bool
	CoverAssetID *uuid.UUID
	CreatedBy    uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CollectionAsset struct {
	CollectionID uuid.UUID
	AssetID      uuid.UUID
	SortOrder    int
	AddedAt      time.Time
}
