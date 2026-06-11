package domain

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TenantID  uuid.UUID // active tenant when token was issued
	RoleID    uuid.UUID // active role when token was issued
	TokenHash string    // SHA-256 of the raw token; raw token is never stored
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}
