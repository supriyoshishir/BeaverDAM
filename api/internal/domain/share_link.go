package domain

import (
	"time"

	"github.com/google/uuid"
)

type ShareLink struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	Token         string
	AssetID       *uuid.UUID
	CollectionID  *uuid.UUID
	CreatedBy     uuid.UUID
	Permissions   []string // "view", "download"
	PasswordHash  *string
	ExpiresAt     *time.Time
	MaxDownloads  *int
	DownloadCount int
	IsActive      bool
	CreatedAt     time.Time
}
