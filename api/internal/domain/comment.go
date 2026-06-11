package domain

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	AssetID    uuid.UUID
	UserID     uuid.UUID
	ParentID   *uuid.UUID // non-nil for threaded replies
	Body       string
	IsInternal bool // internal comments hidden from external_viewer role
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
