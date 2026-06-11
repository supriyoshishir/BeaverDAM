package domain

import (
	"time"

	"github.com/google/uuid"
)

type TagSource string

const (
	TagSourceManual TagSource = "manual"
	TagSourceAI     TagSource = "ai"
)

type Tag struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	Category  *string
	CreatedAt time.Time
}

type AssetTag struct {
	AssetID uuid.UUID
	TagID   uuid.UUID
	Source  TagSource
}
