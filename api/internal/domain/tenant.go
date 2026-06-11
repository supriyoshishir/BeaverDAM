package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID                uuid.UUID
	Name              string
	Slug              string // URL-safe; used in subdomains and API paths
	Plan              string // "free", "pro", "enterprise"
	StorageLimitBytes int64
	StorageUsedBytes  int64
	Settings          json.RawMessage
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
