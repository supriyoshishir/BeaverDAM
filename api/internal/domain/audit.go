package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	UserID       *uuid.UUID // nil for system-initiated actions
	Action       string     // e.g. "asset.uploaded", "user.invited", "workflow.approved"
	ResourceType string     // "asset", "collection", "user", "workflow", "share_link"
	ResourceID   *uuid.UUID
	Details      json.RawMessage
	IPAddress    *string
	UserAgent    *string
	CreatedAt    time.Time
}
