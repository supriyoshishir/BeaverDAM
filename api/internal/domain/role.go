package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	Name        string
	Description *string
	IsSystem    bool // system roles cannot be deleted or renamed
	CreatedAt   time.Time
}

type TenantMembership struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	UserID   uuid.UUID
	RoleID   uuid.UUID
	IsActive bool
	JoinedAt time.Time
}
